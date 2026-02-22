package service

import (
	"bola-api-xyz/internal/domain"
	"bola-api-xyz/internal/repository"
	"errors"
)

type PlayerService interface {
	Create(player *domain.Player, playerRequest domain.PlayerRequest) error
	GetByID(id uint64) (*domain.Player, error)
	Update(player *domain.Player, playerRequest domain.PlayerRequest) error
	Delete(id uint64) error
	List() ([]*domain.Player, error)
}

type playerService struct{}

func NewPlayerService() PlayerService {
	return &playerService{}
}

func (s *playerService) Create(player *domain.Player, playerRequest domain.PlayerRequest) error {
	if playerRequest.Name == "" {
		return errors.New("player name is required")
	}
	if playerRequest.TeamID == 0 {
		return errors.New("team id is required")
	}
	if playerRequest.HeightCM <= 0 {
		return errors.New("player height is required")
	}
	if playerRequest.WeightKG <= 0 {
		return errors.New("player weight is required")
	}
	if playerRequest.Position == "" {
		return errors.New("player position is required")
	}
	if playerRequest.JerseyNumber <= 0 {
		return errors.New("jersey number is required")
	}
	taken, err := repository.IsJerseyNumberTaken(playerRequest.TeamID, playerRequest.JerseyNumber)
	if err != nil {
		return err
	}
	if taken {
		return errors.New("jersey number should unique in same team")
	}

	_, err = repository.GetTeamByID(playerRequest.TeamID)
	if err != nil {
		return errors.New("team not found")
	}

	return repository.CreatePlayer(player, playerRequest)
}

func (s *playerService) GetByID(id uint64) (*domain.Player, error) {
	player, err := repository.GetPlayerByID(id)
	if err != nil {
		return nil, errors.New("player not found")
	}
	return player, nil
}

func (s *playerService) Update(player *domain.Player, playerRequest domain.PlayerRequest) error {
	player, err := repository.GetPlayerByID(player.ID)
	if err != nil {
		return errors.New("player not found")
	}

	if playerRequest.Name == "" {
		return errors.New("player name is required")
	}
	if playerRequest.TeamID == 0 {
		return errors.New("team id is required")
	}
	if playerRequest.HeightCM <= 0 {
		return errors.New("player height is required")
	}
	if playerRequest.WeightKG <= 0 {
		return errors.New("player weight is required")
	}
	if playerRequest.Position == "" {
		return errors.New("player position is required")
	}
	if playerRequest.JerseyNumber <= 0 {
		return errors.New("jersey number is required")
	}
	if player.JerseyNumber != playerRequest.JerseyNumber {
		taken, err := repository.IsJerseyNumberTaken(playerRequest.TeamID, playerRequest.JerseyNumber)
		if err != nil {
			return err
		}
		if taken {
			return errors.New("jersey number should unique in same team")
		}
	}

	_, err = repository.GetTeamByID(playerRequest.TeamID)
	if err != nil {
		return errors.New("team not found")
	}

	return repository.UpdatePlayer(player, playerRequest)
}

func (s *playerService) Delete(id uint64) error {
	_, err := repository.GetPlayerByID(id)
	if err != nil {
		return errors.New("player not found")
	}
	return repository.DeletePlayer(id)
}

func (s *playerService) List() ([]*domain.Player, error) {
	return repository.ListPlayers()
}
