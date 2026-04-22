package maxapi

import (
	"context"

	"maxbot/internal/config"
)

type UpdateType string

const (
	UpdateAddedToChat UpdateType = "added_to_chat"
	UpdateCommand     UpdateType = "command"
)

type Update struct {
	Type        UpdateType
	ChatID      int64
	InitiatorID int64
	Command     string
	CommandArg  string
}

type Member struct {
	UserID      int64
	Username    string
	DisplayName string
}

type Client interface {
	GetUpdates(ctx context.Context) (<-chan Update, <-chan error)
	SendChatMessage(ctx context.Context, chatID int64, text string) error
	ListChatMembers(ctx context.Context, chatID int64) ([]Member, error)
	IsChatAdmin(ctx context.Context, chatID int64, userID int64) (bool, error)
	SendDirectMessage(ctx context.Context, userID int64, text string) error
}

func NewClient(cfg config.Config) Client {
	if cfg.MockMode {
		return NewMockClient()
	}
	return NewRealClient(cfg.Token)
}
