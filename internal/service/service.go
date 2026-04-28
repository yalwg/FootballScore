package service

import (
	"sort"

	"footballscore/internal/models"
	"footballscore/internal/store"
)

type FootballService struct {
	repo store.Repository
}

func NewFootballService(repo store.Repository) *FootballService {
	return &FootballService{repo: repo}
}

func (s *FootballService) ListChampionships() ([]models.Championship, error) {
	return s.repo.ListChampionships()
}

func (s *FootballService) ChampionshipExists(id int) (bool, error) {
	return s.repo.ChampionshipExists(id)
}

func (s *FootballService) ResolveChampionshipSeason(championshipID int, season string) (string, error) {
	if season != "" {
		return season, nil
	}
	seasons, err := s.repo.ListChampionshipSeasons(championshipID)
	if err != nil {
		return "", err
	}
	if len(seasons) == 0 {
		return "", nil
	}
	return seasons[0], nil
}

func (s *FootballService) ListChampionshipSeasons(championshipID int) ([]string, error) {
	return s.repo.ListChampionshipSeasons(championshipID)
}

func (s *FootballService) ListChampionshipResults(championshipID int, season string) ([]models.ChampionshipResult, error) {
	return s.repo.ListChampionshipResults(championshipID, season)
}

func (s *FootballService) ListMatches(championshipID *int) ([]models.Match, error) {
	return s.repo.ListMatches(championshipID)
}

func (s *FootballService) ListMatchPlayerStats(matchID int) ([]models.MatchPlayerStats, error) {
	return s.repo.ListMatchPlayerStats(matchID)
}

func (s *FootballService) GetMatchByID(id int) (models.Match, bool, error) {
	return s.repo.GetMatchByID(id)
}

func (s *FootballService) ListTeams(championshipID *int) ([]models.Team, error) {
	return s.repo.ListTeams(championshipID)
}

func (s *FootballService) ListPlayers(teamID *int) ([]models.Player, error) {
	return s.repo.ListPlayers(teamID)
}

func (s *FootballService) ListPlayerSeasonStats(playerID int, championshipID *int, season string) ([]models.PlayerSeasonStats, error) {
	return s.repo.ListPlayerSeasonStats(playerID, championshipID, season)
}

func (s *FootballService) BuildStandings(championshipID int, season string) ([]models.StandingRow, error) {
	teams, err := s.repo.ListTeamsByChampionshipSeason(championshipID, season)
	if err != nil {
		return nil, err
	}
	matches, err := s.repo.ListMatchesByChampionshipSeason(championshipID, season)
	if err != nil {
		return nil, err
	}

	teamMap := map[int]models.StandingRow{}
	for _, t := range teams {
		teamMap[t.ID] = models.StandingRow{
			TeamID:   t.ID,
			TeamName: t.Name,
		}
	}

	for _, m := range matches {
		if m.ChampionshipID != championshipID || m.Season != season || m.Status != "finished" {
			continue
		}

		home, okHome := teamMap[m.HomeTeamID]
		away, okAway := teamMap[m.AwayTeamID]
		if !okHome || !okAway {
			continue
		}

		home.Played++
		away.Played++
		home.GoalsFor += m.HomeScore
		home.GoalsAgainst += m.AwayScore
		away.GoalsFor += m.AwayScore
		away.GoalsAgainst += m.HomeScore

		switch {
		case m.HomeScore > m.AwayScore:
			home.Wins++
			home.Points += 3
			away.Losses++
		case m.HomeScore < m.AwayScore:
			away.Wins++
			away.Points += 3
			home.Losses++
		default:
			home.Draws++
			away.Draws++
			home.Points++
			away.Points++
		}

		home.GoalDiff = home.GoalsFor - home.GoalsAgainst
		away.GoalDiff = away.GoalsFor - away.GoalsAgainst
		teamMap[m.HomeTeamID] = home
		teamMap[m.AwayTeamID] = away
	}

	rows := make([]models.StandingRow, 0, len(teamMap))
	for _, row := range teamMap {
		rows = append(rows, row)
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Points != rows[j].Points {
			return rows[i].Points > rows[j].Points
		}
		if rows[i].GoalDiff != rows[j].GoalDiff {
			return rows[i].GoalDiff > rows[j].GoalDiff
		}
		if rows[i].GoalsFor != rows[j].GoalsFor {
			return rows[i].GoalsFor > rows[j].GoalsFor
		}
		return rows[i].TeamName < rows[j].TeamName
	})

	return rows, nil
}
