package domain

import "time"

type MatchParticipant struct {
	ID               uint64        `json:"id"`
	Team             *Team         `json:"team,omitempty"`
	ExternalTeamName *string       `json:"externalTeamName,omitempty"`
	IsHome           bool          `json:"isHome"`
	CreatedAt        time.Time     `json:"createdAt"`
	DeletedAt        *time.Time    `json:"deletedAt,omitempty"`
	Goals            *[]*MatchGoal `json:"goals,omitempty"`
	TotalGoals       int           `json:"totalGoals"`
	TotalWin         *int          `json:"totalWin,omitempty"`
}

type MatchParticipantRequest struct {
	MatchID          uint64  `json:"matchId"`
	TeamID           *uint64 `json:"teamId,omitempty"`
	ExternalTeamName *string `json:"externalTeamName,omitempty"`
	IsHome           bool    `json:"isHome"`
}
