package store

import (
	"errors"

	"footballscore/internal/models"
	"gorm.io/gorm"
)

type PostgresStore struct {
	db *gorm.DB
}

func NewPostgresStore(db *gorm.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) ListChampionships() ([]models.Championship, error) {
	var items []models.Championship
	if err := s.db.
		Table("championships").
		Select(`id, name, type, COALESCE(country, '') AS country, COALESCE(logo_url, '') AS logo_url, format,
			ucl_spots, uel_spots, conference_spots, relegation_spots`).
		Order("type, id").
		Scan(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *PostgresStore) GetChampionship(id int) (models.Championship, bool, error) {
	var c models.Championship
	err := s.db.Raw(`
		SELECT id, name, type, COALESCE(country, '') AS country, COALESCE(logo_url, '') AS logo_url, format,
			ucl_spots, uel_spots, conference_spots, relegation_spots
		FROM championships WHERE id = ?
	`, id).Take(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Championship{}, false, nil
	}
	return c, err == nil, err
}

func (s *PostgresStore) ChampionshipExists(id int) (bool, error) {
	var exists bool
	err := s.db.Raw("SELECT EXISTS(SELECT 1 FROM championships WHERE id = ?)", id).Scan(&exists).Error
	return exists, err
}

func (s *PostgresStore) ListChampionshipSeasons(championshipID int) ([]string, error) {
	var rows []struct {
		Season string `gorm:"column:season"`
	}
	err := s.db.Raw(`
		SELECT DISTINCT season FROM (
			SELECT season FROM championship_seasons WHERE championship_id = ?
			UNION
			SELECT season FROM championship_results WHERE championship_id = ?
			UNION
			SELECT season FROM matches WHERE championship_id = ?
		) s
		ORDER BY season DESC
	`, championshipID, championshipID, championshipID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	items := make([]string, 0, len(rows))
	for _, row := range rows {
		items = append(items, row.Season)
	}
	return items, nil
}

func (s *PostgresStore) ListChampionshipResults(championshipID int, season string) ([]models.ChampionshipResult, error) {
	var items []models.ChampionshipResult
	err := s.db.Raw(`
		SELECT
			cr.championship_id,
			cr.season,
			cr.team_id,
			t.name,
			cr.position,
			cr.points
		FROM championship_results cr
		INNER JOIN teams t ON t.id = cr.team_id
		WHERE cr.championship_id = ?
		  AND cr.season = ?
		ORDER BY cr.season DESC, cr.position
	`, championshipID, season).Scan(&items).Error
	return items, err
}

func (s *PostgresStore) ListMatchesByChampionshipSeason(championshipID int, season string) ([]models.Match, error) {
	var items []models.Match
	err := s.db.Raw(`
		SELECT
			m.id,
			m.championship_id AS championship_id,
			m.season,
			COALESCE(m.home_team_id, 0) AS home_team_id,
			COALESCE(m.away_team_id, 0) AS away_team_id,
			m.home_score,
			m.away_score,
			m.went_extra_time,
			m.went_penalties,
			m.home_penalty_score,
			m.away_penalty_score,
			m.status,
			m.date,
			m.kickoff_time::text AS kickoff_time,
			m.stage,
			m.round_number,
			m.group_name,
			m.playoff_round,
			m.bracket_slot
		FROM matches m
		WHERE m.championship_id = ?
		  AND m.season = ?
		ORDER BY m.id
	`, championshipID, season).Scan(&items).Error
	return items, err
}

func (s *PostgresStore) ListTeamsByChampionshipSeason(championshipID int, season string) ([]models.Team, error) {
	var items []models.Team
	err := s.db.Raw(`
		SELECT DISTINCT t.id, t.name, t.short_name, t.team_type, COALESCE(t.country, '') AS country,
			COALESCE(t.coach_name, '') AS coach_name,
			COALESCE(t.logo_url, '') AS logo_url
		FROM teams t
		INNER JOIN championship_results cr ON cr.team_id = t.id
		WHERE cr.championship_id = ?
		  AND cr.season = ?
		ORDER BY t.id
	`, championshipID, season).Scan(&items).Error
	return items, err
}

func (s *PostgresStore) FindCommonGroupForTeams(championshipID int, season string, homeTeamID, awayTeamID int) (string, bool, error) {
	var row struct {
		GroupName string `gorm:"column:group_name"`
	}
	err := s.db.Raw(`
		SELECT h.group_name
		FROM championship_results h
		INNER JOIN championship_results a
			ON a.championship_id = h.championship_id
			AND a.season = h.season
			AND a.group_name = h.group_name
		WHERE h.championship_id = ?
			AND h.season = ?
			AND h.team_id = ?
			AND a.team_id = ?
			AND h.group_name IS NOT NULL
			AND h.group_name <> ''
		LIMIT 1
	`, championshipID, season, homeTeamID, awayTeamID).Scan(&row).Error
	if err != nil {
		return "", false, err
	}
	return row.GroupName, row.GroupName != "", nil
}

func (s *PostgresStore) HasGroups(championshipID int, season string) (bool, error) {
	var exists bool
	err := s.db.Raw(`
		SELECT EXISTS(
			SELECT 1 FROM championship_groups
			WHERE championship_id = ? AND season = ?
			UNION
			SELECT 1 FROM championship_results
			WHERE championship_id = ? AND season = ? AND group_name IS NOT NULL AND group_name <> ''
		)
	`, championshipID, season, championshipID, season).Scan(&exists).Error
	return exists, err
}

func (s *PostgresStore) ListMatches(championshipID *int) ([]models.Match, error) {
	query := `
		SELECT
			m.id,
			m.championship_id,
			m.season,
			COALESCE(m.home_team_id, 0) AS home_team_id,
			COALESCE(m.away_team_id, 0) AS away_team_id,
			m.home_score,
			m.away_score,
			m.went_extra_time,
			m.went_penalties,
			m.home_penalty_score,
			m.away_penalty_score,
			m.status,
			m.date,
			m.kickoff_time::text AS kickoff_time,
			COALESCE(ht.name, 'N/A') AS home_team_name,
			COALESCE(at.name, 'N/A') AS away_team_name,
			COALESCE(ht.logo_url, '') AS home_logo_url,
			COALESCE(at.logo_url, '') AS away_logo_url
		FROM matches m
		LEFT JOIN teams ht ON ht.id = m.home_team_id
		LEFT JOIN teams at ON at.id = m.away_team_id
	`
	args := []any{}
	if championshipID != nil {
		query += ` WHERE m.championship_id = ?`
		args = append(args, *championshipID)
	}
	query += " ORDER BY m.id"

	var items []models.Match
	if err := s.db.Raw(query, args...).Scan(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *PostgresStore) GetMatchByID(id int) (models.Match, bool, error) {
	var m models.Match
	err := s.db.Raw(`
		SELECT
			id,
			COALESCE((
				SELECT cr.championship_id
				FROM championship_results cr
				WHERE cr.team_id = matches.home_team_id
				  AND cr.season = matches.season
				ORDER BY cr.championship_id
				LIMIT 1
			), 0) AS championship_id,
			season,
			COALESCE(home_team_id, 0) AS home_team_id,
			COALESCE(away_team_id, 0) AS away_team_id,
			home_score,
			away_score,
			went_extra_time,
			went_penalties,
			home_penalty_score,
			away_penalty_score,
			status,
			date,
			kickoff_time::text AS kickoff_time
		FROM matches
		WHERE id = ?
	`, id).Take(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Match{}, false, nil
	}
	if err != nil {
		return models.Match{}, false, err
	}
	return m, true, nil
}

func (s *PostgresStore) ListMatchPlayerStats(matchID int) ([]models.MatchPlayerStats, error) {
	var items []models.MatchPlayerStats
	err := s.db.Raw(`
		SELECT
			mps.match_id,
			mps.player_id,
			p.full_name AS player_name,
			mps.team_id,
			t.name AS team_name,
			mps.minutes_played,
			mps.goals,
			mps.assists,
			mps.rating
		FROM match_player_stats mps
		INNER JOIN players p ON p.id = mps.player_id
		INNER JOIN teams t ON t.id = mps.team_id
		WHERE mps.match_id = ?
		ORDER BY mps.rating DESC, p.full_name
	`, matchID).Scan(&items).Error
	return items, err
}

func (s *PostgresStore) ListTeams(championshipID *int) ([]models.Team, error) {
	query := `
		SELECT DISTINCT t.id, t.name, t.short_name, t.team_type, COALESCE(t.country, '') AS country, COALESCE(t.logo_url, '') AS logo_url
		FROM teams t
	`
	args := []any{}
	if championshipID != nil {
		query += `
			INNER JOIN championship_results cr ON cr.team_id = t.id
			WHERE cr.championship_id = ?
		`
		args = append(args, *championshipID)
	}
	query += " ORDER BY t.id"

	var items []models.Team
	if err := s.db.Raw(query, args...).Scan(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *PostgresStore) ListPlayers(teamID *int) ([]models.Player, error) {
	query := `
		SELECT p.id, p.full_name, p.position, p.appearances, p.goals, p.assists,
		       p.nationality, p.market_value, COALESCE(p.photo_url, '') AS photo_url,
		       COALESCE(p.birth_date::text, '') AS birth_date
		FROM players p
	`
	args := []any{}
	if teamID != nil {
		query += `
			WHERE EXISTS (
				SELECT 1
				FROM match_player_stats mps
				WHERE mps.player_id = p.id AND mps.team_id = ?
			)
		`
		args = append(args, *teamID)
	}
	query += " ORDER BY id"

	var items []models.Player
	if err := s.db.Raw(query, args...).Scan(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *PostgresStore) ListPlayerSeasonStats(playerID int, championshipID *int, season string) ([]models.PlayerSeasonStats, error) {
	query := `
		SELECT
			p.id AS player_id,
			p.full_name AS player_name,
			mps.team_id AS team_id,
			t.name AS team_name,
			COALESCE(t.logo_url, '') AS team_logo_url,
			cr.championship_id AS championship_id,
			c.name AS championship,
			cr.season AS season,
			COUNT(DISTINCT m.id) AS matches,
			COALESCE(SUM(mps.goals), 0) AS goals,
			COALESCE(SUM(mps.assists), 0) AS assists,
			COALESCE(ROUND(AVG(mps.rating), 2), 0) AS average_rating
		FROM players p
		INNER JOIN match_player_stats mps ON mps.player_id = p.id
		INNER JOIN teams t ON t.id = mps.team_id
		INNER JOIN matches m ON m.id = mps.match_id
		INNER JOIN championship_results cr
			ON cr.team_id = mps.team_id
			AND cr.season = m.season
		INNER JOIN championship_results opp_cr
			ON opp_cr.championship_id = cr.championship_id
			AND opp_cr.season = cr.season
			AND opp_cr.team_id = CASE
				WHEN mps.team_id = m.home_team_id THEN m.away_team_id
				ELSE m.home_team_id
			END
		INNER JOIN championships c ON c.id = cr.championship_id
		WHERE p.id = ?
	`
	args := []any{playerID}
	if championshipID != nil {
		query += " AND cr.championship_id = ?"
		args = append(args, *championshipID)
	}
	if season != "" {
		query += " AND cr.season = ?"
		args = append(args, season)
	}
	query += `
		GROUP BY p.id, p.full_name, mps.team_id, t.name, t.logo_url, cr.championship_id, c.name, cr.season
		ORDER BY cr.season DESC, c.name, t.name
	`

	var items []models.PlayerSeasonStats
	err := s.db.Raw(query, args...).Scan(&items).Error
	return items, err
}

func (s *PostgresStore) ListPlayerMatchLog(playerID, limit int) ([]models.PlayerMatchLogItem, error) {
	if limit <= 0 {
		limit = 20
	}
	var items []models.PlayerMatchLogItem
	err := s.db.Raw(`
		SELECT
			m.id AS match_id,
			m.championship_id,
			c.name AS championship_name,
			m.season,
			m.date,
			mps.team_id,
			t.name AS team_name,
			COALESCE(t.logo_url, '') AS team_logo_url,
			CASE WHEN mps.team_id = m.home_team_id THEN m.away_team_id ELSE m.home_team_id END AS opponent_id,
			COALESCE(opp.name, 'N/A') AS opponent_name,
			COALESCE(opp.logo_url, '') AS opponent_logo_url,
			m.home_score,
			m.away_score,
			mps.minutes_played AS minutes,
			mps.goals,
			mps.assists
		FROM match_player_stats mps
		INNER JOIN matches m ON m.id = mps.match_id
		INNER JOIN championships c ON c.id = m.championship_id
		INNER JOIN teams t ON t.id = mps.team_id
		LEFT JOIN teams opp ON opp.id = CASE WHEN mps.team_id = m.home_team_id THEN m.away_team_id ELSE m.home_team_id END
		WHERE mps.player_id = ?
		ORDER BY m.date DESC, m.id DESC
		LIMIT ?
	`, playerID, limit).Scan(&items).Error
	if items == nil {
		items = []models.PlayerMatchLogItem{}
	}
	return items, err
}
