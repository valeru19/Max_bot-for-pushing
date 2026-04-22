package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"maxbot/internal/model"
	"maxbot/internal/platform/maxapi"
	"maxbot/internal/services/broadcast"
	"maxbot/internal/services/members"
)

type App struct {
	client           maxapi.Client
	memberService    *members.Service
	broadcastService *broadcast.Service
	commandPolicies  map[string]commandPolicy
	commandRouter    map[string]commandSpec
	welcomeMessage   string
	broadcastMessage string

	broadcastCtx       context.Context
	broadcastMu        sync.Mutex
	broadcastQueues    map[int64]chan int64
	broadcastLastEnq   map[int64]time.Time
	broadcastDedupWind time.Duration
	broadcastClosed    bool
	broadcastWorkersWg sync.WaitGroup
	broadcastTasksWg   sync.WaitGroup

	metrics *appMetrics
}

type commandSpec struct {
	defaultPolicy commandPolicy
	description   string
	handler       func(context.Context, maxapi.Update) error
}

const defaultBroadcastDedupWindow = 10 * time.Second

func NewApp(
	client maxapi.Client,
	memberService *members.Service,
	broadcastService *broadcast.Service,
	commandPolicies map[string]string,
	welcomeMessage string,
	broadcastMessage string,
) (*App, error) {
	app := &App{
		client:             client,
		memberService:      memberService,
		broadcastService:   broadcastService,
		welcomeMessage:     welcomeMessage,
		broadcastMessage:   broadcastMessage,
		broadcastQueues:    make(map[int64]chan int64),
		broadcastLastEnq:   make(map[int64]time.Time),
		broadcastDedupWind: defaultBroadcastDedupWindow,
		metrics:            &appMetrics{},
	}
	app.commandRouter = app.buildCommandRouter()

	resolvedPolicies, err := app.resolveCommandPolicies(commandPolicies)
	if err != nil {
		return nil, err
	}
	app.commandPolicies = resolvedPolicies

	return app, nil
}

func (a *App) Run(ctx context.Context) error {
	a.initBroadcastScheduler(ctx)
	defer a.shutdownBroadcastScheduler()

	updates, errs := a.client.GetUpdates(ctx)

	for {
		select {
		case <-ctx.Done():
			return nil
		case err, ok := <-errs:
			if !ok {
				errs = nil
				continue
			}
			if err != nil {
				return err
			}
		case upd, ok := <-updates:
			if !ok {
				return nil
			}
			if err := a.handleUpdate(ctx, upd); err != nil {
				a.logEvent("update_handling_error", map[string]any{
					"error": err.Error(),
				})
			}
		}

		if updates == nil && errs == nil {
			return nil
		}
	}
}

func (a *App) handleUpdate(ctx context.Context, upd maxapi.Update) error {
	switch upd.Type {
	case maxapi.UpdateAddedToChat:
		return a.client.SendChatMessage(ctx, upd.ChatID, a.welcomeMessage)
	case maxapi.UpdateCommand:
		return a.handleCommand(ctx, upd)
	default:
		return nil
	}
}

func (a *App) buildCommandRouter() map[string]commandSpec {
	return map[string]commandSpec{
		"/broadcast": {
			defaultPolicy: policyAdmin,
			description:   "поставить рассылку в очередь для чата",
			handler: func(ctx context.Context, upd maxapi.Update) error {
				return a.enqueueBroadcast(ctx, upd.ChatID)
			},
		},
		"/help": {
			defaultPolicy: policyAnyUser,
			description:   "показать доступные команды",
			handler: func(ctx context.Context, upd maxapi.Update) error {
				return a.runHelp(ctx, upd.ChatID)
			},
		},
		"/status": {
			defaultPolicy: policyAnyUser,
			description:   "показать статус бота",
			handler: func(ctx context.Context, upd maxapi.Update) error {
				return a.runStatus(ctx, upd.ChatID)
			},
		},
	}
}

func (a *App) initBroadcastScheduler(ctx context.Context) {
	a.broadcastMu.Lock()
	defer a.broadcastMu.Unlock()
	a.broadcastCtx = ctx
	a.broadcastClosed = false
}

func (a *App) shutdownBroadcastScheduler() {
	a.broadcastMu.Lock()
	if a.broadcastClosed {
		a.broadcastMu.Unlock()
		return
	}
	a.broadcastClosed = true
	for chatID, queue := range a.broadcastQueues {
		close(queue)
		delete(a.broadcastQueues, chatID)
	}
	a.broadcastMu.Unlock()

	a.broadcastWorkersWg.Wait()
	a.broadcastTasksWg.Wait()
}

func (a *App) handleCommand(ctx context.Context, upd maxapi.Update) error {
	spec, ok := a.commandRouter[upd.Command]
	if !ok {
		return nil
	}

	policy, enabled := a.policyForCommand(upd.Command, spec.defaultPolicy)
	if !enabled {
		return nil
	}

	allowed, err := a.checkCommandPolicy(ctx, policy, upd.ChatID, upd.InitiatorID)
	if err != nil {
		return err
	}
	if !allowed {
		return a.client.SendChatMessage(ctx, upd.ChatID, "Команда доступна только администраторам чата.")
	}

	return spec.handler(ctx, upd)
}

func (a *App) policyForCommand(command string, defaultPolicy commandPolicy) (commandPolicy, bool) {
	policy, ok := a.commandPolicies[command]
	if !ok {
		return defaultPolicy, false
	}
	return policy, true
}

func (a *App) checkCommandPolicy(ctx context.Context, policy commandPolicy, chatID int64, userID int64) (bool, error) {
	switch policy {
	case policyAnyUser:
		return true, nil
	case policyAdmin:
		isAdmin, err := a.client.IsChatAdmin(ctx, chatID, userID)
		if err != nil {
			return false, fmt.Errorf("check admin permission: %w", err)
		}
		return isAdmin, nil
	default:
		return false, nil
	}
}

func (a *App) enqueueBroadcast(ctx context.Context, chatID int64) error {
	scheduled, duplicate, retryAfter := a.scheduleBroadcast(chatID)
	if duplicate {
		a.metrics.broadcastDeduplicated.Add(1)
		a.logEvent("broadcast_deduplicated", map[string]any{
			"chat_id":         chatID,
			"retry_after_ms":  retryAfter.Milliseconds(),
			"dedup_window_ms": a.broadcastDedupWind.Milliseconds(),
		})
		return a.client.SendChatMessage(ctx, chatID, fmt.Sprintf("Рассылка уже недавно запускалась. Повторите через %d сек.", int(retryAfter.Seconds())+1))
	}
	if !scheduled {
		a.metrics.broadcastQueueFull.Add(1)
		a.logEvent("broadcast_queue_full", map[string]any{
			"chat_id": chatID,
		})
		return a.client.SendChatMessage(ctx, chatID, "Очередь рассылки переполнена, попробуйте позже.")
	}
	a.metrics.broadcastQueued.Add(1)
	a.logEvent("broadcast_enqueued", map[string]any{
		"chat_id": chatID,
	})
	return a.client.SendChatMessage(ctx, chatID, "Рассылка поставлена в очередь.")
}

func (a *App) scheduleBroadcast(chatID int64) (scheduled bool, duplicate bool, retryAfter time.Duration) {
	a.broadcastMu.Lock()
	defer a.broadcastMu.Unlock()

	if a.broadcastClosed {
		return false, false, 0
	}

	now := time.Now()
	if last, exists := a.broadcastLastEnq[chatID]; exists {
		elapsed := now.Sub(last)
		if elapsed < a.broadcastDedupWind {
			return false, true, a.broadcastDedupWind - elapsed
		}
	}

	queue, exists := a.broadcastQueues[chatID]
	if !exists {
		queue = make(chan int64, 64)
		a.broadcastQueues[chatID] = queue
		a.broadcastWorkersWg.Add(1)
		go a.broadcastWorker(queue)
	}

	if len(queue) >= cap(queue) {
		return false, false, 0
	}

	a.broadcastLastEnq[chatID] = now
	a.broadcastTasksWg.Add(1)
	queue <- chatID
	return true, false, 0
}

func (a *App) broadcastWorker(queue <-chan int64) {
	defer a.broadcastWorkersWg.Done()

	for chatID := range queue {
		if err := a.executeBroadcast(a.broadcastCtx, chatID); err != nil {
			a.metrics.broadcastFailed.Add(1)
			a.logEvent("broadcast_worker_error", map[string]any{
				"chat_id": chatID,
				"error":   err.Error(),
			})
		}
		a.broadcastTasksWg.Done()
	}
}

func (a *App) executeBroadcast(ctx context.Context, chatID int64) error {
	a.metrics.broadcastStarted.Add(1)
	a.logEvent("broadcast_started", map[string]any{
		"chat_id": chatID,
	})

	members, err := a.memberService.List(ctx, chatID)
	if err != nil {
		return fmt.Errorf("list members: %w", err)
	}
	if len(members) == 0 {
		return errors.New("chat has no members for broadcast")
	}

	results := a.broadcastService.SendToMembers(ctx, members, a.broadcastMessage)
	success, failed := countResults(results)
	a.metrics.broadcastCompleted.Add(1)
	a.metrics.deliverySuccess.Add(int64(success))
	a.metrics.deliveryFailed.Add(int64(failed))
	a.logEvent("broadcast_finished", map[string]any{
		"chat_id":   chatID,
		"delivered": success,
		"failed":    failed,
	})

	summary := fmt.Sprintf("Рассылка завершена. Успешно: %d, ошибок: %d.", success, failed)
	return a.client.SendChatMessage(ctx, chatID, summary)
}

func (a *App) runHelp(ctx context.Context, chatID int64) error {
	commands := a.availableCommands()
	if len(commands) == 0 {
		return a.client.SendChatMessage(ctx, chatID, "Доступных команд нет.")
	}

	lines := make([]string, 0, len(commands)+1)
	lines = append(lines, "Доступные команды:")
	for _, command := range commands {
		desc := a.commandRouter[command].description
		lines = append(lines, fmt.Sprintf("- %s: %s", command, desc))
	}

	return a.client.SendChatMessage(ctx, chatID, strings.Join(lines, "\n"))
}

func (a *App) runStatus(ctx context.Context, chatID int64) error {
	snapshot := a.metrics.snapshot()
	message := fmt.Sprintf(
		"Статус: online\nТранспорт: Long Polling\nСервис рассылки: активен\nqueued=%d started=%d completed=%d failed=%d dedup=%d queue_full=%d delivered=%d delivery_failed=%d",
		snapshot.BroadcastQueued,
		snapshot.BroadcastStarted,
		snapshot.BroadcastCompleted,
		snapshot.BroadcastFailed,
		snapshot.BroadcastDeduplicated,
		snapshot.BroadcastQueueFull,
		snapshot.DeliverySuccess,
		snapshot.DeliveryFailed,
	)
	return a.client.SendChatMessage(ctx, chatID, message)
}

func (a *App) availableCommands() []string {
	commands := make([]string, 0, len(a.commandRouter))
	for command, spec := range a.commandRouter {
		if _, enabled := a.policyForCommand(command, spec.defaultPolicy); enabled {
			commands = append(commands, command)
		}
	}
	sort.Strings(commands)
	return commands
}

func (a *App) resolveCommandPolicies(input map[string]string) (map[string]commandPolicy, error) {
	if len(input) == 0 {
		result := make(map[string]commandPolicy, len(a.commandRouter))
		for command, spec := range a.commandRouter {
			result[command] = spec.defaultPolicy
		}
		return result, nil
	}

	result := make(map[string]commandPolicy, len(input))
	for command, raw := range input {
		spec, exists := a.commandRouter[command]
		if !exists {
			return nil, fmt.Errorf("unknown command in COMMAND_POLICIES: %s", command)
		}

		policy, err := parsePolicy(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid policy for %s: %w", command, err)
		}

		// Keep fallback path explicit and future-proof.
		if policy == "" {
			policy = spec.defaultPolicy
		}
		result[command] = policy
	}

	return result, nil
}

func countResults(results []model.DeliveryResult) (success int, failed int) {
	for _, result := range results {
		if result.Status == model.DeliveryOK {
			success++
			continue
		}
		failed++
	}
	return success, failed
}

func (a *App) logEvent(event string, fields map[string]any) {
	payload := map[string]any{
		"event": event,
		"ts":    time.Now().UTC().Format(time.RFC3339Nano),
	}
	for key, value := range fields {
		payload[key] = value
	}
	bytes, err := json.Marshal(payload)
	if err != nil {
		log.Printf("{\"event\":\"log_marshal_error\",\"error\":%q}", err.Error())
		return
	}
	log.Print(string(bytes))
}

type appMetrics struct {
	broadcastQueued       atomic.Int64
	broadcastStarted      atomic.Int64
	broadcastCompleted    atomic.Int64
	broadcastFailed       atomic.Int64
	broadcastDeduplicated atomic.Int64
	broadcastQueueFull    atomic.Int64
	deliverySuccess       atomic.Int64
	deliveryFailed        atomic.Int64
}

type appMetricsSnapshot struct {
	BroadcastQueued       int64
	BroadcastStarted      int64
	BroadcastCompleted    int64
	BroadcastFailed       int64
	BroadcastDeduplicated int64
	BroadcastQueueFull    int64
	DeliverySuccess       int64
	DeliveryFailed        int64
}

func (m *appMetrics) snapshot() appMetricsSnapshot {
	return appMetricsSnapshot{
		BroadcastQueued:       m.broadcastQueued.Load(),
		BroadcastStarted:      m.broadcastStarted.Load(),
		BroadcastCompleted:    m.broadcastCompleted.Load(),
		BroadcastFailed:       m.broadcastFailed.Load(),
		BroadcastDeduplicated: m.broadcastDeduplicated.Load(),
		BroadcastQueueFull:    m.broadcastQueueFull.Load(),
		DeliverySuccess:       m.deliverySuccess.Load(),
		DeliveryFailed:        m.deliveryFailed.Load(),
	}
}

func (a *App) RenderPrometheusMetrics() string {
	s := a.metrics.snapshot()

	lines := []string{
		"# HELP maxbot_broadcast_queued_total Number of broadcast jobs queued.",
		"# TYPE maxbot_broadcast_queued_total counter",
		fmt.Sprintf("maxbot_broadcast_queued_total %d", s.BroadcastQueued),
		"# HELP maxbot_broadcast_started_total Number of broadcast jobs started.",
		"# TYPE maxbot_broadcast_started_total counter",
		fmt.Sprintf("maxbot_broadcast_started_total %d", s.BroadcastStarted),
		"# HELP maxbot_broadcast_completed_total Number of broadcast jobs completed.",
		"# TYPE maxbot_broadcast_completed_total counter",
		fmt.Sprintf("maxbot_broadcast_completed_total %d", s.BroadcastCompleted),
		"# HELP maxbot_broadcast_failed_total Number of broadcast jobs failed.",
		"# TYPE maxbot_broadcast_failed_total counter",
		fmt.Sprintf("maxbot_broadcast_failed_total %d", s.BroadcastFailed),
		"# HELP maxbot_broadcast_deduplicated_total Number of deduplicated broadcast requests.",
		"# TYPE maxbot_broadcast_deduplicated_total counter",
		fmt.Sprintf("maxbot_broadcast_deduplicated_total %d", s.BroadcastDeduplicated),
		"# HELP maxbot_broadcast_queue_full_total Number of rejected broadcasts due to full queue.",
		"# TYPE maxbot_broadcast_queue_full_total counter",
		fmt.Sprintf("maxbot_broadcast_queue_full_total %d", s.BroadcastQueueFull),
		"# HELP maxbot_delivery_success_total Number of successful direct deliveries.",
		"# TYPE maxbot_delivery_success_total counter",
		fmt.Sprintf("maxbot_delivery_success_total %d", s.DeliverySuccess),
		"# HELP maxbot_delivery_failed_total Number of failed direct deliveries.",
		"# TYPE maxbot_delivery_failed_total counter",
		fmt.Sprintf("maxbot_delivery_failed_total %d", s.DeliveryFailed),
	}

	return strings.Join(lines, "\n") + "\n"
}
