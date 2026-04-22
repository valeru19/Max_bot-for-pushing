package tests

import (
	"context"
	"strings"
	"testing"
	"time"

	"maxbot/internal/bot"
	"maxbot/internal/platform/maxapi"
	"maxbot/internal/services/broadcast"
	"maxbot/internal/services/members"
	"maxbot/tests/testkit"
)

func TestBotApp_BroadcastDeniedForNonAdmin(t *testing.T) {
	client := &testkit.ClientStub{
		IsAdmin: false,
		Updates: []maxapi.Update{
			testkit.UpdateCommand(1001, 555, "/broadcast"),
		},
	}

	memberService := members.NewService(client)
	broadcastService := broadcast.NewService(client, time.Millisecond)
	app, err := bot.NewApp(
		client,
		memberService,
		broadcastService,
		map[string]string{"/broadcast": "admin_only"},
		"welcome",
		"broadcast",
	)
	if err != nil {
		t.Fatalf("expected no app init error, got %v", err)
	}

	if err = app.Run(context.Background()); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(client.ChatMessages) != 1 || client.ChatMessages[0] != "Команда доступна только администраторам чата." {
		t.Fatalf("expected denial message, got %#v", client.ChatMessages)
	}
	if len(client.DirectMessages) != 0 {
		t.Fatalf("expected no direct messages, got %d", len(client.DirectMessages))
	}
	if client.ListCalls != 0 {
		t.Fatalf("expected no members lookup, got %d", client.ListCalls)
	}
}

func TestBotApp_BroadcastIgnoredWhenCommandDisabled(t *testing.T) {
	client := &testkit.ClientStub{
		IsAdmin: true,
		Updates: []maxapi.Update{
			testkit.UpdateCommand(1001, 555, "/broadcast"),
		},
	}

	memberService := members.NewService(client)
	broadcastService := broadcast.NewService(client, time.Millisecond)
	app, err := bot.NewApp(
		client,
		memberService,
		broadcastService,
		map[string]string{"/help": "any_user"},
		"welcome",
		"broadcast",
	)
	if err != nil {
		t.Fatalf("expected no app init error, got %v", err)
	}

	if err = app.Run(context.Background()); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(client.ChatMessages) != 0 {
		t.Fatalf("expected no chat messages, got %d", len(client.ChatMessages))
	}
	if len(client.DirectMessages) != 0 {
		t.Fatalf("expected no direct messages, got %d", len(client.DirectMessages))
	}
	if client.ListCalls != 0 {
		t.Fatalf("expected no members lookup, got %d", client.ListCalls)
	}
}

func TestBotApp_BroadcastAllowedForNonAdminWhenPolicyDisabled(t *testing.T) {
	client := &testkit.ClientStub{
		IsAdmin: false,
		Updates: []maxapi.Update{
			testkit.UpdateCommand(1001, 555, "/broadcast"),
		},
	}

	memberService := members.NewService(client)
	broadcastService := broadcast.NewService(client, time.Millisecond)
	app, err := bot.NewApp(
		client,
		memberService,
		broadcastService,
		map[string]string{"/broadcast": "any_user"},
		"welcome",
		"broadcast",
	)
	if err != nil {
		t.Fatalf("expected no app init error, got %v", err)
	}

	if err = app.Run(context.Background()); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(client.DirectMessages) != 2 {
		t.Fatalf("expected broadcast to 2 users, got %d", len(client.DirectMessages))
	}
	if len(client.ChatMessages) != 2 {
		t.Fatalf("expected queue+summary messages, got %d", len(client.ChatMessages))
	}
	foundAck := false
	for _, message := range client.ChatMessages {
		if message == "Рассылка поставлена в очередь." {
			foundAck = true
			break
		}
	}
	if !foundAck {
		t.Fatalf("expected queue ack message, got %#v", client.ChatMessages)
	}
	if client.ListCalls != 1 {
		t.Fatalf("expected one members lookup, got %d", client.ListCalls)
	}
}

func TestBotApp_HelpCommandReturnsAvailableCommands(t *testing.T) {
	client := &testkit.ClientStub{
		IsAdmin: true,
		Updates: []maxapi.Update{
			testkit.UpdateCommand(1001, 555, "/help"),
		},
	}

	memberService := members.NewService(client)
	broadcastService := broadcast.NewService(client, time.Millisecond)
	app, err := bot.NewApp(
		client,
		memberService,
		broadcastService,
		map[string]string{
			"/broadcast": "admin_only",
			"/help":      "any_user",
			"/status":    "any_user",
		},
		"welcome",
		"broadcast",
	)
	if err != nil {
		t.Fatalf("expected no app init error, got %v", err)
	}

	if err = app.Run(context.Background()); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(client.ChatMessages) != 1 {
		t.Fatalf("expected one help message, got %d", len(client.ChatMessages))
	}
	message := client.ChatMessages[0]
	if !(strings.Contains(message, "/broadcast") && strings.Contains(message, "/help") && strings.Contains(message, "/status")) {
		t.Fatalf("expected help to include all commands, got %q", message)
	}
}

func TestBotApp_StatusCommandReturnsStatus(t *testing.T) {
	client := &testkit.ClientStub{
		IsAdmin: true,
		Updates: []maxapi.Update{
			testkit.UpdateCommand(1001, 555, "/status"),
		},
	}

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

	if err = app.Run(context.Background()); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(client.ChatMessages) != 1 {
		t.Fatalf("expected one status message, got %d", len(client.ChatMessages))
	}
	if !strings.Contains(client.ChatMessages[0], "Статус: online") {
		t.Fatalf("unexpected status message: %q", client.ChatMessages[0])
	}
}

func TestBotApp_NewAppFailsOnUnknownCommandPolicyCommand(t *testing.T) {
	client := &testkit.ClientStub{}
	memberService := members.NewService(client)
	broadcastService := broadcast.NewService(client, time.Millisecond)

	_, err := bot.NewApp(
		client,
		memberService,
		broadcastService,
		map[string]string{"/unknown": "any_user"},
		"welcome",
		"broadcast",
	)
	if err == nil {
		t.Fatal("expected app init error for unknown command, got nil")
	}
}

func TestBotApp_BroadcastScheduler_ProcessesMultipleChats(t *testing.T) {
	client := &testkit.ClientStub{
		IsAdmin: true,
		Updates: []maxapi.Update{
			testkit.UpdateCommand(1001, 555, "/broadcast"),
			testkit.UpdateCommand(1002, 556, "/broadcast"),
		},
	}

	memberService := members.NewService(client)
	broadcastService := broadcast.NewService(client, time.Millisecond)
	app, err := bot.NewApp(
		client,
		memberService,
		broadcastService,
		map[string]string{"/broadcast": "any_user"},
		"welcome",
		"broadcast",
	)
	if err != nil {
		t.Fatalf("expected no app init error, got %v", err)
	}

	if err = app.Run(context.Background()); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if client.ListCalls != 2 {
		t.Fatalf("expected two members lookups for two chats, got %d", client.ListCalls)
	}
	if len(client.DirectMessages) != 4 {
		t.Fatalf("expected 4 direct messages (2 chats x 2 users), got %d", len(client.DirectMessages))
	}
	if len(client.ChatMessages) != 4 {
		t.Fatalf("expected 4 chat messages (2 queue ack + 2 summary), got %d", len(client.ChatMessages))
	}
}

func TestBotApp_BroadcastDedup_DropsImmediateDuplicate(t *testing.T) {
	client := &testkit.ClientStub{
		IsAdmin: true,
		Updates: []maxapi.Update{
			testkit.UpdateCommand(1001, 555, "/broadcast"),
			testkit.UpdateCommand(1001, 555, "/broadcast"),
		},
	}

	memberService := members.NewService(client)
	broadcastService := broadcast.NewService(client, time.Millisecond)
	app, err := bot.NewApp(
		client,
		memberService,
		broadcastService,
		map[string]string{"/broadcast": "any_user"},
		"welcome",
		"broadcast",
	)
	if err != nil {
		t.Fatalf("expected no app init error, got %v", err)
	}

	if err = app.Run(context.Background()); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if client.ListCalls != 1 {
		t.Fatalf("expected one members lookup after dedup, got %d", client.ListCalls)
	}
	if len(client.DirectMessages) != 2 {
		t.Fatalf("expected one broadcast (2 direct messages), got %d", len(client.DirectMessages))
	}

	foundDedupMessage := false
	for _, message := range client.ChatMessages {
		if strings.Contains(message, "Рассылка уже недавно запускалась") {
			foundDedupMessage = true
			break
		}
	}
	if !foundDedupMessage {
		t.Fatalf("expected dedup warning message, got %#v", client.ChatMessages)
	}
}
