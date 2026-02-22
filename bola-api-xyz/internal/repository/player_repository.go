package repository

import (
	"bola-api-xyz/internal/config"
	"bola-api-xyz/internal/domain"
	"bola-api-xyz/internal/helper"
	"errors"
)

func CopyPlayer(dest, src *domain.Player) {
	dest.ID = src.ID
	dest.Team = src.Team
	dest.Name = src.Name
	dest.HeightCM = src.HeightCM
	dest.WeightKG = src.WeightKG
	dest.Position = src.Position
	dest.JerseyNumber = src.JerseyNumber
	dest.CreatedAt = src.CreatedAt
	dest.UpdatedAt = src.UpdatedAt
	dest.DeletedAt = src.DeletedAt
}

func IsJerseyNumberTaken(teamID uint64, jerseyNumber uint8) (bool, error) {
	var exists bool

	row := config.DB.QueryRow(
		`SELECT EXISTS(
			SELECT 1 FROM players 
			WHERE team_id = ? AND jersey_number = ? AND deleted_at IS NULL
		)`,
		teamID,
		jerseyNumber,
	)

	err := row.Scan(&exists)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func CreatePlayer(player *domain.Player, playerRequest domain.PlayerRequest) error {
	result, err := config.DB.Exec(
		"INSERT INTO players (team_id, name, height_cm, weight_kg, position, jersey_number) VALUES (?, ?, ?, ?, ?, ?)",
		playerRequest.TeamID, playerRequest.Name, playerRequest.HeightCM, playerRequest.WeightKG, playerRequest.Position, playerRequest.JerseyNumber,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	player.ID = uint64(id)

	fullPlayer, err := GetPlayerByID(player.ID)
	if err != nil {
		return err
	}
	CopyPlayer(player, fullPlayer)

	_, err = config.DB.Exec(
		`INSERT INTO players_history (player_id, team_id, name, height_cm, weight_kg, position, jersey_number, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		player.ID, player.Team.ID, player.Name, player.HeightCM, player.WeightKG, player.Position, player.JerseyNumber, player.CreatedAt,
	)
	return err
}

func GetPlayerByID(id uint64) (*domain.Player, error) {
	row := config.DB.QueryRow(
		`SELECT id, team_id, name, height_cm, weight_kg, position, jersey_number, created_at, updated_at, deleted_at
		 FROM players WHERE id = ? AND deleted_at IS NULL`,
		id,
	)

	var createdAtStr, updatedAtStr string
	var deletedAtStr *string
	var teamID uint64

	player := &domain.Player{}
	err := row.Scan(
		&player.ID,
		&teamID,
		&player.Name,
		&player.HeightCM,
		&player.WeightKG,
		&player.Position,
		&player.JerseyNumber,
		&createdAtStr,
		&updatedAtStr,
		&deletedAtStr,
	)
	if err != nil {
		return nil, errors.New("player not found")
	}

	player.CreatedAt, err = helper.ParseDate1(createdAtStr)
	if err != nil {
		return nil, err
	}
	player.UpdatedAt, err = helper.ParseDate1(updatedAtStr)
	if err != nil {
		return nil, err
	}
	if deletedAtStr != nil {
		t, err := helper.ParseDate1(*deletedAtStr)
		if err != nil {
			return nil, err
		}
		player.DeletedAt = &t
	}

	team, err := GetTeamByID(teamID)
	if err != nil {
		return nil, err
	}
	player.Team = team

	return player, nil
}

func GetPlayersByTeamID(teamID uint64) ([]*domain.Player, error) {
	rows, err := config.DB.Query(`
		SELECT id, team_id, name, height_cm, weight_kg, position, jersey_number, created_at, updated_at, deleted_at
		FROM players
		WHERE team_id = ? AND deleted_at IS NULL
	`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	players := []*domain.Player{}

	for rows.Next() {
		player := &domain.Player{}
		var createdAtStr, updatedAtStr string
		var deletedAtStr *string
		var teamIDFromDB uint64

		err := rows.Scan(
			&player.ID,
			&teamIDFromDB,
			&player.Name,
			&player.HeightCM,
			&player.WeightKG,
			&player.Position,
			&player.JerseyNumber,
			&createdAtStr,
			&updatedAtStr,
			&deletedAtStr,
		)
		if err != nil {
			return nil, err
		}

		player.CreatedAt, err = helper.ParseDate1(createdAtStr)
		if err != nil {
			return nil, err
		}
		player.UpdatedAt, err = helper.ParseDate1(updatedAtStr)
		if err != nil {
			return nil, err
		}

		if deletedAtStr != nil {
			t, err := helper.ParseDate1(*deletedAtStr)
			if err != nil {
				return nil, err
			}
			player.DeletedAt = &t
		}

		players = append(players, player)
	}

	return players, nil
}

func UpdatePlayer(player *domain.Player, playerRequest domain.PlayerRequest) error {
	_, err := config.DB.Exec(
		`UPDATE players SET team_id = ?, name = ?, height_cm = ?, weight_kg = ?, position = ?, jersey_number = ?, updated_at = CURRENT_TIMESTAMP
		 WHERE id = ? AND deleted_at IS NULL`,
		playerRequest.TeamID, playerRequest.Name, playerRequest.HeightCM, playerRequest.WeightKG, playerRequest.Position, playerRequest.JerseyNumber, player.ID,
	)
	if err != nil {
		return err
	}

	fullPlayer, err := GetPlayerByID(player.ID)
	if err != nil {
		return err
	}
	CopyPlayer(player, fullPlayer)

	_, err = config.DB.Exec(
		`INSERT INTO players_history (player_id, team_id, name, height_cm, weight_kg, position, jersey_number, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		player.ID, player.Team.ID, player.Name, player.HeightCM, player.WeightKG, player.Position, player.JerseyNumber,
	)
	return err
}

func DeletePlayer(id uint64) error {
	_, err := config.DB.Exec(
		"UPDATE players SET deleted_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL",
		id,
	)
	return err
}

func ListPlayers() ([]*domain.Player, error) {
	rows, err := config.DB.Query(
		`SELECT id, team_id, name, height_cm, weight_kg, position, jersey_number, created_at, updated_at, deleted_at
		 FROM players WHERE deleted_at IS NULL`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	players := []*domain.Player{}
	for rows.Next() {
		player := &domain.Player{}
		var createdAtStr, updatedAtStr string
		var deletedAtStr *string
		var teamID uint64

		if err := rows.Scan(
			&player.ID,
			&teamID,
			&player.Name,
			&player.HeightCM,
			&player.WeightKG,
			&player.Position,
			&player.JerseyNumber,
			&createdAtStr,
			&updatedAtStr,
			&deletedAtStr,
		); err != nil {
			return nil, err
		}

		player.CreatedAt, err = helper.ParseDate1(createdAtStr)
		if err != nil {
			return nil, err
		}
		player.UpdatedAt, err = helper.ParseDate1(updatedAtStr)
		if err != nil {
			return nil, err
		}
		if deletedAtStr != nil {
			t, err := helper.ParseDate1(*deletedAtStr)
			if err != nil {
				return nil, err
			}
			player.DeletedAt = &t
		}

		team, err := GetTeamByID(teamID)
		if err != nil {
			continue
		}
		player.Team = team

		players = append(players, player)
	}

	return players, nil
}

func GetPlayerFromHistory(playerID uint64) (*domain.Player, error) {
	row := config.DB.QueryRow(
		`SELECT id, team_id, player_id, name, height_cm, weight_kg, position, jersey_number, created_at
		 FROM players_history
		 WHERE player_id = ?
		 ORDER BY created_at DESC
		 LIMIT 1`,
		playerID,
	)

	var createdAtStr string
	var teamID uint64

	player := &domain.Player{}

	err := row.Scan(
		&player.ID,
		&teamID,
		&player.RefPlayerID,
		&player.Name,
		&player.HeightCM,
		&player.WeightKG,
		&player.Position,
		&player.JerseyNumber,
		&createdAtStr,
	)
	if err != nil {
		return nil, errors.New("player not found")
	}

	player.CreatedAt, err = helper.ParseDate1(createdAtStr)
	if err != nil {
		return nil, err
	}

	team, err := GetTeamByID(teamID)
	if err != nil {
		return nil, err
	}
	player.Team = team

	return player, nil
}

func GetPlayerHistoryByID(historyID uint64) (*domain.Player, error) {
	row := config.DB.QueryRow(
		`SELECT id, player_id, team_id, name, height_cm, weight_kg, position, jersey_number, created_at
		 FROM players_history
		 WHERE id = ?`,
		historyID,
	)

	var createdAtStr string
	var teamID uint64

	player := &domain.Player{}

	err := row.Scan(
		&player.ID,
		&player.RefPlayerID,
		&teamID,
		&player.Name,
		&player.HeightCM,
		&player.WeightKG,
		&player.Position,
		&player.JerseyNumber,
		&createdAtStr,
	)
	if err != nil {
		return nil, errors.New("player history not found")
	}

	player.CreatedAt, err = helper.ParseDate1(createdAtStr)
	if err != nil {
		return nil, err
	}

	return player, nil
}
