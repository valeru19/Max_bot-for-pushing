package maxapi

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

type MockClient struct {
	mu      sync.RWMutex
	members map[int64][]Member
	admins  map[int64]map[int64]bool
}

func NewMockClient() *MockClient {
	return &MockClient{
		members: map[int64][]Member{
			1001: {
				{UserID: 101, Username: "ivanov", DisplayName: "Иван Иванов"},
				{UserID: 102, Username: "petrova", DisplayName: "Мария Петрова"},
				{UserID: 103, Username: "sidorov", DisplayName: "Петр Сидоров"},
			},
		},
		admins: map[int64]map[int64]bool{
			1001: {
				9000: true,
			},
		},
	}
}

func (c *MockClient) GetUpdates(ctx context.Context) (<-chan Update, <-chan error) {
	updates := make(chan Update)
	errs := make(chan error)

	go func() {
		defer close(updates)
		defer close(errs)

		// Demo script for local development without a token.
		script := []Update{
			{Type: UpdateAddedToChat, ChatID: 1001, InitiatorID: 9000},
			{Type: UpdateCommand, ChatID: 1001, InitiatorID: 9000, Command: "/broadcast"},
		}

		for _, upd := range script {
			select {
			case <-ctx.Done():
				return
			case updates <- upd:
				time.Sleep(200 * time.Millisecond)
			}
		}
	}()

	return updates, errs
}

func (c *MockClient) SendChatMessage(ctx context.Context, chatID int64, text string) error {
	log.Printf("[MOCK] chat message to chat=%d text=%q", chatID, text)
	return nil
}

func (c *MockClient) ListChatMembers(ctx context.Context, chatID int64) ([]Member, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	members, ok := c.members[chatID]
	if !ok {
		return nil, fmt.Errorf("chat %d not found in mock storage", chatID)
	}
	return members, nil
}

func (c *MockClient) SendDirectMessage(ctx context.Context, userID int64, text string) error {
	log.Printf("[MOCK] direct message to user=%d text=%q", userID, text)
	return nil
}

func (c *MockClient) IsChatAdmin(ctx context.Context, chatID int64, userID int64) (bool, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if chatAdmins, ok := c.admins[chatID]; ok {
		return chatAdmins[userID], nil
	}
	return false, nil
}
