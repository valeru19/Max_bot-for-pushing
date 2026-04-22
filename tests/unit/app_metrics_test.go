package tests

import (
	"strings"
	"testing"
	"time"

	"maxbot/internal/bot"
	"maxbot/internal/services/broadcast"
	"maxbot/internal/services/members"
	"maxbot/tests/testkit"
)

func TestApp_RenderPrometheusMetrics_ContainsExpectedFamilies(t *testing.T) {
	client := &testkit.ClientStub{}
	memberService := members.NewService(client)
	broadcastService := broadcast.NewService(client, time.Millisecond)

	app, err := bot.NewApp(
		client,
		memberService,
		broadcastService,
		map[string]string{"/status": "any_user"},
		"welcome",
		"broadcast",
	)
	if err != nil {
		t.Fatalf("expected no app init error, got %v", err)
	}

	metrics := app.RenderPrometheusMetrics()
	expected := []string{
		"maxbot_broadcast_queued_total",
		"maxbot_broadcast_started_total",
		"maxbot_broadcast_completed_total",
		"maxbot_broadcast_failed_total",
		"maxbot_broadcast_deduplicated_total",
		"maxbot_broadcast_queue_full_total",
		"maxbot_delivery_success_total",
		"maxbot_delivery_failed_total",
	}
	for _, metric := range expected {
		if !strings.Contains(metrics, metric) {
			t.Fatalf("expected metrics output to contain %q, got:\n%s", metric, metrics)
		}
	}
}
