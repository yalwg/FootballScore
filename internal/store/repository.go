package store

import "footballscore/internal/models"

type Repository interface {
	ListChampionships() ([]models.Championship, error)
	ChampionshipExists(id int) (bool, error)
	ListChampionshipSeasons(championshipID int) ([]string, error)
	ListChampionshipResults(championshipID int, season string) ([]models.ChampionshipResult, error)
	ListMatchesByChampionshipSeason(championshipID int, season string) ([]models.Match, error)
	ListTeamsByChampionshipSeason(championshipID int, season string) ([]models.Team, error)
	ListMatches(championshipID *int) ([]models.Match, error)
	ListMatchPlayerStats(matchID int) ([]models.MatchPlayerStats, error)
	GetMatchByID(id int) (models.Match, bool, error)
	ListTeams(championshipID *int) ([]models.Team, error)
	ListPlayers(teamID *int) ([]models.Player, error)
	ListPlayerSeasonStats(playerID int, championshipID *int, season string) ([]models.PlayerSeasonStats, error)
}
