package store

import (
	"footballscore/internal/models"
)

func (s *PostgresStore) ListChampionshipGroups(championshipID int, season string) ([]string, error) {
	var rows []struct {
		GroupName string `gorm:"column:group_name"`
	}
	err := s.db.Raw(`
		SELECT DISTINCT group_name FROM (
			SELECT group_name
			FROM championship_groups
			WHERE championship_id = ? AND season = ?
			UNION
			SELECT group_name
			FROM championship_results
			WHERE championship_id = ? AND season = ? AND group_name IS NOT NULL AND group_name <> ''
		) g
		ORDER BY group_name
	`, championshipID, season, championshipID, season).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	items := make([]string, 0, len(rows))
	for _, row := range rows {
		items = append(items, row.GroupName)
	}
	return items, nil
}

func (s *PostgresStore) HasPlayoffMatches(championshipID int, season string) (bool, error) {
	var exists bool
	err := s.db.Raw(`
		SELECT EXISTS(
			SELECT 1 FROM matches
			WHERE championship_id = ? AND season = ? AND stage = 'playoff'
		)
	`, championshipID, season).Scan(&exists).Error
	return exists, err
}

func (s *PostgresStore) ListGroupTeams(championshipID int, season, groupName string) ([]models.Team, error) {
	var items []models.Team
	err := s.db.Raw(`
		SELECT t.id, t.name, t.short_name, t.team_type, COALESCE(t.country, '') AS country, COALESCE(t.logo_url, '') AS logo_url
		FROM teams t
		INNER JOIN championship_results cr ON cr.team_id = t.id
		WHERE cr.championship_id = ? AND cr.season = ? AND cr.group_name = ?
		ORDER BY cr.position NULLS LAST, t.name
	`, championshipID, season, groupName).Scan(&items).Error
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []models.Team{}, nil
	}
	return items, nil
}

func (s *PostgresStore) ListGroupMatches(championshipID int, season, groupName string) ([]models.Match, error) {
	var items []models.Match
	err := s.db.Raw(`
		SELECT m.id, m.championship_id, m.season, m.home_team_id, m.away_team_id,
			m.home_score, m.away_score, m.went_extra_time, m.went_penalties,
			m.home_penalty_score, m.away_penalty_score,
			m.status, m.date, m.kickoff_time::text AS kickoff_time, m.stage, m.round_number,
			m.group_name, m.playoff_round, m.bracket_slot
		FROM matches m
		WHERE m.championship_id = ? AND m.season = ? AND m.stage = 'group' AND m.group_name = ?
		ORDER BY m.round_number, m.id
	`, championshipID, season, groupName).Scan(&items).Error
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []models.Match{}, nil
	}
	return items, nil
}

func (s *PostgresStore) ListPlayoffMatches(championshipID int, season string) ([]models.PlayoffMatch, error) {
	var items []models.PlayoffMatch
	err := s.db.Raw(`
		SELECT m.id, m.playoff_round, COALESCE(m.bracket_slot, 0) AS bracket_slot,
			COALESCE(m.home_team_id, 0) AS home_team_id, COALESCE(m.away_team_id, 0) AS away_team_id,
			COALESCE(ht.name, 'N/A') AS home_team_name, COALESCE(at.name, 'N/A') AS away_team_name,
			COALESCE(ht.logo_url, '') AS home_logo_url,
			COALESCE(at.logo_url, '') AS away_logo_url,
			m.home_score, m.away_score,
			m.went_extra_time, m.went_penalties, m.home_penalty_score, m.away_penalty_score,
			m.status,
			m.date::text AS date,
			m.kickoff_time::text AS kickoff_time
		FROM matches m
		LEFT JOIN teams ht ON ht.id = m.home_team_id
		LEFT JOIN teams at ON at.id = m.away_team_id
		WHERE m.championship_id = ? AND m.season = ? AND m.stage = 'playoff'
		ORDER BY
			CASE m.playoff_round
				WHEN 'R16' THEN 1 WHEN 'QF' THEN 2 WHEN 'SF' THEN 3 WHEN 'F' THEN 4 WHEN '3RD' THEN 5
				ELSE 6
			END,
			m.bracket_slot, m.id
	`, championshipID, season).Scan(&items).Error
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []models.PlayoffMatch{}, nil
	}
	return items, nil
}

func (s *PostgresStore) ListLeagueRoundMatches(championshipID int, season string) ([]models.MatchRoundItem, error) {
	var items []models.MatchRoundItem
	err := s.db.Raw(`
		SELECT m.id, COALESCE(m.home_team_id, 0) AS home_team_id, COALESCE(m.away_team_id, 0) AS away_team_id,
			COALESCE(ht.name, 'N/A') AS home_team_name, COALESCE(at.name, 'N/A') AS away_team_name,
			COALESCE(ht.logo_url, '') AS home_logo_url,
			COALESCE(at.logo_url, '') AS away_logo_url,
			m.home_score, m.away_score,
			m.went_extra_time, m.went_penalties, m.home_penalty_score, m.away_penalty_score,
			m.status,
			m.date::text AS date,
			m.kickoff_time::text AS kickoff_time,
			m.round_number
		FROM matches m
		LEFT JOIN teams ht ON ht.id = m.home_team_id
		LEFT JOIN teams at ON at.id = m.away_team_id
		WHERE m.championship_id = ? AND m.season = ? AND m.stage IN ('league', 'group')
		ORDER BY m.round_number NULLS LAST, m.date, m.id
	`, championshipID, season).Scan(&items).Error
	if items == nil {
		items = []models.MatchRoundItem{}
	}
	return items, err
}
