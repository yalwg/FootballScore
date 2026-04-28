package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"footballscore/internal/service"
)

type Handler struct {
	service *service.FootballService
}

func NewHandler(svc *service.FootballService) *Handler {
	return &Handler{service: svc}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Championships(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	items, err := h.service.ListChampionships()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load championships")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) ChampionshipRoutes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/championships/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) != 2 {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}

	championshipID, err := strconv.Atoi(parts[0])
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid championship id")
		return
	}

	exists, err := h.service.ChampionshipExists(championshipID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to check championship")
		return
	}
	if !exists {
		writeError(w, http.StatusNotFound, "championship not found")
		return
	}

	switch parts[1] {
	case "standings":
		season, err := h.service.ResolveChampionshipSeason(championshipID, r.URL.Query().Get("season"))
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to resolve season")
			return
		}
		if season == "" {
			writeError(w, http.StatusNotFound, "season not found")
			return
		}

		rows, err := h.service.BuildStandings(championshipID, season)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to build standings")
			return
		}
		writeJSON(w, http.StatusOK, rows)
	case "seasons":
		rows, err := h.service.ListChampionshipSeasons(championshipID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load seasons")
			return
		}
		writeJSON(w, http.StatusOK, rows)
	default:
		writeError(w, http.StatusNotFound, "route not found")
	}
}

func (h *Handler) Matches(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	chIDText := r.URL.Query().Get("championshipId")
	if chIDText == "" {
		items, err := h.service.ListMatches(nil)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load matches")
			return
		}
		writeJSON(w, http.StatusOK, items)
		return
	}

	chID, err := strconv.Atoi(chIDText)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid championshipId")
		return
	}

	items, err := h.service.ListMatches(&chID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load matches")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) MatchByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/matches/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusBadRequest, "invalid match id")
		return
	}

	matchID, err := strconv.Atoi(parts[0])
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid match id")
		return
	}

	if len(parts) == 2 && parts[1] == "players" {
		items, err := h.service.ListMatchPlayerStats(matchID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load match player stats")
			return
		}
		writeJSON(w, http.StatusOK, items)
		return
	}
	if len(parts) != 1 {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}

	match, ok, err := h.service.GetMatchByID(matchID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load match")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "match not found")
		return
	}
	writeJSON(w, http.StatusOK, match)
}

func (h *Handler) Teams(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	chIDText := r.URL.Query().Get("championshipId")
	if chIDText == "" {
		items, err := h.service.ListTeams(nil)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load teams")
			return
		}
		writeJSON(w, http.StatusOK, items)
		return
	}

	chID, err := strconv.Atoi(chIDText)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid championshipId")
		return
	}

	items, err := h.service.ListTeams(&chID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load teams")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) Players(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	teamIDText := r.URL.Query().Get("teamId")
	if teamIDText == "" {
		items, err := h.service.ListPlayers(nil)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load players")
			return
		}
		writeJSON(w, http.StatusOK, items)
		return
	}

	teamID, err := strconv.Atoi(teamIDText)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid teamId")
		return
	}

	items, err := h.service.ListPlayers(&teamID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load players")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) PlayerRoutes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/players/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) != 2 || parts[1] != "seasons" {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}

	playerID, err := strconv.Atoi(parts[0])
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid player id")
		return
	}

	var championshipID *int
	chIDText := r.URL.Query().Get("championshipId")
	if chIDText != "" {
		chID, err := strconv.Atoi(chIDText)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid championshipId")
			return
		}
		championshipID = &chID
	}

	season := r.URL.Query().Get("season")
	items, err := h.service.ListPlayerSeasonStats(playerID, championshipID, season)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load player seasons")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to encode json: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
