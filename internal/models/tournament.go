package models

type ChampionshipInfo struct {
	Championship
	Season     string   `json:"season"`
	Groups     []string `json:"groups"`
	HasPlayoff bool     `json:"hasPlayoff"`
}

type StandingsResponse struct {
	Rows  []StandingRow `json:"rows"`
	Rules StandingRules `json:"rules"`
}

type StandingRules struct {
	UCLSpots        int        `json:"uclSpots"`
	UELSpots        int        `json:"uelSpots"`
	ConferenceSpots int        `json:"conferenceSpots"`
	RelegationSpots int        `json:"relegationSpots"`
	TotalTeams      int        `json:"totalTeams"`
	Zones           []ZoneRule `json:"zones,omitempty"`
}

type ZoneRule struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	StartPos  int    `json:"startPos"`
	EndPos    int    `json:"endPos"`
	Positions string `json:"positions,omitempty"`
	ZoneKey   string `json:"zoneKey"`
}

type GroupStandings struct {
	GroupName string        `json:"groupName"`
	Rows      []StandingRow `json:"rows"`
}

type PlayoffMatch struct {
	ID               int    `json:"id"`
	PlayoffRound     string `json:"playoffRound"`
	BracketSlot      int    `json:"bracketSlot"`
	HomeTeamID       int    `json:"homeTeamId"`
	AwayTeamID       int    `json:"awayTeamId"`
	HomeTeamName     string `json:"homeTeamName"`
	AwayTeamName     string `json:"awayTeamName"`
	HomeLogoURL      string `json:"homeLogoUrl,omitempty"`
	AwayLogoURL      string `json:"awayLogoUrl,omitempty"`
	HomeScore        int    `json:"homeScore"`
	AwayScore        int    `json:"awayScore"`
	WentExtraTime    bool   `json:"wentExtraTime"`
	WentPenalties    bool   `json:"wentPenalties"`
	HomePenaltyScore int    `json:"homePenaltyScore"`
	AwayPenaltyScore int    `json:"awayPenaltyScore"`
	Status           string `json:"status"`
	Date             string `json:"date"`
	KickoffTime      string `json:"kickoffTime,omitempty"`
}

type PlayoffBracket struct {
	Rounds map[string][]PlayoffMatch `json:"rounds"`
	Order  []string                  `json:"order"`
}

type MatchRoundItem struct {
	ID               int    `json:"id"`
	HomeTeamID       int    `json:"homeTeamId"`
	AwayTeamID       int    `json:"awayTeamId"`
	HomeTeamName     string `json:"homeTeamName"`
	AwayTeamName     string `json:"awayTeamName"`
	HomeLogoURL      string `json:"homeLogoUrl,omitempty"`
	AwayLogoURL      string `json:"awayLogoUrl,omitempty"`
	HomeScore        int    `json:"homeScore"`
	AwayScore        int    `json:"awayScore"`
	WentExtraTime    bool   `json:"wentExtraTime"`
	WentPenalties    bool   `json:"wentPenalties"`
	HomePenaltyScore int    `json:"homePenaltyScore"`
	AwayPenaltyScore int    `json:"awayPenaltyScore"`
	Status           string `json:"status"`
	Date             string `json:"date"`
	KickoffTime      string `json:"kickoffTime,omitempty"`
	RoundNumber      int    `json:"roundNumber"`
}

type RoundFixtures struct {
	RoundNumber int              `json:"roundNumber"`
	Matches     []MatchRoundItem `json:"matches"`
}
