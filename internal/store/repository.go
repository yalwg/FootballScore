package store

import (
	"time"

	"footballscore/internal/models"
)

type Repository interface {
	ListChampionships() ([]models.Championship, error)
	GetChampionship(id int) (models.Championship, bool, error)
	ChampionshipExists(id int) (bool, error)
	ListChampionshipSeasons(championshipID int) ([]string, error)
	ListChampionshipGroups(championshipID int, season string) ([]string, error)
	HasPlayoffMatches(championshipID int, season string) (bool, error)
	ListZoneRules(championshipID int, season string) ([]models.ZoneRule, error)
	ListChampionshipResults(championshipID int, season string) ([]models.ChampionshipResult, error)
	ListGroupTeams(championshipID int, season, groupName string) ([]models.Team, error)
	ListMatchesByChampionshipSeason(championshipID int, season string) ([]models.Match, error)
	ListGroupMatches(championshipID int, season, groupName string) ([]models.Match, error)
	ListPlayoffMatches(championshipID int, season string) ([]models.PlayoffMatch, error)
	ListLeagueRoundMatches(championshipID int, season string) ([]models.MatchRoundItem, error)
	ListMatches(championshipID *int) ([]models.Match, error)
	ListMatchPlayerStats(matchID int) ([]models.MatchPlayerStats, error)
	GetMatchByID(id int) (models.Match, bool, error)
	GetMatchDetail(id int) (models.Match, bool, error)
	ListTeams(championshipID *int) ([]models.Team, error)
	GetTeamByID(id int) (models.Team, bool, error)
	ListPlayers(teamID *int) ([]models.Player, error)
	GetPlayerByID(id int) (models.Player, bool, error)
	ListPlayerSeasonStats(playerID int, championshipID *int, season string) ([]models.PlayerSeasonStats, error)
	ListPlayerMatchLog(playerID, limit int) ([]models.PlayerMatchLogItem, error)
	ListTeamSeasons(teamID int) ([]string, error)
	ListTeamSquad(teamID int, season string) ([]models.Player, error)
	ListTeamTransfers(teamID int) ([]models.Transfer, error)
	ListTeamCompetitionStats(teamID int) ([]models.TeamCompetitionStats, error)
	ListTeamChampionships(teamID int) ([]models.Championship, error)
	ListTeamMatchLog(teamID, limit int) ([]models.TeamMatchLogItem, error)
	ListTeamsByChampionshipSeason(championshipID int, season string) ([]models.Team, error)
	FindCommonGroupForTeams(championshipID int, season string, homeTeamID, awayTeamID int) (string, bool, error)
	HasGroups(championshipID int, season string) (bool, error)
	ListMatchEvents(matchID int) ([]models.MatchEvent, error)
	ListMatchLineup(matchID, teamID int) ([]models.MatchLineupPlayer, error)
	ReplaceMatchLineup(matchID, teamID int, starters, bench []int) error

	GetUserByEmail(email string) (models.User, string, bool, error)
	CreateUser(email, passwordHash, role string) (models.User, error)
	GetUserByID(id int) (models.User, bool, error)

	SubscribeTeam(userID, teamID int) error
	UnsubscribeTeam(userID, teamID int) error
	SubscribePlayer(userID, playerID int) error
	UnsubscribePlayer(userID, playerID int) error
	ListUserTeamSubscriptions(userID int) ([]models.Team, error)
	ListUserPlayerSubscriptions(userID int) ([]models.Player, error)

	CreateChampionship(name, chType string) (models.Championship, error)
	UpdateChampionship(id int, name, chType string) error
	DeleteChampionship(id int) error
	UpdateChampionshipLogo(id int, logoURL string) error
	CreateChampionshipSeason(championshipID int, season string) error
	CreateChampionshipGroup(championshipID int, season, groupName string) error
	DeleteChampionshipGroup(championshipID int, season, groupName string) error
	AddTeamToGroup(championshipID int, season, groupName string, teamID int) error
	RemoveTeamFromGroup(championshipID int, season, groupName string, teamID int) error
	CreateZoneRule(championshipID int, season, name, color, positions string, startPos, endPos int) (models.ZoneRule, error)
	UpdateZoneRule(id int, name, color, positions string, startPos, endPos int) (models.ZoneRule, error)
	DeleteZoneRule(id int) error
	CreatePlayoffStage(championshipID int, season, startRound string) error
	DeletePlayoffStage(championshipID int, season string) error
	UpdateMatchTeams(id int, homeTeamID, awayTeamID *int) error

	CreateTeam(name, shortName, teamType string) (models.Team, error)
	UpdateTeam(id int, name, shortName, teamType, coachName string) error
	DeleteTeam(id int) error
	UpdateTeamLogo(id int, logoURL string) error

	CreatePlayer(fullName, position, nationality string, marketValue int64) (models.Player, error)
	UpdatePlayer(id int, fullName, position, nationality, birthDate string, marketValue int64) error
	DeletePlayer(id int) error
	UpdatePlayerPhoto(id int, photoURL string) error
	AddPlayerToSquad(teamID, playerID int, season string) error
	CreateTransfer(playerID int, fromTeamID *int, toTeamID int, fee int64, transferDate time.Time, season string) (models.Transfer, error)

	CreateMatch(championshipID int, season string, homeTeamID, awayTeamID int, date time.Time) (models.Match, error)
	CreateLeagueMatch(championshipID int, season string, homeTeamID, awayTeamID, roundNumber int, date time.Time) (models.Match, error)
	CreateGroupMatch(championshipID int, season, groupName string, homeTeamID, awayTeamID, roundNumber int, date time.Time) (models.Match, error)
	StartMatch(id int, startedAt time.Time) error
	StartBreak(id int, breakStartedAt time.Time, minute, extraMinute, second int) error
	EndBreak(id int, secondHalfStartedAt time.Time) error
	FinishMatch(id int) error
	UpdateMatchScore(id int, homeScore, awayScore int) error
	UpdateMatchResult(id int, homeScore, awayScore int, wentExtraTime, wentPenalties bool, homePenaltyScore, awayPenaltyScore int) error
	UpdateMatchStatus(id int, status string) error
	UpdateMatchSchedule(id int, date time.Time) error
	AddMatchEvent(event models.MatchEvent) (models.MatchEvent, error)
	CountMatchPlayerEvents(matchID int, eventType string, playerID int) (int, error)
}
