package models

type Championship struct {
	ID              int    `json:"id"`
	Name            string `json:"name"`
	Type            string `json:"type"`
	Country         string `json:"country,omitempty"`
	LogoURL         string `json:"logoUrl,omitempty"`
	Format          string `json:"format,omitempty"`
	UCLSpots        int    `json:"uclSpots,omitempty"`
	UELSpots        int    `json:"uelSpots,omitempty"`
	ConferenceSpots int    `json:"conferenceSpots,omitempty"`
	RelegationSpots int    `json:"relegationSpots,omitempty"`
}
