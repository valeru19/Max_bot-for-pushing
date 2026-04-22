package testkit

import "maxbot/internal/platform/maxapi"

func UpdateCommand(chatID int64, initiatorID int64, command string) maxapi.Update {
	return maxapi.Update{
		Type:        maxapi.UpdateCommand,
		ChatID:      chatID,
		InitiatorID: initiatorID,
		Command:     command,
	}
}

func DefaultMembers() []maxapi.Member {
	return []maxapi.Member{
		{UserID: 1, Username: "u1", DisplayName: "User One"},
		{UserID: 2, Username: "u2", DisplayName: "User Two"},
		{UserID: 3, Username: "u3", DisplayName: "User Three"},
	}
}
