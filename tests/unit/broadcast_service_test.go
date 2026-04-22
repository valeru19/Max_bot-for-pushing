package tests

import (
	"context"
	"testing"
	"time"

	"maxbot/internal/model"
	"maxbot/internal/services/broadcast"
	"maxbot/tests/testkit"
)

func TestBroadcastService_ContinuesAfterError(t *testing.T) {
	client := &testkit.ClientStub{
		SendDirectErrByUser: map[int64]error{
			2: testkit.Err("mock send error"),
		},
	}
	service := broadcast.NewService(client, 0)

	results := service.SendToMembers(context.Background(), testkit.DefaultMembers(), "test")
	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}

	if results[0].Status != model.DeliveryOK {
		t.Fatalf("user 1 should be delivered, got %s", results[0].Status)
	}
	if results[1].Status != model.DeliveryError {
		t.Fatalf("user 2 should be error, got %s", results[1].Status)
	}
	if results[2].Status != model.DeliveryOK {
		t.Fatalf("user 3 should be delivered, got %s", results[2].Status)
	}
}

func TestBroadcastService_HonorsContextCancel(t *testing.T) {
	client := &testkit.ClientStub{}
	service := broadcast.NewService(client, time.Second)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	results := service.SendToMembers(ctx, testkit.DefaultMembers()[:2], "test")
	if len(results) > 1 {
		t.Fatalf("expected early stop after cancel, got %d results", len(results))
	}
}
