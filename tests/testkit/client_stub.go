package testkit

import (
	"context"
	"errors"
	"sync"

	"maxbot/internal/platform/maxapi"
)

type ClientStub struct {
	mu sync.Mutex

	Updates []maxapi.Update
	Errs    []error

	ChatMessages   []string
	DirectMessages []int64
	ListCalls      int

	ChatMembers    []maxapi.Member
	ChatMembersErr error

	IsAdmin    bool
	IsAdminErr error

	SendDirectErrByUser map[int64]error
}

func (s *ClientStub) GetUpdates(ctx context.Context) (<-chan maxapi.Update, <-chan error) {
	updates := make(chan maxapi.Update)
	errs := make(chan error)

	go func() {
		defer close(updates)
		defer close(errs)

		for _, upd := range s.Updates {
			select {
			case <-ctx.Done():
				return
			case updates <- upd:
			}
		}

		for _, err := range s.Errs {
			select {
			case <-ctx.Done():
				return
			case errs <- err:
			}
		}
	}()

	return updates, errs
}

func (s *ClientStub) SendChatMessage(ctx context.Context, chatID int64, text string) error {
	s.mu.Lock()
	s.ChatMessages = append(s.ChatMessages, text)
	s.mu.Unlock()
	return nil
}

func (s *ClientStub) ListChatMembers(ctx context.Context, chatID int64) ([]maxapi.Member, error) {
	s.mu.Lock()
	s.ListCalls++
	s.mu.Unlock()
	if s.ChatMembersErr != nil {
		return nil, s.ChatMembersErr
	}
	if s.ChatMembers != nil {
		return s.ChatMembers, nil
	}
	return []maxapi.Member{
		{UserID: 1},
		{UserID: 2},
	}, nil
}

func (s *ClientStub) IsChatAdmin(ctx context.Context, chatID int64, userID int64) (bool, error) {
	if s.IsAdminErr != nil {
		return false, s.IsAdminErr
	}
	return s.IsAdmin, nil
}

func (s *ClientStub) SendDirectMessage(ctx context.Context, userID int64, text string) error {
	s.mu.Lock()
	s.DirectMessages = append(s.DirectMessages, userID)
	s.mu.Unlock()
	if s.SendDirectErrByUser != nil {
		if err, ok := s.SendDirectErrByUser[userID]; ok {
			return err
		}
	}
	return nil
}

func Err(text string) error {
	return errors.New(text)
}
