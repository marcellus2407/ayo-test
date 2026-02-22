package domain

import "time"

type WinnerType string

const (
	Home WinnerType = "home"
	Away WinnerType = "away"
	Draw WinnerType = "draw"
)

type TopScorer struct {
	Player             *Player `json:"player,omitempty"`
	ExternalPlayerName *string `json:"externalPlayerName,omitempty"`
	TotalGoals         int     `json:"totalGoals"`
}

type Match struct {
	ID           uint64              `json:"id"`
	KickoffAt    time.Time           `json:"kickoffAt"`
	Participants []*MatchParticipant `json:"participants,omitempty"`
	CreatedAt    time.Time           `json:"createdAt"`
	UpdatedAt    time.Time           `json:"updatedAt"`
	DeletedAt    *time.Time          `json:"deletedAt,omitempty"`
	Winner       WinnerType          `json:"winner"`
	TopScorer    *TopScorer          `json:"topScorer,omitempty"`
}

type MatchRequest struct {
	KickoffAt    time.Time                 `json:"kickoffAt"`
	Participants []MatchParticipantRequest `json:"participants"`
}
