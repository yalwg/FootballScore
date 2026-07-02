package models

import "time"

type Transfer struct {
	ID           int       `json:"id"`
	PlayerID     int       `json:"playerId"`
	PlayerName   string    `json:"playerName,omitempty"`
	FromTeamID   *int      `json:"fromTeamId"`
	FromTeamName string    `json:"fromTeamName,omitempty"`
	ToTeamID     int       `json:"toTeamId"`
	ToTeamName   string    `json:"toTeamName,omitempty"`
	Fee          int64     `json:"fee"`
	TransferDate time.Time `json:"transferDate"`
	Season       string    `json:"season"`
}
