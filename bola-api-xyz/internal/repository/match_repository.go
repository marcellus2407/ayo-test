package repository

import (
	"bola-api-xyz/internal/config"
	"bola-api-xyz/internal/domain"
	"bola-api-xyz/internal/helper"
	"errors"
	"strconv"
)

func CopyMatch(dest, src *domain.Match) {
	dest.ID = src.ID
	dest.KickoffAt = src.KickoffAt
	dest.Participants = src.Participants
	dest.CreatedAt = src.CreatedAt
	dest.UpdatedAt = src.UpdatedAt
	dest.DeletedAt = src.DeletedAt
}

func CreateMatch(match *domain.Match, req domain.MatchRequest) error {
	tx, err := config.DB.Begin()
	if err != nil {
		return err
	}

	result, err := tx.Exec(
		"INSERT INTO matches (kickoff_at) VALUES (?)",
		req.KickoffAt,
	)
	if err != nil {
		tx.Rollback()
		return err
	}

	matchID, err := result.LastInsertId()
	if err != nil {
		tx.Rollback()
		return err
	}

	for _, p := range req.Participants {
		var historyID *uint64

		if p.TeamID != nil {
			teamHistory, err := GetTeamFromHistory(*p.TeamID)
			if err != nil {
				tx.Rollback()
				return err
			}
			historyID = &teamHistory.ID
		}

		_, err := tx.Exec(
			`INSERT INTO match_participants 
		(match_id, team_id, external_team_name, is_home)
		 VALUES (?, ?, ?, ?)`,
			matchID,
			historyID,
			p.ExternalTeamName,
			p.IsHome,
		)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	full, err := GetMatchByIDWithParticipants(uint64(matchID))
	if err != nil {
		return err
	}

	CopyMatch(match, full)
	return nil
}

func UpdateMatch(match *domain.Match, req domain.MatchRequest) error {
	if len(req.Participants) != 2 {
		return errors.New("match must have exactly 2 participants")
	}

	tx, err := config.DB.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		"UPDATE matches SET kickoff_at = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL",
		req.KickoffAt,
		match.ID,
	)
	if err != nil {
		tx.Rollback()
		return err
	}

	rows, err := tx.Query(
		"SELECT id FROM match_participants WHERE match_id = ? AND deleted_at IS NULL ORDER BY id ASC",
		match.ID,
	)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer rows.Close()

	existingParticipantIDs := make([]uint64, 0)
	for rows.Next() {
		var pid uint64
		if err := rows.Scan(&pid); err != nil {
			tx.Rollback()
			return err
		}
		existingParticipantIDs = append(existingParticipantIDs, pid)
	}

	if len(existingParticipantIDs) != 2 {
		tx.Rollback()
		return errors.New("existing match participants data inconsistent")
	}

	for i, p := range req.Participants {
		var historyID *uint64

		if p.TeamID != nil {
			teamHistory, err := GetTeamFromHistory(*p.TeamID)
			if err != nil {
				tx.Rollback()
				return err
			}
			historyID = &teamHistory.ID
		}

		_, err := tx.Exec(
			`UPDATE match_participants 
			 SET team_id = ?, external_team_name = ?, is_home = ?
			 WHERE id = ? AND deleted_at IS NULL`,
			historyID,
			p.ExternalTeamName,
			p.IsHome,
			existingParticipantIDs[i],
		)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	full, err := GetMatchByIDWithParticipants(match.ID)
	if err != nil {
		return err
	}

	CopyMatch(match, full)
	return nil
}

func GetMatchByID(id uint64) (*domain.Match, error) {
	row := config.DB.QueryRow(
		`SELECT id, kickoff_at, created_at, updated_at, deleted_at
		 FROM matches
		 WHERE id = ? AND deleted_at IS NULL`,
		id,
	)

	var kickoffStr, createdAtStr, updatedAtStr string
	var deletedAtStr *string

	match := &domain.Match{}

	err := row.Scan(
		&match.ID,
		&kickoffStr,
		&createdAtStr,
		&updatedAtStr,
		&deletedAtStr,
	)
	if err != nil {
		return nil, errors.New("match not found")
	}

	match.KickoffAt, err = helper.ParseDateTime1(kickoffStr)
	if err != nil {
		return nil, err
	}

	match.CreatedAt, err = helper.ParseDate1(createdAtStr)
	if err != nil {
		return nil, err
	}

	match.UpdatedAt, err = helper.ParseDate1(updatedAtStr)
	if err != nil {
		return nil, err
	}

	if deletedAtStr != nil {
		t, err := helper.ParseDate1(*deletedAtStr)
		if err != nil {
			return nil, err
		}
		match.DeletedAt = &t
	}

	return match, nil
}

func GetParticipantByID(id uint64) (*domain.MatchParticipant, error) {
	row := config.DB.QueryRow(
		`SELECT id, match_id, team_id, external_team_name, is_home, created_at, deleted_at
		 FROM match_participants
		 WHERE id = ? AND deleted_at IS NULL`,
		id,
	)

	var matchID uint64
	var teamID *uint64
	var externalTeamName *string
	var createdAtStr string
	var deletedAtStr *string
	var isHome bool

	mp := &domain.MatchParticipant{}

	err := row.Scan(
		&mp.ID,
		&matchID,
		&teamID,
		&externalTeamName,
		&isHome,
		&createdAtStr,
		&deletedAtStr,
	)
	if err != nil {
		return nil, errors.New("participant not found")
	}

	mp.IsHome = isHome

	createdAt, err := helper.ParseDate1(createdAtStr)
	if err != nil {
		return nil, err
	}
	mp.CreatedAt = createdAt

	if deletedAtStr != nil {
		deletedAt, err := helper.ParseDate1(*deletedAtStr)
		if err != nil {
			return nil, err
		}
		mp.DeletedAt = &deletedAt
	}

	if teamID != nil {
		if team, teamErr := GetTeamHistoryByID(*teamID); teamErr == nil {
			mp.Team = team
		}
	}

	mp.ExternalTeamName = externalTeamName

	return mp, nil
}

func GetMatchByIDWithParticipants(id uint64) (*domain.Match, error) {
	match, err := GetMatchByID(id)
	if err != nil {
		return nil, err
	}

	rows, err := config.DB.Query(
		`SELECT id, team_id, external_team_name, is_home, created_at, deleted_at
		 FROM match_participants
		 WHERE match_id = ? AND deleted_at IS NULL`,
		id,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	participants := make([]*domain.MatchParticipant, 0)

	for rows.Next() {
		mp := &domain.MatchParticipant{}

		var participantID uint64
		var teamID *uint64
		var externalTeamName *string
		var createdAtStr string
		var deletedAtStr *string

		if scanErr := rows.Scan(
			&participantID,
			&teamID,
			&externalTeamName,
			&mp.IsHome,
			&createdAtStr,
			&deletedAtStr,
		); scanErr != nil {
			return nil, scanErr
		}

		createdAt, parseErr := helper.ParseDate1(createdAtStr)
		if parseErr != nil {
			return nil, parseErr
		}
		mp.ID = participantID
		mp.CreatedAt = createdAt

		if deletedAtStr != nil {
			deletedAt, parseErr := helper.ParseDate1(*deletedAtStr)
			if parseErr != nil {
				return nil, parseErr
			}
			mp.DeletedAt = &deletedAt
		}

		if teamID != nil {
			team, err := GetTeamHistoryByID(*teamID)
			if err != nil {
				return nil, err
			}
			mp.Team = team
		}

		mp.ExternalTeamName = externalTeamName

		participants = append(participants, mp)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	match.Participants = participants
	return match, nil
}

func getGoalsByParticipantID(participantID uint64) ([]*domain.MatchGoal, error) {
	rows, err := config.DB.Query(
		`SELECT id
		 FROM match_goals
		 WHERE participant_id = ? AND deleted_at IS NULL`,
		participantID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*domain.MatchGoal, 0)

	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		goal := &domain.MatchGoal{}
		if err := GetMatchGoalByID(id, goal); err == nil {
			list = append(list, goal)
		}
	}

	return list, nil
}

func GetMatchByIDWithParticipantsAndGoals(id uint64) (*domain.Match, error) {
	match, err := GetMatchByIDWithParticipants(id)
	if err != nil {
		return nil, err
	}

	homeGoals := 0
	awayGoals := 0

	for _, participant := range match.Participants {
		goals, goalsErr := getGoalsByParticipantID(participant.ID)
		if goalsErr != nil {
			return nil, goalsErr
		}

		if goals == nil {
			goals = []*domain.MatchGoal{}
		}
		participant.Goals = &goals

		participant.TotalGoals = len(goals)

		if participant.IsHome {
			homeGoals += participant.TotalGoals
		} else {
			awayGoals += participant.TotalGoals
		}
	}

	switch {
	case homeGoals > awayGoals:
		match.Winner = domain.Home
	case homeGoals < awayGoals:
		match.Winner = domain.Away
	default:
		match.Winner = domain.Draw
	}

	return match, nil
}

func GetMatchByIDWithParticipantsAndGoalsAndTotalWin(id uint64) (*domain.Match, error) {
	match, err := GetMatchByIDWithParticipantsAndGoals(id)
	if err != nil {
		return nil, err
	}
	for _, p := range match.Participants {
		if p.TotalWin == nil {
			zero := 0
			p.TotalWin = &zero
		}
		if p.Team != nil {
			matches, err := ListMatchesInTeamWithID(p.Team.RefTeamID)
			if err != nil {
				return nil, err
			}
			for _, m := range matches {
				for _, pm := range m.Participants {
					if pm.Team == nil {
						continue
					}
					if pm.Team.RefTeamID == p.Team.RefTeamID && ((p.IsHome && m.Winner == domain.Home) || ((!p.IsHome) && m.Winner == domain.Away)) {
						*p.TotalWin++
					}
				}
			}
		} else if p.ExternalTeamName != nil {
			matches, err := ListMatchesInTeamWithName(*p.ExternalTeamName)

			if err != nil {
				return nil, err
			}

			for _, m := range matches {
				for _, pm := range m.Participants {
					if pm.ExternalTeamName == nil {
						continue
					}
					if *pm.ExternalTeamName == *p.ExternalTeamName && ((p.IsHome && m.Winner == domain.Home) || ((!p.IsHome) && m.Winner == domain.Away)) {
						*p.TotalWin++
					}
				}
			}
		}

	}

	playerCount := make(map[string]int)

	var topPlayer *domain.Player
	var topExternal *string
	maxGoals := 0

	for _, p := range match.Participants {

		if p.Goals == nil {
			continue
		}

		for _, g := range *p.Goals {

			var key string

			if g.Player != nil {
				key = "player_" + strconv.FormatUint(g.Player.ID, 10)
			}

			if g.ExternalPlayerName != nil {
				key = "external_" + *g.ExternalPlayerName
			}

			if key == "" {
				continue
			}

			playerCount[key]++

			if playerCount[key] > maxGoals {
				maxGoals = playerCount[key]

				topPlayer = nil
				topExternal = nil

				if g.Player != nil {
					topPlayer = g.Player
				} else {
					topExternal = g.ExternalPlayerName
				}
			}
		}
	}

	if maxGoals > 0 {
		match.TopScorer = &domain.TopScorer{
			Player:             topPlayer,
			ExternalPlayerName: topExternal,
			TotalGoals:         maxGoals,
		}
	} else {
		match.TopScorer = nil
	}

	return match, nil
}

func AddMatchGoal(dest *domain.MatchGoal, req domain.MatchGoalRequest) error {
	var playerID *uint64

	participant, err := GetParticipantByID(req.ParticipantID)
	if err != nil {
		return errors.New("participant id is invalid")
	}

	if participant.Team != nil && req.PlayerID == nil {
		return errors.New("non external team need playerId")
	}

	if participant.Team == nil && req.ExternalPlayerName == nil {
		return errors.New("external team need externalPlayerName")
	}

	if req.PlayerID != nil {
		player, err := GetPlayerFromHistory(*req.PlayerID)

		if err != nil {
			return err
		}

		if player != nil {
			playerID = &player.ID

			if participant.Team.RefTeamID != player.Team.ID {
				return errors.New("Player not in team")
			}
		}
	}

	result, err := config.DB.Exec(
		`INSERT INTO match_goals 
		(participant_id, player_id, external_player_name, minute, extra_minute)
		 VALUES (?, ?, ?, ?, ?)`,
		req.ParticipantID,
		playerID,
		req.ExternalPlayerName,
		req.Minute,
		req.ExtraMinute,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	return GetMatchGoalByID(uint64(id), dest)
}

func UpdateMatchGoal(dest *domain.MatchGoal, req domain.MatchGoalRequest) error {
	var playerID *uint64

	participant, err := GetParticipantByID(req.ParticipantID)
	if err != nil {
		return errors.New("participant id is invalid")
	}

	if participant.Team != nil && req.PlayerID == nil {
		return errors.New("non external team need playerId")
	}

	if participant.Team == nil && req.ExternalPlayerName == nil {
		return errors.New("external team need externalPlayerName")
	}

	if req.PlayerID != nil {
		player, err := GetPlayerFromHistory(*req.PlayerID)

		if err != nil {
			return err
		}

		if player != nil {
			playerID = &player.ID

			if participant.Team.RefTeamID != player.Team.ID {
				return errors.New("Player not in team ")
			}
		}
	}

	_, err = config.DB.Exec(
		`UPDATE match_goals
		 SET participant_id = ?,
		     player_id = ?, 
		     external_player_name = ?, 
		     minute = ?, 
		     extra_minute = ?
		 WHERE id = ? AND deleted_at IS NULL`,
		req.ParticipantID,
		playerID,
		req.ExternalPlayerName,
		req.Minute,
		req.ExtraMinute,
		dest.ID,
	)
	if err != nil {
		return err
	}

	return GetMatchGoalByID(dest.ID, dest)
}

func DeleteMatchGoal(id uint64) error {
	_, err := config.DB.Exec(
		`UPDATE match_goals
		 SET deleted_at = CURRENT_TIMESTAMP
		 WHERE id = ? AND deleted_at IS NULL`,
		id,
	)
	return err
}

func GetMatchGoalByID(id uint64, dest *domain.MatchGoal) error {
	row := config.DB.QueryRow(
		`SELECT id, player_id, external_player_name,
		        minute, extra_minute, created_at, deleted_at
		 FROM match_goals
		 WHERE id = ?`,
		id,
	)

	var playerID *uint64
	var createdAtStr string
	var deletedAtStr *string

	err := row.Scan(
		&dest.ID,
		&playerID,
		&dest.ExternalPlayerName,
		&dest.Minute,
		&dest.ExtraMinute,
		&createdAtStr,
		&deletedAtStr,
	)
	if err != nil {
		return err
	}

	dest.CreatedAt, err = helper.ParseDate1(createdAtStr)
	if err != nil {
		return err
	}

	if deletedAtStr != nil {
		t, err := helper.ParseDate1(*deletedAtStr)
		if err != nil {
			return err
		}
		dest.DeletedAt = &t
	}

	if playerID != nil {
		player, err := GetPlayerHistoryByID(*playerID)
		if err == nil {
			dest.Player = player
		}
	}

	return nil
}

func DeleteMatch(id uint64) error {
	_, err := config.DB.Exec(
		"UPDATE matches SET deleted_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL",
		id,
	)
	return err
}

func ListMatches() ([]*domain.Match, error) {
	rows, err := config.DB.Query(
		`SELECT id 
		 FROM matches 
		 WHERE deleted_at IS NULL
		 ORDER BY kickoff_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*domain.Match, 0)

	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		match, err := GetMatchByIDWithParticipantsAndGoals(id)
		if err != nil {
			continue
		}
		for _, p := range match.Participants {
			p.Goals = nil
		}

		list = append(list, match)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

func ListMatchesInTeamWithID(teamID uint64) ([]*domain.Match, error) {
	rows, err := config.DB.Query(
		`SELECT
			m.id
		FROM matches m
		JOIN match_participants mp ON mp.match_id = m.id
		JOIN teams_history th ON th.id = mp.team_id
		JOIN teams t ON t.id = th.team_id
		WHERE t.id = ?
		AND m.deleted_at IS NULL
		AND mp.deleted_at IS NULL
		ORDER BY kickoff_at DESC`,
		teamID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*domain.Match, 0)

	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		match, err := GetMatchByIDWithParticipantsAndGoals(id)
		if err != nil {
			continue
		}

		for _, p := range match.Participants {
			p.Goals = nil
		}

		list = append(list, match)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

func ListMatchesInTeamWithName(teamName string) ([]*domain.Match, error) {
	rows, err := config.DB.Query(
		`SELECT
			m.id
		FROM matches m
		JOIN match_participants mp ON mp.match_id = m.id
		WHERE mp.external_team_name = ?
		AND m.deleted_at IS NULL
		AND mp.deleted_at IS NULL
		ORDER BY kickoff_at DESC`,
		teamName,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*domain.Match, 0)

	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		match, err := GetMatchByIDWithParticipantsAndGoals(id)
		if err != nil {
			continue
		}
		for _, p := range match.Participants {
			p.Goals = nil
		}

		list = append(list, match)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}
