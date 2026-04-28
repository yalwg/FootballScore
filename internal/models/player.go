package models

type Player struct {
	ID          int    `json:"id"`
	FullName    string `json:"fullName"`
	Position    string `json:"position"`
	Appearances int    `json:"appearances"`
	Goals       int    `json:"goals"`
	Assists     int    `json:"assists"`
}
