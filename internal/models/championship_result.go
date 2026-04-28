package models

type ChampionshipResult struct {
	ChampionshipID int    `json:"championshipId"`
	Season         string `json:"season"`
	TeamID         int    `json:"teamId"`
	TeamName       string `json:"teamName"`
	Position       int    `json:"position"`
	Points         int    `json:"points"`
}
