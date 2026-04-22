package tests

import (
	"context"
	"testing"

	"maxbot/internal/services/members"
	"maxbot/tests/testkit"
)

func TestMembersService_ReturnsMembers(t *testing.T) {
	client := &testkit.ClientStub{
		ChatMembers: testkit.DefaultMembers()[:2],
	}

	service := members.NewService(client)
	list, err := service.List(context.Background(), 1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 members, got %d", len(list))
	}
}

func TestMembersService_ReturnsError(t *testing.T) {
	client := &testkit.ClientStub{
		ChatMembersErr: testkit.Err("members error"),
	}

	service := members.NewService(client)
	_, err := service.List(context.Background(), 1)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
