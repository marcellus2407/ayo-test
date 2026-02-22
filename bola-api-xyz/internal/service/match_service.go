package service

import (
	"bola-api-xyz/internal/domain"
	"bola-api-xyz/internal/repository"
	"errors"
)

type MatchService interface {
	Create(match *domain.Match, req domain.MatchRequest) error
	Update(match *domain.Match, req domain.MatchRequest) error
	GetByID(id uint64) (*domain.Match, error)
	Delete(id uint64) error
	List() ([]*domain.Match, error)
	ListInTeam(id uint64) ([]*domain.Match, error)

	AddGoal(goal *domain.MatchGoal, req domain.MatchGoalRequest) error
	UpdateGoal(goal *domain.MatchGoal, req domain.MatchGoalRequest) error
	DeleteGoal(id uint64) error
}

type matchService struct{}

func NewMatchService() MatchService {
	return &matchService{}
}

func (s *matchService) Create(match *domain.Match, req domain.MatchRequest) error {
	if req.KickoffAt.IsZero() {
		return errors.New("kickoff date is required")
	}

	if len(req.Participants) != 2 {
		return errors.New("match must have exactly 2 participants")
	}

	hasHome := false
	hasAway := false

	for _, p := range req.Participants {
		if p.TeamID == nil && p.ExternalTeamName == nil {
			return errors.New("participant must have teamId or externalTeamName")
		}

		if p.TeamID != nil {
			_, err := repository.GetTeamFromHistory(*p.TeamID)
			if err != nil {
				return errors.New("team id is invalid")
			}
		}

		if p.IsHome {
			hasHome = true
		} else {
			hasAway = true
		}
	}

	if !hasHome || !hasAway {
		return errors.New("must have 1 home and 1 away participant")
	}

	return repository.CreateMatch(match, req)
}

func (s *matchService) Update(match *domain.Match, req domain.MatchRequest) error {
	_, err := repository.GetMatchByID(match.ID)
	if err != nil {
		return errors.New("match not found")
	}

	if req.KickoffAt.IsZero() {
		return errors.New("kickoff date is required")
	}

	if len(req.Participants) != 2 {
		return errors.New("match must have exactly 2 participants")
	}

	hasHome := false
	hasAway := false

	for _, p := range req.Participants {
		if p.TeamID == nil && p.ExternalTeamName == nil {
			return errors.New("participant must have teamId or externalTeamName")
		}

		if p.TeamID != nil {
			_, err := repository.GetTeamFromHistory(*p.TeamID)
			if err != nil {
				return errors.New("team id is invalid")
			}
		}

		if p.IsHome {
			hasHome = true
		} else {
			hasAway = true
		}
	}

	if !hasHome || !hasAway {
		return errors.New("must have 1 home and 1 away participant")
	}

	return repository.UpdateMatch(match, req)
}

func (s *matchService) GetByID(id uint64) (*domain.Match, error) {
	match, err := repository.GetMatchByIDWithParticipantsAndGoalsAndTotalWin(id)
	if err != nil {
		return nil, errors.New(err.Error())
	}
	return match, nil
}

func (s *matchService) Delete(id uint64) error {
	_, err := repository.GetMatchByID(id)
	if err != nil {
		return errors.New("match not found")
	}
	return repository.DeleteMatch(id)
}

func (s *matchService) List() ([]*domain.Match, error) {
	return repository.ListMatches()
}

func (s *matchService) ListInTeam(teamID uint64) ([]*domain.Match, error) {
	_, err := repository.GetTeamByID(teamID)
	if err != nil {
		return make([]*domain.Match, 0), errors.New("team not found")
	}
	match, err := repository.ListMatchesInTeamWithID(teamID)
	if err != nil {
		return nil, errors.New("match not found")
	}
	return match, nil
}

func (s *matchService) AddGoal(goal *domain.MatchGoal, req domain.MatchGoalRequest) error {
	if req.ParticipantID == 0 {
		return errors.New("participant id is required")
	}

	if req.Minute == 0 {
		return errors.New("minute is required")
	}

	if req.PlayerID == nil && req.ExternalPlayerName == nil {
		return errors.New("playerId or externalPlayerName is required")
	}

	return repository.AddMatchGoal(goal, req)
}

func (s *matchService) UpdateGoal(goal *domain.MatchGoal, req domain.MatchGoalRequest) error {
	if goal.ID == 0 {
		return errors.New("goal id is required")
	}

	if req.PlayerID == nil && req.ExternalPlayerName == nil {
		return errors.New("playerId or externalPlayerName is required")
	}

	return repository.UpdateMatchGoal(goal, req)
}

func (s *matchService) DeleteGoal(id uint64) error {
	if id == 0 {
		return errors.New("goal id is required")
	}
	return repository.DeleteMatchGoal(id)
}
