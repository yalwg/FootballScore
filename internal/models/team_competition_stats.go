package models

type TeamCompetitionStats struct {
	ChampionshipID   int    `json:"championshipId"`
	ChampionshipName string `json:"championshipName"`
	Season           string `json:"season"`
	Stage            string `json:"stage"`
	Played           int    `json:"played"`
	Wins             int    `json:"wins"`
	Draws            int    `json:"draws"`
	Losses           int    `json:"losses"`
	GoalsFor         int    `json:"goalsFor"`
	GoalsAgainst     int    `json:"goalsAgainst"`
	GoalDiff         int    `json:"goalDiff"`
	Points           int    `json:"points"`
}
