package models

import "time"

type MatchEvent struct {
	ID              int       `json:"id"`
	MatchID         int       `json:"matchId"`
	EventType       string    `json:"eventType"`
	TeamID          int       `json:"teamId"`
	TeamName        string    `json:"teamName,omitempty"`
	PlayerID        *int      `json:"playerId"`
	PlayerName      string    `json:"playerName,omitempty"`
	RelatedPlayerID *int      `json:"relatedPlayerId"`
	RelatedName     string    `json:"relatedPlayerName,omitempty"`
	MatchMinute     int       `json:"matchMinute"`
	ExtraMinute     int       `json:"extraMinute"`
	MatchSecond     int       `json:"matchSecond"`
	TimeLabel       string    `json:"timeLabel"`
	CreatedAt       time.Time `json:"createdAt"`
}

type MatchLiveState struct {
	MatchID      int          `json:"matchId"`
	Status       string       `json:"status"`
	HomeScore    int          `json:"homeScore"`
	AwayScore    int          `json:"awayScore"`
	CurrentHalf  int          `json:"currentHalf"`
	IsOnBreak    bool         `json:"isOnBreak"`
	DisplayTime  string       `json:"displayTime"`
	MatchMinute  int          `json:"matchMinute"`
	ExtraMinute  int          `json:"extraMinute"`
	MatchSecond  int          `json:"matchSecond"`
	HomeTeamID   int          `json:"homeTeamId"`
	AwayTeamID   int          `json:"awayTeamId"`
	HomeTeamName string       `json:"homeTeamName"`
	AwayTeamName string       `json:"awayTeamName"`
	HomeLogoURL  string       `json:"homeLogoUrl,omitempty"`
	AwayLogoURL  string       `json:"awayLogoUrl,omitempty"`
	HomeCoach    string       `json:"homeCoach,omitempty"`
	AwayCoach    string       `json:"awayCoach,omitempty"`
	Events       []MatchEvent `json:"events"`
	HomeSquad    []Player     `json:"homeSquad"`
	AwaySquad    []Player     `json:"awaySquad"`
}
