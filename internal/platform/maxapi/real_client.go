package maxapi

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	maxbot "github.com/max-messenger/max-bot-api-client-go"
	"github.com/max-messenger/max-bot-api-client-go/schemes"
)

const (
	retryAttempts = 3
	retryBaseWait = 200 * time.Millisecond
)

type RealClient struct {
	api     *maxbot.Api
	initErr error
}

func NewRealClient(token string) *RealClient {
	api, err := maxbot.New(token)
	return &RealClient{
		api:     api,
		initErr: err,
	}
}

func (c *RealClient) GetUpdates(ctx context.Context) (<-chan Update, <-chan error) {
	updates := make(chan Update)
	errs := make(chan error)

	go func() {
		defer close(updates)
		defer close(errs)

		if c.initErr != nil {
			errs <- fmt.Errorf("max api init: %w", c.initErr)
			return
		}

		rawUpdates := c.api.GetUpdates(ctx)
		rawErrors := c.api.GetErrors()

		for {
			select {
			case <-ctx.Done():
				return
			case err, ok := <-rawErrors:
				if !ok {
					rawErrors = nil
					continue
				}
				if err != nil {
					errs <- fmt.Errorf("max api polling: %w", err)
				}
			case upd, ok := <-rawUpdates:
				if !ok {
					return
				}

				mapped, ok := mapUpdate(upd)
				if !ok {
					continue
				}
				updates <- mapped
			}
		}
	}()

	return updates, errs
}

func (c *RealClient) SendChatMessage(ctx context.Context, chatID int64, text string) error {
	if c.initErr != nil {
		return fmt.Errorf("max api init: %w", c.initErr)
	}

	msg := maxbot.NewMessage().SetChat(chatID).SetText(text)
	return withRetry(ctx, func() error {
		return c.api.Messages.Send(ctx, msg)
	})
}

func (c *RealClient) ListChatMembers(ctx context.Context, chatID int64) ([]Member, error) {
	if c.initErr != nil {
		return nil, fmt.Errorf("max api init: %w", c.initErr)
	}

	var result []Member
	var marker int64

	for {
		var page *schemes.ChatMembersList
		err := withRetry(ctx, func() error {
			var innerErr error
			page, innerErr = c.api.Chats.GetChatMembers(ctx, chatID, 100, marker)
			return innerErr
		})
		if err != nil {
			return nil, err
		}

		for _, member := range page.Members {
			result = append(result, Member{
				UserID:      member.UserId,
				Username:    member.Username,
				DisplayName: member.Name,
			})
		}

		if page.Marker == nil || *page.Marker == 0 {
			break
		}
		marker = *page.Marker
	}

	return result, nil
}

func (c *RealClient) IsChatAdmin(ctx context.Context, chatID int64, userID int64) (bool, error) {
	if c.initErr != nil {
		return false, fmt.Errorf("max api init: %w", c.initErr)
	}

	var members *schemes.ChatMembersList
	err := withRetry(ctx, func() error {
		var innerErr error
		members, innerErr = c.api.Chats.GetSpecificChatMembers(ctx, chatID, []int64{userID})
		return innerErr
	})
	if err != nil {
		return false, err
	}
	if members == nil || len(members.Members) == 0 {
		return false, nil
	}

	member := members.Members[0]
	return member.IsAdmin || member.IsOwner, nil
}

func (c *RealClient) SendDirectMessage(ctx context.Context, userID int64, text string) error {
	if c.initErr != nil {
		return fmt.Errorf("max api init: %w", c.initErr)
	}

	msg := maxbot.NewMessage().SetUser(userID).SetText(text)
	return withRetry(ctx, func() error {
		return c.api.Messages.Send(ctx, msg)
	})
}

func mapUpdate(upd schemes.UpdateInterface) (Update, bool) {
	switch u := upd.(type) {
	case *schemes.BotAddedToChatUpdate:
		return Update{
			Type:        UpdateAddedToChat,
			ChatID:      u.ChatId,
			InitiatorID: u.User.UserId,
		}, true
	case *schemes.MessageCreatedUpdate:
		command, commandArg, ok := parseCommand(u.Message.Body.Text)
		if !ok {
			return Update{}, false
		}
		return Update{
			Type:        UpdateCommand,
			ChatID:      u.Message.Recipient.ChatId,
			InitiatorID: u.Message.Sender.UserId,
			Command:     command,
			CommandArg:  commandArg,
		}, true
	default:
		return Update{}, false
	}
}

func parseCommand(text string) (command string, commandArg string, ok bool) {
	raw := strings.TrimSpace(text)
	if raw == "" || !strings.HasPrefix(raw, "/") {
		return "", "", false
	}

	parts := strings.Fields(raw)
	command = parts[0]
	if len(parts) > 1 {
		commandArg = strings.Join(parts[1:], " ")
	}
	return command, commandArg, true
}

func withRetry(ctx context.Context, fn func() error) error {
	var lastErr error

	for attempt := 0; attempt < retryAttempts; attempt++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		err := fn()
		if err == nil {
			return nil
		}
		lastErr = err

		if !isRetryable(err) || attempt == retryAttempts-1 {
			return err
		}

		wait := retryBaseWait * time.Duration(1<<attempt)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}

	return lastErr
}

func isRetryable(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}

	var timeoutErr *maxbot.TimeoutError
	if errors.As(err, &timeoutErr) {
		return true
	}

	var networkErr *maxbot.NetworkError
	if errors.As(err, &networkErr) {
		return true
	}

	var apiErr *maxbot.APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code >= 500
	}

	return false
}
