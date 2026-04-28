package models

type MatchPlayerStats struct {
	MatchID       int     `json:"matchId"`
	PlayerID      int     `json:"playerId"`
	PlayerName    string  `json:"playerName"`
	TeamID        int     `json:"teamId"`
	TeamName      string  `json:"teamName"`
	MinutesPlayed int     `json:"minutesPlayed"`
	Goals         int     `json:"goals"`
	Assists       int     `json:"assists"`
	Rating        float64 `json:"rating"`
}
