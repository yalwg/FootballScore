package store

import (
	"fmt"
	"strings"

	"footballscore/internal/models"
	"gorm.io/gorm"
)

func (s *PostgresStore) ListZoneRules(championshipID int, season string) ([]models.ZoneRule, error) {
	var items []models.ZoneRule
	err := s.db.Raw(`
		SELECT id, name, color, start_pos, end_pos, COALESCE(positions, '') AS positions, 'custom-' || id::text AS zone_key
		FROM championship_zone_rules
		WHERE championship_id = ? AND season = ?
		ORDER BY start_pos, end_pos, id
	`, championshipID, season).Scan(&items).Error
	if items == nil {
		items = []models.ZoneRule{}
	}
	return items, err
}

func (s *PostgresStore) CreateChampionshipSeason(championshipID int, season string) error {
	return s.db.Exec(`
		INSERT INTO championship_seasons (championship_id, season)
		VALUES (?, ?)
		ON CONFLICT DO NOTHING
	`, championshipID, season).Error
}

func (s *PostgresStore) CreateChampionshipGroup(championshipID int, season, groupName string) error {
	return s.db.Exec(`
		INSERT INTO championship_groups (championship_id, season, group_name)
		VALUES (?, ?, ?)
		ON CONFLICT DO NOTHING
	`, championshipID, season, groupName).Error
}

func (s *PostgresStore) DeleteChampionshipGroup(championshipID int, season, groupName string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
			DELETE FROM championship_results
			WHERE championship_id = ? AND season = ? AND group_name = ?
		`, championshipID, season, groupName).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			DELETE FROM matches
			WHERE championship_id = ? AND season = ? AND stage = 'group' AND group_name = ?
		`, championshipID, season, groupName).Error; err != nil {
			return err
		}
		return tx.Exec(`
			DELETE FROM championship_groups
			WHERE championship_id = ? AND season = ? AND group_name = ?
		`, championshipID, season, groupName).Error
	})
}

func (s *PostgresStore) AddTeamToGroup(championshipID int, season, groupName string, teamID int) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
			INSERT INTO championship_groups (championship_id, season, group_name)
			VALUES (?, ?, ?)
			ON CONFLICT DO NOTHING
		`, championshipID, season, groupName).Error; err != nil {
			return err
		}
		return tx.Exec(`
			INSERT INTO championship_results (championship_id, season, team_id, position, points, group_name)
			VALUES (?, ?, ?, 0, 0, ?)
			ON CONFLICT (championship_id, season, team_id)
			DO UPDATE SET group_name = EXCLUDED.group_name
		`, championshipID, season, teamID, groupName).Error
	})
}

func (s *PostgresStore) RemoveTeamFromGroup(championshipID int, season, groupName string, teamID int) error {
	return s.db.Exec(`
		DELETE FROM championship_results
		WHERE championship_id = ? AND season = ? AND group_name = ? AND team_id = ?
	`, championshipID, season, groupName, teamID).Error
}

func (s *PostgresStore) CreateZoneRule(championshipID int, season, name, color, positions string, startPos, endPos int) (models.ZoneRule, error) {
	var item models.ZoneRule
	err := s.db.Raw(`
		INSERT INTO championship_zone_rules (championship_id, season, name, color, start_pos, end_pos, positions)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		RETURNING id, name, color, start_pos, end_pos, COALESCE(positions, '') AS positions, 'custom-' || id::text AS zone_key
	`, championshipID, season, name, color, startPos, endPos, positions).Scan(&item).Error
	return item, err
}

func (s *PostgresStore) UpdateZoneRule(id int, name, color, positions string, startPos, endPos int) (models.ZoneRule, error) {
	var item models.ZoneRule
	err := s.db.Raw(`
		UPDATE championship_zone_rules
		SET name = ?, color = ?, start_pos = ?, end_pos = ?, positions = ?
		WHERE id = ?
		RETURNING id, name, color, start_pos, end_pos, COALESCE(positions, '') AS positions, 'custom-' || id::text AS zone_key
	`, name, color, startPos, endPos, positions, id).Scan(&item).Error
	return item, err
}

func (s *PostgresStore) DeleteZoneRule(id int) error {
	return s.db.Exec(`DELETE FROM championship_zone_rules WHERE id = ?`, id).Error
}

func (s *PostgresStore) CreatePlayoffStage(championshipID int, season, startRound string) error {
	rounds := playoffRoundsFrom(startRound)
	return s.db.Transaction(func(tx *gorm.DB) error {
		for _, round := range rounds {
			for slot := 1; slot <= playoffRoundSlots(round); slot++ {
				if err := tx.Exec(`
					INSERT INTO matches (championship_id, season, home_team_id, away_team_id, home_score, away_score, status, date, kickoff_time, stage, playoff_round, bracket_slot)
					VALUES (?, ?, NULL, NULL, 0, 0, 'scheduled', CURRENT_DATE, TIME '20:00', 'playoff', ?, ?)
				`, championshipID, season, round, slot).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (s *PostgresStore) DeletePlayoffStage(championshipID int, season string) error {
	return s.db.Exec(`
		DELETE FROM matches
		WHERE championship_id = ? AND season = ? AND stage = 'playoff'
	`, championshipID, season).Error
}

func (s *PostgresStore) UpdateMatchTeams(id int, homeTeamID, awayTeamID *int) error {
	return s.db.Exec(`
		UPDATE matches
		SET home_team_id = ?, away_team_id = ?
		WHERE id = ?
	`, homeTeamID, awayTeamID, id).Error
}

func playoffRoundsFrom(startRound string) []string {
	all := []string{"R16", "QF", "SF", "F"}
	startRound = strings.ToUpper(strings.TrimSpace(startRound))
	for i, round := range all {
		if round == startRound {
			return all[i:]
		}
	}
	return []string{"QF", "SF", "F"}
}

func playoffRoundSlots(round string) int {
	switch round {
	case "R16":
		return 8
	case "QF":
		return 4
	case "SF":
		return 2
	case "F":
		return 1
	default:
		panic(fmt.Sprintf("unknown playoff round %s", round))
	}
}
