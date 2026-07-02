package models

type MatchLineupPlayer struct {
	Player
	Role string `json:"role"`
}
