package models

import "time"

type Match struct {
	ID             int       `json:"id"`
	ChampionshipID int       `json:"championshipId"`
	Season         string    `json:"season"`
	HomeTeamID     int       `json:"homeTeamId"`
	AwayTeamID     int       `json:"awayTeamId"`
	HomeScore      int       `json:"homeScore"`
	AwayScore      int       `json:"awayScore"`
	Status         string    `json:"status"`
	Date           time.Time `json:"date"`
}
