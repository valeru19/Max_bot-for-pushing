package broadcast

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"maxbot/internal/model"
	"maxbot/internal/platform/maxapi"
)

type Service struct {
	client maxapi.Client
	delay  time.Duration
}

func NewService(client maxapi.Client, delay time.Duration) *Service {
	return &Service{
		client: client,
		delay:  delay,
	}
}

func (s *Service) SendToMembers(ctx context.Context, members []maxapi.Member, text string) []model.DeliveryResult {
	results := make([]model.DeliveryResult, 0, len(members))

	for i, member := range members {
		if i > 0 {
			select {
			case <-ctx.Done():
				return results
			case <-time.After(s.delay):
			}
		}

		err := s.client.SendDirectMessage(ctx, member.UserID, text)
		if err != nil {
			result := model.DeliveryResult{
				UserID: member.UserID,
				Status: model.DeliveryError,
				Error:  err.Error(),
			}
			results = append(results, result)
			logDeliveryEvent("broadcast_delivery_error", member.UserID, err.Error())
			continue
		}

		result := model.DeliveryResult{
			UserID: member.UserID,
			Status: model.DeliveryOK,
		}
		results = append(results, result)
		logDeliveryEvent("broadcast_delivery_ok", member.UserID, "")
	}

	return results
}

func logDeliveryEvent(event string, userID int64, errText string) {
	payload := map[string]any{
		"event":   event,
		"user_id": userID,
	}
	if errText != "" {
		payload["error"] = errText
	}
	bytes, err := json.Marshal(payload)
	if err != nil {
		log.Printf("{\"event\":\"log_marshal_error\",\"error\":%q}", err.Error())
		return
	}
	log.Print(string(bytes))
}
