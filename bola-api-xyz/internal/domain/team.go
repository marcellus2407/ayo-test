package domain

import "time"

type Team struct {
	ID                  uint64     `json:"id"`
	RefTeamID           uint64     `json:"ref_id,omitempty"`
	Name                string     `json:"name"`
	LogoURL             *string    `json:"logoUrl,omitempty"`
	FoundedYear         int        `json:"foundedYear"`
	HeadquartersAddress string     `json:"headquartersAddress"`
	City                *City      `json:"city"`
	Players             *[]*Player `json:"players,omitempty"`
	CreatedAt           time.Time  `json:"createdAt"`
	UpdatedAt           time.Time  `json:"updatedAt"`
	DeletedAt           *time.Time `json:"deletedAt,omitempty"`
}

type TeamRequest struct {
	Name                string  `json:"name"`
	LogoURL             *string `json:"logoUrl,omitempty"`
	FoundedYear         int     `json:"foundedYear"`
	HeadquartersAddress string  `json:"headquartersAddress"`
	CityID              uint64  `json:"cityId"`
}
