package models

import "time"

type PlayerMatchLogItem struct {
	MatchID          int       `json:"matchId"`
	ChampionshipID   int       `json:"championshipId"`
	ChampionshipName string    `json:"championshipName"`
	Season           string    `json:"season"`
	Date             time.Time `json:"date"`
	TeamID           int       `json:"teamId"`
	TeamName         string    `json:"teamName"`
	TeamLogoURL      string    `json:"teamLogoUrl,omitempty"`
	OpponentID       int       `json:"opponentId"`
	OpponentName     string    `json:"opponentName"`
	OpponentLogoURL  string    `json:"opponentLogoUrl,omitempty"`
	HomeScore        int       `json:"homeScore"`
	AwayScore        int       `json:"awayScore"`
	Minutes          int       `json:"minutes"`
	Goals            int       `json:"goals"`
	Assists          int       `json:"assists"`
}

type TeamMatchLogItem struct {
	MatchID          int       `json:"matchId"`
	ChampionshipID   int       `json:"championshipId"`
	ChampionshipName string    `json:"championshipName"`
	Season           string    `json:"season"`
	Date             time.Time `json:"date"`
	OpponentID       int       `json:"opponentId"`
	OpponentName     string    `json:"opponentName"`
	OpponentLogoURL  string    `json:"opponentLogoUrl,omitempty"`
	HomeTeamID       int       `json:"homeTeamId"`
	AwayTeamID       int       `json:"awayTeamId"`
	HomeScore        int       `json:"homeScore"`
	AwayScore        int       `json:"awayScore"`
	Status           string    `json:"status"`
}
