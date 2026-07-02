package models

import "time"

type Match struct {
	ID                  int        `json:"id"`
	ChampionshipID      int        `json:"championshipId"`
	Season              string     `json:"season"`
	HomeTeamID          int        `json:"homeTeamId"`
	AwayTeamID          int        `json:"awayTeamId"`
	HomeScore           int        `json:"homeScore"`
	AwayScore           int        `json:"awayScore"`
	WentExtraTime       bool       `json:"wentExtraTime"`
	WentPenalties       bool       `json:"wentPenalties"`
	HomePenaltyScore    int        `json:"homePenaltyScore"`
	AwayPenaltyScore    int        `json:"awayPenaltyScore"`
	Status              string     `json:"status"`
	Date                time.Time  `json:"date"`
	KickoffTime         string     `json:"kickoffTime,omitempty"`
	StartedAt           *time.Time `json:"startedAt,omitempty"`
	SecondHalfStartedAt *time.Time `json:"secondHalfStartedAt,omitempty"`
	BreakStartedAt      *time.Time `json:"breakStartedAt,omitempty"`
	IsOnBreak           bool       `json:"isOnBreak"`
	CurrentHalf         int        `json:"currentHalf"`
	FrozenMinute        int        `json:"frozenMinute"`
	FrozenExtraMinute   int        `json:"frozenExtraMinute"`
	FrozenSecond        int        `json:"frozenSecond"`
	Stage               string     `json:"stage,omitempty"`
	RoundNumber         *int       `json:"roundNumber,omitempty"`
	GroupName           string     `json:"groupName,omitempty"`
	PlayoffRound        string     `json:"playoffRound,omitempty"`
	BracketSlot         *int       `json:"bracketSlot,omitempty"`
	HomeTeamName        string     `json:"homeTeamName,omitempty"`
	AwayTeamName        string     `json:"awayTeamName,omitempty"`
	HomeLogoURL         string     `json:"homeLogoUrl,omitempty"`
	AwayLogoURL         string     `json:"awayLogoUrl,omitempty"`
}
