package members

import (
	"context"

	"maxbot/internal/platform/maxapi"
)

type Service struct {
	client maxapi.Client
}

func NewService(client maxapi.Client) *Service {
	return &Service{client: client}
}

func (s *Service) List(ctx context.Context, chatID int64) ([]maxapi.Member, error) {
	return s.client.ListChatMembers(ctx, chatID)
}
