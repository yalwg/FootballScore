package models

type Player struct {
	ID          int    `json:"id"`
	FullName    string `json:"fullName"`
	Position    string `json:"position"`
	Appearances int    `json:"appearances"`
	Goals       int    `json:"goals"`
	Assists     int    `json:"assists"`
	Nationality string `json:"nationality"`
	MarketValue int64  `json:"marketValue"`
	PhotoURL    string `json:"photoUrl,omitempty"`
	BirthDate   string `json:"birthDate,omitempty"`
	ShirtNumber int    `json:"shirtNumber,omitempty"`
	LineupOrder int    `json:"lineupOrder,omitempty"`
}
