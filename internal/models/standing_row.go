package models

type StandingRow struct {
	Position     int    `json:"position"`
	TeamID       int    `json:"teamId"`
	TeamName     string `json:"teamName"`
	LogoURL      string `json:"logoUrl,omitempty"`
	TeamCountry  string `json:"teamCountry,omitempty"`
	Played       int    `json:"played"`
	Wins         int    `json:"wins"`
	Draws        int    `json:"draws"`
	Losses       int    `json:"losses"`
	GoalsFor     int    `json:"goalsFor"`
	GoalsAgainst int    `json:"goalsAgainst"`
	GoalDiff     int    `json:"goalDiff"`
	Points       int    `json:"points"`
	Zone         string `json:"zone,omitempty"`
	ZoneName     string `json:"zoneName,omitempty"`
	ZoneColor    string `json:"zoneColor,omitempty"`
}
