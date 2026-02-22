package service

import (
	"bola-api-xyz/internal/domain"
	"bola-api-xyz/internal/repository"
	"errors"
)

type TeamService interface {
	Create(team *domain.Team, teamRequest domain.TeamRequest) error
	GetByID(id uint64) (*domain.Team, error)
	Update(team *domain.Team, teamRequest domain.TeamRequest) error
	Delete(id uint64) error
	List() ([]*domain.Team, error)
}

type teamService struct{}

func NewTeamService() TeamService {
	return &teamService{}
}

func (s *teamService) Create(team *domain.Team, teamRequest domain.TeamRequest) error {
	if teamRequest.Name == "" {
		return errors.New("team name is required")
	}
	if teamRequest.FoundedYear <= 0 {
		return errors.New("founded year is required")
	}
	if teamRequest.HeadquartersAddress == "" {
		return errors.New("headquarters address is required")
	}
	_, err := repository.GetCityByID(teamRequest.CityID)
	if err != nil {
		return errors.New("city id is invalid")
	}
	return repository.CreateTeam(team, teamRequest)
}

func (s *teamService) GetByID(id uint64) (*domain.Team, error) {
	team, err := repository.GetTeamByIDWithPlayers(id)
	if err != nil {
		return nil, errors.New("team not found")
	}
	return team, nil
}

func (s *teamService) Update(team *domain.Team, teamRequest domain.TeamRequest) error {
	_, err := repository.GetTeamByID(team.ID)
	if err != nil {
		return errors.New("team not found")
	}
	if teamRequest.Name == "" {
		return errors.New("team name is required")
	}
	if teamRequest.FoundedYear <= 0 {
		return errors.New("founded year is required")
	}
	if teamRequest.HeadquartersAddress == "" {
		return errors.New("headquarters address is required")
	}
	_, err = repository.GetCityByID(teamRequest.CityID)
	if err != nil {
		return errors.New("city id is invalid")
	}
	return repository.UpdateTeam(team, teamRequest)
}

func (s *teamService) Delete(id uint64) error {
	_, err := repository.GetTeamByID(id)
	if err != nil {
		return errors.New("team not found")
	}
	return repository.DeleteTeam(id)
}

func (s *teamService) List() ([]*domain.Team, error) {
	return repository.ListTeams()
}
