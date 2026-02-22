package domain

import "time"

type MatchGoal struct {
	ID                 uint64     `json:"id"`
	Player             *Player    `json:"player,omitempty"`
	ExternalPlayerName *string    `json:"externalPlayerName,omitempty"`
	Minute             uint16     `json:"minute"`
	ExtraMinute        uint16     `json:"extraMinute"`
	CreatedAt          time.Time  `json:"createdAt"`
	DeletedAt          *time.Time `json:"deletedAt,omitempty"`
}

type MatchGoalRequest struct {
	ParticipantID      uint64  `json:"participantId" binding:"required"`
	PlayerID           *uint64 `json:"playerId"`
	ExternalPlayerName *string `json:"externalPlayerName"`
	Minute             uint16  `json:"minute" binding:"required"`
	ExtraMinute        uint16  `json:"extraMinute"`
}
