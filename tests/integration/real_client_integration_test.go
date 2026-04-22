package integration

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	maxbot "github.com/max-messenger/max-bot-api-client-go"
	"maxbot/internal/platform/maxapi"
)

func requireIntegrationToken(t *testing.T) string {
	t.Helper()

	if os.Getenv("RUN_INTEGRATION_TESTS") != "true" {
		t.Skip("set RUN_INTEGRATION_TESTS=true to run integration tests")
	}

	token := os.Getenv("BOT_TOKEN")
	if token == "" {
		t.Skip("set BOT_TOKEN to run real MAX API integration tests")
	}
	return token
}

func parseInt64Env(t *testing.T, key string) int64 {
	t.Helper()

	raw := os.Getenv(key)
	if raw == "" {
		t.Skipf("set %s to run this integration test", key)
	}

	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		t.Fatalf("%s must be int64, got %q: %v", key, raw, err)
	}
	return value
}

func requireIntegrationSendAllowed(t *testing.T) {
	t.Helper()
	if os.Getenv("INTEGRATION_ALLOW_SEND") != "true" {
		t.Skip("set INTEGRATION_ALLOW_SEND=true to run message sending integration test")
	}
}

func integrationDeleteAllowed() bool {
	return os.Getenv("INTEGRATION_ALLOW_DELETE") == "true"
}

func integrationSendTag() string {
	tag := strings.TrimSpace(os.Getenv("INTEGRATION_SEND_TAG"))
	if tag == "" {
		tag = "default"
	}
	return tag
}

func buildIntegrationMessage(marker string) (text string, requestID int64, ts string) {
	requestID = time.Now().UnixNano()
	ts = time.Now().UTC().Format(time.RFC3339Nano)
	text = fmt.Sprintf(
		"[integration-test][%s][request-id=%d][ts=%s] MAXbot send check",
		marker,
		requestID,
		ts,
	)
	return text, requestID, ts
}

func waitForMessageContains(ctx context.Context, token string, chatID int64, needle string) (string, error) {
	api, err := maxbot.New(token)
	if err != nil {
		return "", fmt.Errorf("init max api client for verification: %w", err)
	}

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("verification timeout waiting for marker %q: %w", needle, ctx.Err())
		case <-ticker.C:
			list, err := api.Messages.GetMessages(ctx, chatID, nil, 0, 0, 20)
			if err != nil {
				continue
			}
			for _, message := range list.Messages {
				if strings.Contains(message.Body.Text, needle) {
					return message.Body.Mid, nil
				}
			}
		}
	}
}

func TestIntegration_RealClient_GetUpdates_StopsOnCancel(t *testing.T) {
	token := requireIntegrationToken(t)

	client := maxapi.NewRealClient(token)
	ctx, cancel := context.WithCancel(context.Background())
	updates, errs := client.GetUpdates(ctx)

	cancel()

	deadline := time.After(5 * time.Second)
	updatesClosed := false
	errsClosed := false

	for !updatesClosed || !errsClosed {
		select {
		case _, ok := <-updates:
			if !ok {
				updatesClosed = true
			}
		case _, ok := <-errs:
			if !ok {
				errsClosed = true
			}
		case <-deadline:
			t.Fatalf("expected updates and errs channels to close after cancel, got updatesClosed=%v errsClosed=%v", updatesClosed, errsClosed)
		}
	}
}

func TestIntegration_RealClient_ListChatMembers_OnTestChat(t *testing.T) {
	token := requireIntegrationToken(t)
	chatID := parseInt64Env(t, "INTEGRATION_CHAT_ID")

	client := maxapi.NewRealClient(token)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	members, err := client.ListChatMembers(ctx, chatID)
	if err != nil {
		t.Fatalf("ListChatMembers failed: %v", err)
	}
	if members == nil {
		t.Fatalf("expected members slice (possibly empty), got nil")
	}
}

func TestIntegration_RealClient_IsChatAdmin_OnKnownAdminUser(t *testing.T) {
	token := requireIntegrationToken(t)
	chatID := parseInt64Env(t, "INTEGRATION_CHAT_ID")
	adminUserID := parseInt64Env(t, "INTEGRATION_ADMIN_USER_ID")

	client := maxapi.NewRealClient(token)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	isAdmin, err := client.IsChatAdmin(ctx, chatID, adminUserID)
	if err != nil {
		t.Fatalf("IsChatAdmin failed: %v", err)
	}
	if !isAdmin {
		t.Fatalf("expected user %d to be admin in chat %d", adminUserID, chatID)
	}
}

func TestIntegration_RealClient_SendChatMessage_ToTestChat(t *testing.T) {
	token := requireIntegrationToken(t)
	requireIntegrationSendAllowed(t)
	chatID := parseInt64Env(t, "INTEGRATION_CHAT_ID")
	marker := integrationSendTag()

	client := maxapi.NewRealClient(token)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	text, requestID, ts := buildIntegrationMessage(marker)
	t.Logf("send integration message marker=%s request_id=%d ts=%s chat_id=%d", marker, requestID, ts, chatID)

	err := client.SendChatMessage(ctx, chatID, text)
	if err != nil {
		t.Fatalf("SendChatMessage failed: %v", err)
	}
	t.Logf("message sent successfully request_id=%d", requestID)

	verifyCtx, verifyCancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer verifyCancel()
	messageID, err := waitForMessageContains(verifyCtx, token, chatID, fmt.Sprintf("request-id=%d", requestID))
	if err != nil {
		t.Fatalf("failed to confirm sent message in chat history: %v", err)
	}
	t.Logf("message verification completed request_id=%d message_id=%s", requestID, messageID)

	if integrationDeleteAllowed() {
		api, initErr := maxbot.New(token)
		if initErr != nil {
			t.Fatalf("failed to init api for delete: %v", initErr)
		}

		deleteCtx, deleteCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer deleteCancel()
		_, deleteErr := api.Messages.DeleteMessage(deleteCtx, messageID)
		if deleteErr != nil {
			t.Fatalf("failed to delete integration message request_id=%d message_id=%s: %v", requestID, messageID, deleteErr)
		}
		t.Logf("integration message deleted request_id=%d message_id=%s", requestID, messageID)
	}
}
