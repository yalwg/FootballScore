package store

import (
	"errors"
	"time"

	"footballscore/internal/matchclock"
	"footballscore/internal/models"
	"gorm.io/gorm"
)

func (s *PostgresStore) GetMatchDetail(id int) (models.Match, bool, error) {
	var m models.Match
	err := s.db.Raw(`
		SELECT
			m.id,
			COALESCE((
				SELECT cr.championship_id
				FROM championship_results cr
				WHERE cr.team_id = m.home_team_id AND cr.season = m.season
				ORDER BY cr.championship_id LIMIT 1
			), m.championship_id) AS championship_id,
			m.season, COALESCE(m.home_team_id, 0) AS home_team_id, COALESCE(m.away_team_id, 0) AS away_team_id,
			m.home_score, m.away_score,
			m.went_extra_time, m.went_penalties, m.home_penalty_score, m.away_penalty_score,
			m.status, m.date, m.kickoff_time::text AS kickoff_time, m.started_at, m.second_half_started_at, m.break_started_at,
			m.is_on_break, m.current_half, m.frozen_minute, m.frozen_extra_minute, m.frozen_second,
			COALESCE(ht.name, 'N/A') AS home_team_name,
			COALESCE(at.name, 'N/A') AS away_team_name,
			COALESCE(ht.logo_url, '') AS home_logo_url,
			COALESCE(at.logo_url, '') AS away_logo_url
		FROM matches m
		LEFT JOIN teams ht ON ht.id = m.home_team_id
		LEFT JOIN teams at ON at.id = m.away_team_id
		WHERE m.id = ?
	`, id).Take(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Match{}, false, nil
	}
	return m, err == nil, err
}

func (s *PostgresStore) GetTeamByID(id int) (models.Team, bool, error) {
	var t models.Team
	err := s.db.Raw(`
		SELECT id, name, short_name, team_type, COALESCE(country, '') AS country,
		       COALESCE(coach_name, '') AS coach_name,
		       COALESCE(logo_url, '') AS logo_url
		FROM teams WHERE id = ?
	`, id).Take(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Team{}, false, nil
	}
	return t, err == nil, err
}

func (s *PostgresStore) GetPlayerByID(id int) (models.Player, bool, error) {
	var p models.Player
	err := s.db.Raw(`
		SELECT id, full_name, position, appearances, goals, assists,
		       nationality, market_value, COALESCE(photo_url, '') AS photo_url,
		       COALESCE(birth_date::text, '') AS birth_date
		FROM players WHERE id = ?
	`, id).Take(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Player{}, false, nil
	}
	return p, err == nil, err
}

func (s *PostgresStore) ListTeamSeasons(teamID int) ([]string, error) {
	var rows []struct {
		Season string `gorm:"column:season"`
	}
	err := s.db.Raw(`
		SELECT DISTINCT season FROM (
			SELECT season FROM championship_results WHERE team_id = ?
			UNION
			SELECT season FROM team_squads WHERE team_id = ?
			UNION
			SELECT season FROM transfers WHERE to_team_id = ? OR from_team_id = ?
	) s ORDER BY season DESC
	`, teamID, teamID, teamID, teamID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	items := make([]string, 0, len(rows))
	for _, row := range rows {
		items = append(items, row.Season)
	}
	return items, nil
}

func (s *PostgresStore) ListTeamSquad(teamID int, season string) ([]models.Player, error) {
	var items []models.Player
	err := s.db.Raw(`
		SELECT p.id, p.full_name, p.position, p.appearances, p.goals, p.assists,
		       p.nationality, p.market_value, COALESCE(p.photo_url, '') AS photo_url,
		       COALESCE(p.birth_date::text, '') AS birth_date,
		       COALESCE(ts.shirt_number, 0) AS shirt_number,
		       COALESCE(ts.lineup_order, 999) AS lineup_order
		FROM team_squads ts
		INNER JOIN players p ON p.id = ts.player_id
		WHERE ts.team_id = ? AND ts.season = ?
		ORDER BY COALESCE(ts.lineup_order, 999), COALESCE(ts.shirt_number, 999), p.full_name
	`, teamID, season).Scan(&items).Error
	if items == nil {
		items = []models.Player{}
	}
	return items, err
}

func (s *PostgresStore) ListTeamTransfers(teamID int) ([]models.Transfer, error) {
	var items []models.Transfer
	err := s.db.Raw(`
		SELECT t.id, t.player_id, p.full_name AS player_name,
		       t.from_team_id, ft.name AS from_team_name,
		       t.to_team_id, tt.name AS to_team_name,
		       t.fee, t.transfer_date, t.season
		FROM transfers t
		INNER JOIN players p ON p.id = t.player_id
		LEFT JOIN teams ft ON ft.id = t.from_team_id
		INNER JOIN teams tt ON tt.id = t.to_team_id
		WHERE t.to_team_id = ? OR t.from_team_id = ?
		ORDER BY t.transfer_date DESC, t.id DESC
	`, teamID, teamID).Scan(&items).Error
	if items == nil {
		items = []models.Transfer{}
	}
	return items, err
}

func (s *PostgresStore) ListTeamCompetitionStats(teamID int) ([]models.TeamCompetitionStats, error) {
	var items []models.TeamCompetitionStats
	err := s.db.Raw(`
		WITH team_matches AS (
			SELECT
				m.championship_id,
				c.name AS championship_name,
				m.season,
				COALESCE(m.stage, 'league') = 'playoff' AS is_playoff,
				CASE WHEN m.home_team_id = ? THEN m.home_score ELSE m.away_score END AS goals_for,
				CASE WHEN m.home_team_id = ? THEN m.away_score ELSE m.home_score END AS goals_against
			FROM matches m
			INNER JOIN championships c ON c.id = m.championship_id
			WHERE m.status = 'finished'
				AND (m.home_team_id = ? OR m.away_team_id = ?)
		)
		SELECT
			championship_id,
			championship_name,
			season,
			COUNT(*)::int AS played,
			SUM(CASE WHEN goals_for > goals_against THEN 1 ELSE 0 END)::int AS wins,
			SUM(CASE WHEN goals_for = goals_against THEN 1 ELSE 0 END)::int AS draws,
			SUM(CASE WHEN goals_for < goals_against THEN 1 ELSE 0 END)::int AS losses,
			SUM(goals_for)::int AS goals_for,
			SUM(goals_against)::int AS goals_against,
			(SUM(goals_for) - SUM(goals_against))::int AS goal_diff,
			SUM(CASE
				WHEN is_playoff THEN 0
				WHEN goals_for > goals_against THEN 3
				WHEN goals_for = goals_against THEN 1
				ELSE 0
			END)::int AS points
		FROM team_matches
		GROUP BY championship_id, championship_name, season
		ORDER BY season DESC, championship_name
	`, teamID, teamID, teamID, teamID).Scan(&items).Error
	if items == nil {
		items = []models.TeamCompetitionStats{}
	}
	return items, err
}

func (s *PostgresStore) ListTeamChampionships(teamID int) ([]models.Championship, error) {
	var items []models.Championship
	err := s.db.Raw(`
		SELECT DISTINCT c.id, c.name, c.type, COALESCE(c.country, '') AS country,
			COALESCE(c.logo_url, '') AS logo_url, c.format,
			c.ucl_spots, c.uel_spots, c.conference_spots, c.relegation_spots
		FROM championships c
		WHERE EXISTS (
			SELECT 1 FROM championship_results cr
			WHERE cr.championship_id = c.id AND cr.team_id = ?
		) OR EXISTS (
			SELECT 1 FROM matches m
			WHERE m.championship_id = c.id AND (m.home_team_id = ? OR m.away_team_id = ?)
		)
		ORDER BY c.name
	`, teamID, teamID, teamID).Scan(&items).Error
	if items == nil {
		items = []models.Championship{}
	}
	return items, err
}

func (s *PostgresStore) ListTeamMatchLog(teamID, limit int) ([]models.TeamMatchLogItem, error) {
	if limit <= 0 {
		limit = 20
	}
	var items []models.TeamMatchLogItem
	err := s.db.Raw(`
		SELECT
			m.id AS match_id,
			m.championship_id,
			c.name AS championship_name,
			m.season,
			m.date,
			CASE WHEN m.home_team_id = ? THEN m.away_team_id ELSE m.home_team_id END AS opponent_id,
			COALESCE(opp.name, 'N/A') AS opponent_name,
			COALESCE(opp.logo_url, '') AS opponent_logo_url,
			COALESCE(m.home_team_id, 0) AS home_team_id,
			COALESCE(m.away_team_id, 0) AS away_team_id,
			m.home_score,
			m.away_score,
			m.status
		FROM matches m
		INNER JOIN championships c ON c.id = m.championship_id
		LEFT JOIN teams opp ON opp.id = CASE WHEN m.home_team_id = ? THEN m.away_team_id ELSE m.home_team_id END
		WHERE (m.home_team_id = ? OR m.away_team_id = ?)
		ORDER BY m.date DESC, m.id DESC
		LIMIT ?
	`, teamID, teamID, teamID, teamID, limit).Scan(&items).Error
	if items == nil {
		items = []models.TeamMatchLogItem{}
	}
	return items, err
}

func (s *PostgresStore) ListMatchLineup(matchID, teamID int) ([]models.MatchLineupPlayer, error) {
	var items []models.MatchLineupPlayer
	err := s.db.Raw(`
		SELECT p.id, p.full_name, p.position, p.appearances, p.goals, p.assists,
		       p.nationality, p.market_value, COALESCE(p.photo_url, '') AS photo_url,
		       COALESCE(p.birth_date::text, '') AS birth_date,
		       COALESCE(ts.shirt_number, 0) AS shirt_number,
		       COALESCE(ml.lineup_order, 999) AS lineup_order,
		       ml.role
		FROM match_lineups ml
		INNER JOIN players p ON p.id = ml.player_id
		LEFT JOIN matches m ON m.id = ml.match_id
		LEFT JOIN team_squads ts ON ts.team_id = ml.team_id AND ts.player_id = ml.player_id AND ts.season = m.season
		WHERE ml.match_id = ? AND ml.team_id = ?
		ORDER BY CASE ml.role WHEN 'starter' THEN 0 ELSE 1 END, ml.lineup_order, p.full_name
	`, matchID, teamID).Scan(&items).Error
	if items == nil {
		items = []models.MatchLineupPlayer{}
	}
	return items, err
}

func (s *PostgresStore) ReplaceMatchLineup(matchID, teamID int, starters, bench []int) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`DELETE FROM match_lineups WHERE match_id = ? AND team_id = ?`, matchID, teamID).Error; err != nil {
			return err
		}
		for i, playerID := range starters {
			if err := tx.Exec(`
				INSERT INTO match_lineups (match_id, team_id, player_id, role, lineup_order)
				VALUES (?, ?, ?, 'starter', ?)
			`, matchID, teamID, playerID, i+1).Error; err != nil {
				return err
			}
		}
		for i, playerID := range bench {
			if err := tx.Exec(`
				INSERT INTO match_lineups (match_id, team_id, player_id, role, lineup_order)
				VALUES (?, ?, ?, 'bench', ?)
			`, matchID, teamID, playerID, i+1).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *PostgresStore) ListMatchEvents(matchID int) ([]models.MatchEvent, error) {
	var items []models.MatchEvent
	err := s.db.Raw(`
		SELECT me.id, me.match_id, me.event_type, me.team_id, tm.name AS team_name,
		       me.player_id, p.full_name AS player_name,
		       me.related_player_id, rp.full_name AS related_name,
		       me.match_minute, me.extra_minute, me.match_second, me.created_at
		FROM match_events me
		INNER JOIN teams tm ON tm.id = me.team_id
		LEFT JOIN players p ON p.id = me.player_id
		LEFT JOIN players rp ON rp.id = me.related_player_id
		WHERE me.match_id = ?
		ORDER BY me.match_minute, me.extra_minute, me.match_second, me.id
	`, matchID).Scan(&items).Error
	for i := range items {
		items[i].TimeLabel = matchclock.FormatEventTime(items[i].MatchMinute, items[i].ExtraMinute, items[i].MatchSecond)
	}
	return items, err
}

func (s *PostgresStore) CountMatchPlayerEvents(matchID int, eventType string, playerID int) (int, error) {
	var count int
	err := s.db.Raw(`
		SELECT COUNT(*)::int
		FROM match_events
		WHERE match_id = ? AND event_type = ? AND player_id = ?
	`, matchID, eventType, playerID).Scan(&count).Error
	return count, err
}

func (s *PostgresStore) GetUserByEmail(email string) (models.User, string, bool, error) {
	var row struct {
		ID           int       `gorm:"column:id"`
		Email        string    `gorm:"column:email"`
		Role         string    `gorm:"column:role"`
		CreatedAt    time.Time `gorm:"column:created_at"`
		PasswordHash string    `gorm:"column:password_hash"`
	}
	err := s.db.Raw(`SELECT id, email, role, created_at, password_hash FROM users WHERE email = ?`, email).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.User{}, "", false, nil
	}
	if err != nil {
		return models.User{}, "", false, err
	}
	return models.User{ID: row.ID, Email: row.Email, Role: row.Role, CreatedAt: row.CreatedAt}, row.PasswordHash, true, nil
}

func (s *PostgresStore) CreateUser(email, passwordHash, role string) (models.User, error) {
	var u models.User
	err := s.db.Raw(`
		INSERT INTO users (email, password_hash, role)
		VALUES (?, ?, ?)
		RETURNING id, email, role, created_at
	`, email, passwordHash, role).Scan(&u).Error
	return u, err
}

func (s *PostgresStore) GetUserByID(id int) (models.User, bool, error) {
	var u models.User
	err := s.db.Raw(`SELECT id, email, role, created_at FROM users WHERE id = ?`, id).Take(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.User{}, false, nil
	}
	return u, err == nil, err
}

func (s *PostgresStore) SubscribeTeam(userID, teamID int) error {
	return s.db.Exec(`INSERT INTO user_team_subscriptions (user_id, team_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, userID, teamID).Error
}

func (s *PostgresStore) UnsubscribeTeam(userID, teamID int) error {
	return s.db.Exec(`DELETE FROM user_team_subscriptions WHERE user_id = ? AND team_id = ?`, userID, teamID).Error
}

func (s *PostgresStore) SubscribePlayer(userID, playerID int) error {
	return s.db.Exec(`INSERT INTO user_player_subscriptions (user_id, player_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, userID, playerID).Error
}

func (s *PostgresStore) UnsubscribePlayer(userID, playerID int) error {
	return s.db.Exec(`DELETE FROM user_player_subscriptions WHERE user_id = ? AND player_id = ?`, userID, playerID).Error
}

func (s *PostgresStore) ListUserTeamSubscriptions(userID int) ([]models.Team, error) {
	var items []models.Team
	err := s.db.Raw(`
		SELECT t.id, t.name, t.short_name, t.team_type, COALESCE(t.country, '') AS country,
		       COALESCE(t.coach_name, '') AS coach_name,
		       COALESCE(t.logo_url, '') AS logo_url
		FROM user_team_subscriptions uts
		INNER JOIN teams t ON t.id = uts.team_id
		WHERE uts.user_id = ?
		ORDER BY t.name
	`, userID).Scan(&items).Error
	if items == nil {
		items = []models.Team{}
	}
	return items, err
}

func (s *PostgresStore) ListUserPlayerSubscriptions(userID int) ([]models.Player, error) {
	var items []models.Player
	err := s.db.Raw(`
		SELECT p.id, p.full_name, p.position, p.appearances, p.goals, p.assists,
		       p.nationality, p.market_value, COALESCE(p.photo_url, '') AS photo_url
		FROM user_player_subscriptions ups
		INNER JOIN players p ON p.id = ups.player_id
		WHERE ups.user_id = ?
		ORDER BY p.full_name
	`, userID).Scan(&items).Error
	if items == nil {
		items = []models.Player{}
	}
	return items, err
}

func (s *PostgresStore) CreateChampionship(name, chType string) (models.Championship, error) {
	var c models.Championship
	err := s.db.Raw(`
		INSERT INTO championships (name, type) VALUES (?, ?)
		RETURNING id, name, type, COALESCE(country, '') AS country, COALESCE(logo_url, '') AS logo_url
	`, name, chType).Scan(&c).Error
	return c, err
}

func (s *PostgresStore) UpdateChampionship(id int, name, chType string) error {
	return s.db.Exec(`UPDATE championships SET name = ?, type = ? WHERE id = ?`, name, chType, id).Error
}

func (s *PostgresStore) DeleteChampionship(id int) error {
	return s.db.Exec(`DELETE FROM championships WHERE id = ?`, id).Error
}

func (s *PostgresStore) UpdateChampionshipLogo(id int, logoURL string) error {
	return s.db.Exec(`UPDATE championships SET logo_url = ? WHERE id = ?`, logoURL, id).Error
}

func (s *PostgresStore) CreateTeam(name, shortName, teamType string) (models.Team, error) {
	var t models.Team
	err := s.db.Raw(`
		INSERT INTO teams (name, short_name, team_type) VALUES (?, ?, ?)
		RETURNING id, name, short_name, team_type, COALESCE(country, '') AS country,
		          COALESCE(coach_name, '') AS coach_name,
		          COALESCE(logo_url, '') AS logo_url
	`, name, shortName, teamType).Scan(&t).Error
	return t, err
}

func (s *PostgresStore) UpdateTeam(id int, name, shortName, teamType, coachName string) error {
	return s.db.Exec(`UPDATE teams SET name = ?, short_name = ?, team_type = ?, coach_name = ? WHERE id = ?`, name, shortName, teamType, coachName, id).Error
}

func (s *PostgresStore) DeleteTeam(id int) error {
	return s.db.Exec(`DELETE FROM teams WHERE id = ?`, id).Error
}

func (s *PostgresStore) UpdateTeamLogo(id int, logoURL string) error {
	return s.db.Exec(`UPDATE teams SET logo_url = ? WHERE id = ?`, logoURL, id).Error
}

func (s *PostgresStore) CreatePlayer(fullName, position, nationality string, marketValue int64) (models.Player, error) {
	var p models.Player
	err := s.db.Raw(`
		INSERT INTO players (full_name, position, nationality, market_value)
		VALUES (?, ?, ?, ?)
		RETURNING id, full_name, position, appearances, goals, assists, nationality, market_value, COALESCE(photo_url, '') AS photo_url
	`, fullName, position, nationality, marketValue).Scan(&p).Error
	return p, err
}

func (s *PostgresStore) UpdatePlayer(id int, fullName, position, nationality, birthDate string, marketValue int64) error {
	return s.db.Exec(`
		UPDATE players
		SET full_name = ?, position = ?, nationality = ?, birth_date = NULLIF(?, '')::date, market_value = ?
		WHERE id = ?
	`, fullName, position, nationality, birthDate, marketValue, id).Error
}

func (s *PostgresStore) DeletePlayer(id int) error {
	return s.db.Exec(`DELETE FROM players WHERE id = ?`, id).Error
}

func (s *PostgresStore) UpdatePlayerPhoto(id int, photoURL string) error {
	return s.db.Exec(`UPDATE players SET photo_url = ? WHERE id = ?`, photoURL, id).Error
}

func (s *PostgresStore) AddPlayerToSquad(teamID, playerID int, season string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`DELETE FROM team_squads WHERE player_id = ? AND season = ? AND team_id <> ?`, playerID, season, teamID).Error; err != nil {
			return err
		}
		return tx.Exec(`INSERT INTO team_squads (team_id, player_id, season) VALUES (?, ?, ?) ON CONFLICT DO NOTHING`, teamID, playerID, season).Error
	})
}

func (s *PostgresStore) CreateTransfer(playerID int, fromTeamID *int, toTeamID int, fee int64, transferDate time.Time, season string) (models.Transfer, error) {
	var item models.Transfer
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Raw(`
			INSERT INTO transfers (player_id, from_team_id, to_team_id, fee, transfer_date, season)
			VALUES (?, ?, ?, ?, ?, ?)
			RETURNING id, player_id, from_team_id, to_team_id, fee, transfer_date, season
		`, playerID, fromTeamID, toTeamID, fee, transferDate, season).Scan(&item).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			DELETE FROM team_squads
			WHERE player_id = ? AND season = ? AND team_id <> ?
		`, playerID, season, toTeamID).Error; err != nil {
			return err
		}
		return tx.Exec(`
			INSERT INTO team_squads (team_id, player_id, season)
			VALUES (?, ?, ?)
			ON CONFLICT DO NOTHING
		`, toTeamID, playerID, season).Error
	})
	if err != nil {
		return models.Transfer{}, err
	}
	return item, nil
}

func (s *PostgresStore) CreateMatch(championshipID int, season string, homeTeamID, awayTeamID int, date time.Time) (models.Match, error) {
	var m models.Match
	err := s.db.Raw(`
		INSERT INTO matches (championship_id, season, home_team_id, away_team_id, home_score, away_score, status, date, kickoff_time)
		VALUES (?, ?, ?, ?, 0, 0, 'scheduled', ?, ?)
		RETURNING id, championship_id, season, home_team_id, away_team_id, home_score, away_score, status, date, kickoff_time::text AS kickoff_time
	`, championshipID, season, homeTeamID, awayTeamID, date, date.Format("15:04")).Scan(&m).Error
	return m, err
}

func (s *PostgresStore) CreateLeagueMatch(championshipID int, season string, homeTeamID, awayTeamID, roundNumber int, date time.Time) (models.Match, error) {
	var m models.Match
	err := s.db.Raw(`
		INSERT INTO matches (championship_id, season, home_team_id, away_team_id, home_score, away_score, status, date, kickoff_time, stage, round_number)
		VALUES (?, ?, ?, ?, 0, 0, 'scheduled', ?, ?, 'league', ?)
		RETURNING id, championship_id, season, home_team_id, away_team_id, home_score, away_score, status, date, kickoff_time::text AS kickoff_time, stage, round_number
	`, championshipID, season, homeTeamID, awayTeamID, date, date.Format("15:04"), roundNumber).Scan(&m).Error
	return m, err
}

func (s *PostgresStore) CreateGroupMatch(championshipID int, season, groupName string, homeTeamID, awayTeamID, roundNumber int, date time.Time) (models.Match, error) {
	var m models.Match
	err := s.db.Raw(`
		INSERT INTO matches (championship_id, season, home_team_id, away_team_id, home_score, away_score, status, date, kickoff_time, stage, round_number, group_name)
		VALUES (?, ?, ?, ?, 0, 0, 'scheduled', ?, ?, 'group', ?, ?)
		RETURNING id, championship_id, season, home_team_id, away_team_id, home_score, away_score, status, date, kickoff_time::text AS kickoff_time, stage, round_number, group_name
	`, championshipID, season, homeTeamID, awayTeamID, date, date.Format("15:04"), roundNumber, groupName).Scan(&m).Error
	return m, err
}

func (s *PostgresStore) StartMatch(id int, startedAt time.Time) error {
	return s.db.Exec(`
		UPDATE matches SET status = 'live', started_at = ?, current_half = 1,
			is_on_break = FALSE, break_started_at = NULL, second_half_started_at = NULL,
			frozen_minute = 0, frozen_extra_minute = 0, frozen_second = 0
		WHERE id = ? AND status = 'scheduled'
	`, startedAt, id).Error
}

func (s *PostgresStore) StartBreak(id int, breakStartedAt time.Time, minute, extraMinute, second int) error {
	return s.db.Exec(`
		UPDATE matches SET is_on_break = TRUE, break_started_at = ?,
			frozen_minute = ?, frozen_extra_minute = ?, frozen_second = ?
		WHERE id = ? AND status = 'live' AND is_on_break = FALSE
	`, breakStartedAt, minute, extraMinute, second, id).Error
}

func (s *PostgresStore) EndBreak(id int, secondHalfStartedAt time.Time) error {
	return s.db.Exec(`
		UPDATE matches SET is_on_break = FALSE, break_started_at = NULL,
			second_half_started_at = ?, current_half = 2,
			frozen_minute = 0, frozen_extra_minute = 0, frozen_second = 0
		WHERE id = ? AND status = 'live' AND is_on_break = TRUE
	`, secondHalfStartedAt, id).Error
}

func (s *PostgresStore) FinishMatch(id int) error {
	return s.db.Exec(`UPDATE matches SET status = 'finished', is_on_break = FALSE WHERE id = ? AND status = 'live'`, id).Error
}

func (s *PostgresStore) UpdateMatchScore(id int, homeScore, awayScore int) error {
	return s.db.Exec(`UPDATE matches SET home_score = ?, away_score = ? WHERE id = ?`, homeScore, awayScore, id).Error
}

func (s *PostgresStore) UpdateMatchResult(id int, homeScore, awayScore int, wentExtraTime, wentPenalties bool, homePenaltyScore, awayPenaltyScore int) error {
	return s.db.Exec(`
		UPDATE matches
		SET home_score = ?, away_score = ?,
			went_extra_time = ?, went_penalties = ?,
			home_penalty_score = ?, away_penalty_score = ?
		WHERE id = ?
	`, homeScore, awayScore, wentExtraTime, wentPenalties, homePenaltyScore, awayPenaltyScore, id).Error
}

func (s *PostgresStore) UpdateMatchStatus(id int, status string) error {
	return s.db.Exec(`UPDATE matches SET status = ? WHERE id = ?`, status, id).Error
}

func (s *PostgresStore) UpdateMatchSchedule(id int, date time.Time) error {
	return s.db.Exec(`UPDATE matches SET date = ?, kickoff_time = ? WHERE id = ?`, date, date.Format("15:04"), id).Error
}

func (s *PostgresStore) AddMatchEvent(event models.MatchEvent) (models.MatchEvent, error) {
	err := s.db.Raw(`
		INSERT INTO match_events (match_id, event_type, team_id, player_id, related_player_id, match_minute, extra_minute, match_second)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		RETURNING id, match_id, event_type, team_id, player_id, related_player_id, match_minute, extra_minute, match_second, created_at
	`, event.MatchID, event.EventType, event.TeamID, event.PlayerID, event.RelatedPlayerID,
		event.MatchMinute, event.ExtraMinute, event.MatchSecond).Scan(&event).Error
	if err != nil {
		return models.MatchEvent{}, err
	}
	event.TimeLabel = matchclock.FormatEventTime(event.MatchMinute, event.ExtraMinute, event.MatchSecond)
	return event, nil
}
