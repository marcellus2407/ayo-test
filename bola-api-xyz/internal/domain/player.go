package domain

import "time"

type Player struct {
	ID           uint64     `json:"id"`
	RefPlayerID  uint64     `json:"ref_id,omitempty"`
	Team         *Team      `json:"team,omitempty"`
	Name         string     `json:"name"`
	HeightCM     uint16     `json:"heightCm"`
	WeightKG     uint16     `json:"weightKg"`
	Position     string     `json:"position"`
	JerseyNumber uint8      `json:"jerseyNumber"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	DeletedAt    *time.Time `json:"deletedAt,omitempty"`
}

type PlayerRequest struct {
	TeamID       uint64 `json:"teamId"`
	Name         string `json:"name"`
	HeightCM     uint16 `json:"heightCm"`
	WeightKG     uint16 `json:"weightKg"`
	Position     string `json:"position"`
	JerseyNumber uint8  `json:"jerseyNumber"`
}
