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
		Select("id, name").
		Order("id").
		Scan(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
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
		SELECT DISTINCT season
		FROM championship_results
		WHERE championship_id = ?
		ORDER BY season DESC
	`, championshipID).Scan(&rows).Error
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
			home_cr.championship_id AS championship_id,
			m.season,
			m.home_team_id,
			m.away_team_id,
			m.home_score,
			m.away_score,
			m.status,
			m.date
		FROM matches m
		INNER JOIN championship_results home_cr
			ON home_cr.team_id = m.home_team_id
			AND home_cr.season = m.season
		INNER JOIN championship_results away_cr
			ON away_cr.team_id = m.away_team_id
			AND away_cr.season = m.season
			AND away_cr.championship_id = home_cr.championship_id
		WHERE home_cr.championship_id = ?
		  AND m.season = ?
		ORDER BY m.id
	`, championshipID, season).Scan(&items).Error
	return items, err
}

func (s *PostgresStore) ListTeamsByChampionshipSeason(championshipID int, season string) ([]models.Team, error) {
	var items []models.Team
	err := s.db.Raw(`
		SELECT t.id, t.name, t.short_name
		FROM teams t
		INNER JOIN championship_results cr ON cr.team_id = t.id
		WHERE cr.championship_id = ?
		  AND cr.season = ?
		ORDER BY t.id
	`, championshipID, season).Scan(&items).Error
	return items, err
}

func (s *PostgresStore) ListMatches(championshipID *int) ([]models.Match, error) {
	query := `
		SELECT
			id,
			home_cr.championship_id AS championship_id,
			matches.season,
			home_team_id,
			away_team_id,
			home_score,
			away_score,
			status,
			date
		FROM matches
	`
	args := []any{}
	if championshipID != nil {
		query += `
			INNER JOIN championship_results home_cr
				ON home_cr.team_id = matches.home_team_id
				AND home_cr.season = matches.season
			INNER JOIN championship_results away_cr
				ON away_cr.team_id = matches.away_team_id
				AND away_cr.season = matches.season
				AND away_cr.championship_id = home_cr.championship_id
			WHERE home_cr.championship_id = ?
		`
		args = append(args, *championshipID)
	} else {
		query = `
			SELECT
				matches.id,
				COALESCE((
					SELECT cr.championship_id
					FROM championship_results cr
					WHERE cr.team_id = matches.home_team_id
					  AND cr.season = matches.season
					ORDER BY cr.championship_id
					LIMIT 1
				), 0) AS championship_id,
				matches.season,
				matches.home_team_id,
				matches.away_team_id,
				matches.home_score,
				matches.away_score,
				matches.status,
				matches.date
			FROM matches
		`
	}
	query += " ORDER BY id"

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
			home_team_id,
			away_team_id,
			home_score,
			away_score,
			status,
			date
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
		SELECT DISTINCT t.id, t.name, t.short_name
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
		SELECT p.id, p.full_name, p.position, p.appearances, p.goals, p.assists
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
		GROUP BY p.id, p.full_name, mps.team_id, t.name, cr.championship_id, c.name, cr.season
		ORDER BY cr.season DESC, c.name, t.name
	`

	var items []models.PlayerSeasonStats
	err := s.db.Raw(query, args...).Scan(&items).Error
	return items, err
}
