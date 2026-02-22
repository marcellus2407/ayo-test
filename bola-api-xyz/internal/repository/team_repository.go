package repository

import (
	"bola-api-xyz/internal/config"
	"bola-api-xyz/internal/domain"
	"bola-api-xyz/internal/helper"
	"errors"
)

func CopyTeam(dest, src *domain.Team) {
	dest.ID = src.ID
	dest.Name = src.Name
	dest.LogoURL = src.LogoURL
	dest.FoundedYear = src.FoundedYear
	dest.HeadquartersAddress = src.HeadquartersAddress
	dest.City = src.City
	dest.CreatedAt = src.CreatedAt
	dest.UpdatedAt = src.UpdatedAt
	dest.DeletedAt = src.DeletedAt
}

func CreateTeam(team *domain.Team, teamRequest domain.TeamRequest) error {
	result, err := config.DB.Exec(
		"INSERT INTO teams (name, logo_url, founded_year, headquarters_address, city_id) VALUES (?, ?, ?, ?, ?)",
		teamRequest.Name, teamRequest.LogoURL, teamRequest.FoundedYear, teamRequest.HeadquartersAddress, teamRequest.CityID,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	team.ID = uint64(id)

	fullTeam, err := GetTeamByID(team.ID)
	if err != nil {
		return err
	}
	CopyTeam(team, fullTeam)

	_, err = config.DB.Exec(
		`INSERT INTO teams_history (team_id, name, logo_url, founded_year, headquarters_address, city_id, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		team.ID, team.Name, team.LogoURL, team.FoundedYear, team.HeadquartersAddress, team.City.ID, team.CreatedAt,
	)
	return err
}

func GetTeamByID(id uint64) (*domain.Team, error) {
	row := config.DB.QueryRow(
		`SELECT id, name, logo_url, founded_year, headquarters_address, city_id, created_at, updated_at, deleted_at
         FROM teams WHERE id = ? AND deleted_at IS NULL`,
		id,
	)

	var createdAtStr, updatedAtStr string
	var deletedAtStr *string
	var cityID uint64

	team := &domain.Team{}
	err := row.Scan(
		&team.ID,
		&team.Name,
		&team.LogoURL,
		&team.FoundedYear,
		&team.HeadquartersAddress,
		&cityID,
		&createdAtStr,
		&updatedAtStr,
		&deletedAtStr,
	)
	if err != nil {
		return nil, errors.New("team not found")
	}

	team.CreatedAt, err = helper.ParseDate1(createdAtStr)
	if err != nil {
		return nil, err
	}
	team.UpdatedAt, err = helper.ParseDate1(updatedAtStr)
	if err != nil {
		return nil, err
	}
	if deletedAtStr != nil {
		t, err := helper.ParseDate1(*deletedAtStr)
		if err != nil {
			return nil, err
		}
		team.DeletedAt = &t
	}

	city, err := GetCityByID(cityID)
	if err != nil {
		return nil, err
	}
	team.City = city

	return team, nil
}

func GetTeamByIDWithPlayers(id uint64) (*domain.Team, error) {
	team, err := GetTeamByID(id)
	if err != nil {
		return nil, err
	}

	players, err := GetPlayersByTeamID(id)
	if err != nil {
		return nil, err
	}

	team.Players = &players

	return team, nil
}

func UpdateTeam(team *domain.Team, teamRequest domain.TeamRequest) error {
	_, err := config.DB.Exec(
		`UPDATE teams SET name = ?, logo_url = ?, founded_year = ?, headquarters_address = ?, city_id = ?, updated_at = CURRENT_TIMESTAMP
		 WHERE id = ? AND deleted_at IS NULL`,
		teamRequest.Name, teamRequest.LogoURL, teamRequest.FoundedYear, teamRequest.HeadquartersAddress, teamRequest.CityID, team.ID,
	)
	if err != nil {
		return err
	}

	fullTeam, err := GetTeamByID(team.ID)
	if err != nil {
		return err
	}
	CopyTeam(team, fullTeam)

	_, err = config.DB.Exec(
		`INSERT INTO teams_history (team_id, name, logo_url, founded_year, headquarters_address, city_id, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		team.ID, team.Name, team.LogoURL, team.FoundedYear, team.HeadquartersAddress, team.City.ID,
	)
	return err
}

func DeleteTeam(id uint64) error {
	_, err := config.DB.Exec(
		"UPDATE teams SET deleted_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL",
		id,
	)
	return err
}

func ListTeams() ([]*domain.Team, error) {
	rows, err := config.DB.Query(
		`SELECT id, name, logo_url, founded_year, headquarters_address, city_id, created_at, updated_at, deleted_at
		 FROM teams WHERE deleted_at IS NULL`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	teams := []*domain.Team{}
	for rows.Next() {
		team := &domain.Team{}
		var createdAtStr, updatedAtStr string
		var deletedAtStr *string
		var cityID uint64

		if err := rows.Scan(
			&team.ID,
			&team.Name,
			&team.LogoURL,
			&team.FoundedYear,
			&team.HeadquartersAddress,
			&cityID,
			&createdAtStr,
			&updatedAtStr,
			&deletedAtStr,
		); err != nil {
			return nil, err
		}

		team.CreatedAt, err = helper.ParseDate1(createdAtStr)
		if err != nil {
			return nil, err
		}
		team.UpdatedAt, err = helper.ParseDate1(updatedAtStr)
		if err != nil {
			return nil, err
		}
		if deletedAtStr != nil {
			t, err := helper.ParseDate1(*deletedAtStr)
			if err != nil {
				return nil, err
			}
			team.DeletedAt = &t
		}

		city, err := GetCityByID(cityID)
		if err != nil {
			continue
		}
		team.City = city

		teams = append(teams, team)
	}

	return teams, nil
}

func GetTeamFromHistory(teamID uint64) (*domain.Team, error) {
	row := config.DB.QueryRow(
		`SELECT id, team_id, name, logo_url, founded_year, headquarters_address, city_id, created_at
		 FROM teams_history
		 WHERE team_id = ?
		 ORDER BY created_at DESC
		 LIMIT 1`,
		teamID,
	)

	var createdAtStr string
	var cityID uint64
	team := &domain.Team{}

	err := row.Scan(
		&team.ID,
		&team.RefTeamID,
		&team.Name,
		&team.LogoURL,
		&team.FoundedYear,
		&team.HeadquartersAddress,
		&cityID,
		&createdAtStr,
	)
	if err != nil {
		return nil, errors.New("team not found")
	}

	city, err := GetCityByID(cityID)
	if err != nil {
		return nil, err
	}
	team.City = city

	team.CreatedAt, err = helper.ParseDate1(createdAtStr)
	if err != nil {
		return nil, err
	}

	return team, nil
}

func GetTeamHistoryByID(historyID uint64) (*domain.Team, error) {
	row := config.DB.QueryRow(
		`SELECT id, team_id, name, logo_url, founded_year, headquarters_address, city_id, created_at
		 FROM teams_history
		 WHERE id = ?`,
		historyID,
	)

	var createdAtStr string
	var cityID uint64

	team := &domain.Team{}

	err := row.Scan(
		&team.ID,
		&team.RefTeamID,
		&team.Name,
		&team.LogoURL,
		&team.FoundedYear,
		&team.HeadquartersAddress,
		&cityID,
		&createdAtStr,
	)
	if err != nil {
		return nil, errors.New("team history not found")
	}

	city, err := GetCityByID(cityID)
	if err != nil {
		return nil, err
	}
	team.City = city

	team.CreatedAt, err = helper.ParseDate1(createdAtStr)
	if err != nil {
		return nil, err
	}

	return team, nil
}
