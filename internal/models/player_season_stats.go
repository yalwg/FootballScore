package models

type PlayerSeasonStats struct {
	PlayerID       int     `json:"playerId"`
	PlayerName     string  `json:"playerName"`
	TeamID         int     `json:"teamId"`
	TeamName       string  `json:"teamName"`
	TeamLogoURL    string  `json:"teamLogoUrl,omitempty"`
	ChampionshipID int     `json:"championshipId"`
	Championship   string  `json:"championship"`
	Season         string  `json:"season"`
	Matches        int     `json:"matches"`
	Goals          int     `json:"goals"`
	Assists        int     `json:"assists"`
	AverageRating  float64 `json:"averageRating"`
}
