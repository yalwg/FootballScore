package models

type Team struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	ShortName string `json:"shortName"`
	TeamType  string `json:"teamType"`
	Country   string `json:"country,omitempty"`
	CoachName string `json:"coachName,omitempty"`
	LogoURL   string `json:"logoUrl,omitempty"`
}
