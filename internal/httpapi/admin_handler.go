package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"footballscore/internal/service"
	"footballscore/internal/storage"
)

func (h *Handler) AdminRoutes(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/admin/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}

	switch parts[0] {
	case "championships":
		h.adminChampionships(w, r, parts[1:])
	case "teams":
		h.adminTeams(w, r, parts[1:])
	case "players":
		h.adminPlayers(w, r, parts[1:])
	case "matches":
		h.adminMatches(w, r, parts[1:])
	case "upload":
		h.adminUpload(w, r, parts[1:])
	default:
		writeError(w, http.StatusNotFound, "route not found")
	}
}

func (h *Handler) adminChampionships(w http.ResponseWriter, r *http.Request, parts []string) {
	if len(parts) == 0 {
		switch r.Method {
		case http.MethodPost:
			var req struct {
				Name string `json:"name"`
				Type string `json:"type"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}
			item, err := h.service.CreateChampionship(req.Name, req.Type)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "create failed")
				return
			}
			writeJSON(w, http.StatusCreated, item)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	id, err := strconv.Atoi(parts[0])
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if len(parts) > 1 {
		h.adminChampionshipNested(w, r, id, parts[1:])
		return
	}
	switch r.Method {
	case http.MethodPut:
		var req struct {
			Name string `json:"name"`
			Type string `json:"type"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		if err := h.service.UpdateChampionship(id, req.Name, req.Type); err != nil {
			writeError(w, http.StatusInternalServerError, "update failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
	case http.MethodDelete:
		if err := h.service.DeleteChampionship(id); err != nil {
			writeError(w, http.StatusInternalServerError, "delete failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) adminChampionshipNested(w http.ResponseWriter, r *http.Request, championshipID int, parts []string) {
	switch parts[0] {
	case "seasons":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req struct {
			Season string `json:"season"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		if err := h.service.CreateChampionshipSeason(championshipID, req.Season); err == service.ErrInvalidState {
			writeError(w, http.StatusBadRequest, "invalid season")
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, "create season failed")
		} else {
			writeJSON(w, http.StatusCreated, map[string]string{"status": "created"})
		}
	case "groups":
		h.adminChampionshipGroups(w, r, championshipID, parts[1:])
	case "zones":
		h.adminChampionshipZones(w, r, championshipID, parts[1:])
	case "playoff":
		h.adminChampionshipPlayoff(w, r, championshipID)
	default:
		writeError(w, http.StatusNotFound, "route not found")
	}
}

func (h *Handler) adminChampionshipGroups(w http.ResponseWriter, r *http.Request, championshipID int, parts []string) {
	if len(parts) == 0 {
		switch r.Method {
		case http.MethodPost:
			var req struct {
				Season    string `json:"season"`
				GroupName string `json:"groupName"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}
			if err := h.service.CreateChampionshipGroup(championshipID, req.Season, req.GroupName); err != nil {
				writeError(w, http.StatusBadRequest, "create group failed")
				return
			}
			writeJSON(w, http.StatusCreated, map[string]string{"status": "created"})
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	groupName := parts[0]
	if len(parts) == 1 {
		if r.Method != http.MethodDelete {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		season := r.URL.Query().Get("season")
		if err := h.service.DeleteChampionshipGroup(championshipID, season, groupName); err != nil {
			writeError(w, http.StatusInternalServerError, "delete group failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
		return
	}

	if len(parts) == 2 && parts[1] == "teams" {
		var req struct {
			Season string `json:"season"`
			TeamID int    `json:"teamId"`
		}
		if r.Method == http.MethodPost {
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}
			if err := h.service.AddTeamToGroup(championshipID, req.Season, groupName, req.TeamID); err != nil {
				writeError(w, http.StatusBadRequest, "add team failed")
				return
			}
			writeJSON(w, http.StatusCreated, map[string]string{"status": "added"})
			return
		}
		if r.Method == http.MethodDelete {
			season := r.URL.Query().Get("season")
			teamID, _ := strconv.Atoi(r.URL.Query().Get("teamId"))
			if err := h.service.RemoveTeamFromGroup(championshipID, season, groupName, teamID); err != nil {
				writeError(w, http.StatusInternalServerError, "remove team failed")
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"status": "removed"})
			return
		}
	}
	writeError(w, http.StatusNotFound, "route not found")
}

func (h *Handler) adminChampionshipZones(w http.ResponseWriter, r *http.Request, championshipID int, parts []string) {
	if len(parts) == 0 && r.Method == http.MethodPost {
		var req struct {
			Season    string `json:"season"`
			Name      string `json:"name"`
			Color     string `json:"color"`
			Positions string `json:"positions"`
			StartPos  int    `json:"startPos"`
			EndPos    int    `json:"endPos"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		item, err := h.service.CreateZoneRule(championshipID, req.Season, req.Name, req.Color, req.Positions, req.StartPos, req.EndPos)
		if err != nil {
			writeError(w, http.StatusBadRequest, "create zone failed")
			return
		}
		writeJSON(w, http.StatusCreated, item)
		return
	}
	if len(parts) == 1 && r.Method == http.MethodPut {
		id, err := strconv.Atoi(parts[0])
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid zone id")
			return
		}
		var req struct {
			Name      string `json:"name"`
			Color     string `json:"color"`
			Positions string `json:"positions"`
			StartPos  int    `json:"startPos"`
			EndPos    int    `json:"endPos"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		item, err := h.service.UpdateZoneRule(id, req.Name, req.Color, req.Positions, req.StartPos, req.EndPos)
		if err != nil {
			writeError(w, http.StatusBadRequest, "update zone failed")
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(parts) == 1 && r.Method == http.MethodDelete {
		id, err := strconv.Atoi(parts[0])
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid zone id")
			return
		}
		if err := h.service.DeleteZoneRule(id); err != nil {
			writeError(w, http.StatusInternalServerError, "delete zone failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
		return
	}
	writeError(w, http.StatusNotFound, "route not found")
}

func (h *Handler) adminChampionshipPlayoff(w http.ResponseWriter, r *http.Request, championshipID int) {
	switch r.Method {
	case http.MethodPost:
		var req struct {
			Season     string `json:"season"`
			StartRound string `json:"startRound"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		if err := h.service.CreatePlayoffStage(championshipID, req.Season, req.StartRound); err != nil {
			writeError(w, http.StatusBadRequest, "create playoff failed")
			return
		}
		writeJSON(w, http.StatusCreated, map[string]string{"status": "created"})
	case http.MethodDelete:
		season := r.URL.Query().Get("season")
		if err := h.service.DeletePlayoffStage(championshipID, season); err != nil {
			writeError(w, http.StatusInternalServerError, "delete playoff failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) adminTeams(w http.ResponseWriter, r *http.Request, parts []string) {
	if len(parts) == 0 {
		switch r.Method {
		case http.MethodPost:
			var req struct {
				Name      string `json:"name"`
				ShortName string `json:"shortName"`
				TeamType  string `json:"teamType"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}
			item, err := h.service.CreateTeam(req.Name, req.ShortName, req.TeamType)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "create failed")
				return
			}
			writeJSON(w, http.StatusCreated, item)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	id, err := strconv.Atoi(parts[0])
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if len(parts) == 2 && parts[1] == "transfer" {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req struct {
			FromTeamID   *int   `json:"fromTeamId"`
			ToTeamID     int    `json:"toTeamId"`
			Fee          int64  `json:"fee"`
			TransferDate string `json:"transferDate"`
			Season       string `json:"season"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		date, err := parseAdminDate(req.TransferDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid date")
			return
		}
		item, err := h.service.CreateTransfer(id, req.FromTeamID, req.ToTeamID, req.Fee, date, req.Season)
		if err == service.ErrInvalidState {
			writeError(w, http.StatusBadRequest, "invalid transfer")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "transfer failed")
			return
		}
		writeJSON(w, http.StatusCreated, item)
		return
	}
	switch r.Method {
	case http.MethodPut:
		var req struct {
			Name      string `json:"name"`
			ShortName string `json:"shortName"`
			TeamType  string `json:"teamType"`
			CoachName string `json:"coachName"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		if err := h.service.UpdateTeam(id, req.Name, req.ShortName, req.TeamType, req.CoachName); err != nil {
			writeError(w, http.StatusInternalServerError, "update failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
	case http.MethodDelete:
		if err := h.service.DeleteTeam(id); err != nil {
			writeError(w, http.StatusInternalServerError, "delete failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) adminPlayers(w http.ResponseWriter, r *http.Request, parts []string) {
	if len(parts) == 0 {
		switch r.Method {
		case http.MethodPost:
			var req struct {
				FullName    string `json:"fullName"`
				Position    string `json:"position"`
				Nationality string `json:"nationality"`
				BirthDate   string `json:"birthDate"`
				MarketValue int64  `json:"marketValue"`
				TeamID      int    `json:"teamId"`
				Season      string `json:"season"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}
			item, err := h.service.CreatePlayer(req.FullName, req.Position, req.Nationality, req.MarketValue)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "create failed")
				return
			}
			if req.TeamID > 0 && req.Season != "" {
				_ = h.service.AddPlayerToSquad(req.TeamID, item.ID, req.Season)
			}
			writeJSON(w, http.StatusCreated, item)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	id, err := strconv.Atoi(parts[0])
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	switch r.Method {
	case http.MethodPut:
		var req struct {
			FullName    string `json:"fullName"`
			Position    string `json:"position"`
			Nationality string `json:"nationality"`
			BirthDate   string `json:"birthDate"`
			MarketValue int64  `json:"marketValue"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		if err := h.service.UpdatePlayer(id, req.FullName, req.Position, req.Nationality, req.BirthDate, req.MarketValue); err != nil {
			writeError(w, http.StatusInternalServerError, "update failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
	case http.MethodDelete:
		if err := h.service.DeletePlayer(id); err != nil {
			writeError(w, http.StatusInternalServerError, "delete failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) adminMatches(w http.ResponseWriter, r *http.Request, parts []string) {
	if len(parts) == 0 {
		if r.Method == http.MethodPost {
			var req struct {
				ChampionshipID int    `json:"championshipId"`
				Season         string `json:"season"`
				HomeTeamID     int    `json:"homeTeamId"`
				AwayTeamID     int    `json:"awayTeamId"`
				RoundNumber    int    `json:"roundNumber"`
				Date           string `json:"date"`
				Status         string `json:"status"`
				HomeScore      int    `json:"homeScore"`
				AwayScore      int    `json:"awayScore"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}
			date, err := parseAdminDate(req.Date)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid date")
				return
			}
			item, err := h.service.CreateLeagueMatch(req.ChampionshipID, req.Season, req.HomeTeamID, req.AwayTeamID, req.RoundNumber, date)
			switch err {
			case nil:
			case service.ErrRoundLimit:
				writeError(w, http.StatusBadRequest, "round number is above season limit")
				return
			case service.ErrTeamBusyInRound:
				writeError(w, http.StatusConflict, "team already plays in this round")
				return
			case service.ErrTeamNotInSeason:
				writeError(w, http.StatusBadRequest, "team is not in this championship season")
				return
			case service.ErrInvalidState:
				writeError(w, http.StatusBadRequest, "invalid match")
				return
			default:
				writeError(w, http.StatusInternalServerError, "create failed")
				return
			}
			if req.Status == "finished" {
				if err := h.service.UpdateMatchResult(item.ID, req.HomeScore, req.AwayScore, false, false, 0, 0); err != nil {
					writeError(w, http.StatusInternalServerError, "update result failed")
					return
				}
				if err := h.service.UpdateMatchStatus(item.ID, "finished"); err != nil {
					writeError(w, http.StatusInternalServerError, "finish created match failed")
					return
				}
				item.HomeScore = req.HomeScore
				item.AwayScore = req.AwayScore
				item.Status = "finished"
			}
			writeJSON(w, http.StatusCreated, item)
		} else {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	matchID, err := strconv.Atoi(parts[0])
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid match id")
		return
	}

	if len(parts) == 1 {
		if r.Method != http.MethodPut {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req struct {
			HomeScore        int  `json:"homeScore"`
			AwayScore        int  `json:"awayScore"`
			WentExtraTime    bool `json:"wentExtraTime"`
			WentPenalties    bool `json:"wentPenalties"`
			HomePenaltyScore int  `json:"homePenaltyScore"`
			AwayPenaltyScore int  `json:"awayPenaltyScore"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		if err := h.service.UpdateMatchResult(matchID, req.HomeScore, req.AwayScore, req.WentExtraTime, req.WentPenalties, req.HomePenaltyScore, req.AwayPenaltyScore); err == service.ErrInvalidState {
			writeError(w, http.StatusBadRequest, "invalid result")
			return
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, "update failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
		return
	}

	action := parts[1]
	switch action {
	case "schedule":
		if r.Method != http.MethodPut {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req struct {
			Date string `json:"date"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		date, err := parseAdminDate(req.Date)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid date")
			return
		}
		if err := h.service.UpdateMatchSchedule(matchID, date); err == service.ErrInvalidState {
			writeError(w, http.StatusBadRequest, "invalid date")
			return
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, "schedule update failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
	case "teams":
		if r.Method != http.MethodPut {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req struct {
			HomeTeamID *int `json:"homeTeamId"`
			AwayTeamID *int `json:"awayTeamId"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		if err := h.service.UpdateMatchTeams(matchID, req.HomeTeamID, req.AwayTeamID); err != nil {
			writeError(w, http.StatusInternalServerError, "update teams failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
	case "lineup":
		if r.Method != http.MethodPut {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req struct {
			TeamID   int   `json:"teamId"`
			Starters []int `json:"starters"`
			Bench    []int `json:"bench"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		if err := h.service.UpdateMatchLineup(matchID, req.TeamID, req.Starters, req.Bench); err == service.ErrInvalidState {
			writeError(w, http.StatusBadRequest, "invalid lineup")
			return
		} else if err == service.ErrNotFound {
			writeError(w, http.StatusNotFound, "match not found")
			return
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, "lineup update failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
	case "start":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if err := h.service.StartMatch(matchID); err == service.ErrInvalidState {
			writeError(w, http.StatusConflict, "invalid match state")
			return
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, "start failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "live"})
	case "break":
		if len(parts) < 3 {
			writeError(w, http.StatusNotFound, "route not found")
			return
		}
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		switch parts[2] {
		case "start":
			if err := h.service.StartBreak(matchID); err == service.ErrInvalidState {
				writeError(w, http.StatusConflict, "invalid match state")
				return
			} else if err != nil {
				writeError(w, http.StatusInternalServerError, "break start failed")
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"status": "break"})
		case "end":
			if err := h.service.EndBreak(matchID); err == service.ErrInvalidState {
				writeError(w, http.StatusConflict, "invalid match state")
				return
			} else if err != nil {
				writeError(w, http.StatusInternalServerError, "break end failed")
				return
			}
			writeJSON(w, http.StatusOK, map[string]string{"status": "second_half"})
		default:
			writeError(w, http.StatusNotFound, "route not found")
		}
	case "finish":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if err := h.service.FinishMatch(matchID); err == service.ErrInvalidState {
			writeError(w, http.StatusConflict, "invalid match state")
			return
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, "finish failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "finished"})
	case "events":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var req struct {
			EventType       string `json:"eventType"`
			TeamID          int    `json:"teamId"`
			PlayerID        *int   `json:"playerId"`
			RelatedPlayerID *int   `json:"relatedPlayerId"`
			MatchMinute     *int   `json:"matchMinute"`
			ExtraMinute     *int   `json:"extraMinute"`
			MatchSecond     *int   `json:"matchSecond"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		event, err := h.service.AddMatchEvent(matchID, req.EventType, req.TeamID, req.PlayerID, req.RelatedPlayerID, req.MatchMinute, req.ExtraMinute, req.MatchSecond)
		if err == service.ErrInvalidState {
			writeError(w, http.StatusConflict, "invalid match state")
			return
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, "event failed")
			return
		}
		writeJSON(w, http.StatusCreated, event)
	default:
		writeError(w, http.StatusNotFound, "route not found")
	}
}

func parseAdminDate(value string) (time.Time, error) {
	for _, layout := range []string{"2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02"} {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed, nil
		}
	}
	return time.Parse("2006-01-02", value)
}

func (h *Handler) adminUpload(w http.ResponseWriter, r *http.Request, parts []string) {
	if r.Method != http.MethodPost || len(parts) < 2 {
		writeError(w, http.StatusBadRequest, "invalid upload route")
		return
	}
	if h.storage == nil {
		writeError(w, http.StatusInternalServerError, "storage unavailable")
		return
	}

	category := parts[0]
	id, err := strconv.Atoi(parts[1])
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := r.ParseMultipartForm(8 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart form")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file required")
		return
	}
	defer file.Close()

	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	contentType := storage.DetectContentType(header.Filename, buf[:n])
	if !storage.IsAllowedImage(contentType) {
		writeError(w, http.StatusBadRequest, "only images allowed")
		return
	}
	reader := io.MultiReader(bytes.NewReader(buf[:n]), file)

	url, err := h.storage.Save(category, id, reader, header.Filename)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "upload failed")
		return
	}

	switch category {
	case "teams":
		err = h.service.UpdateTeamLogo(id, url)
	case "players":
		err = h.service.UpdatePlayerPhoto(id, url)
	case "championships":
		err = h.service.UpdateChampionshipLogo(id, url)
	default:
		writeError(w, http.StatusBadRequest, "unknown category")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "update entity failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}

func (h *Handler) MatchLive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/matches/")
	path = strings.Trim(path, "/")
	if !strings.HasSuffix(path, "live") {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}
	idPart := strings.TrimSuffix(path, "live")
	idPart = strings.TrimSuffix(idPart, "/")
	matchID, err := strconv.Atoi(idPart)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid match id")
		return
	}
	state, err := h.service.GetMatchLive(matchID)
	if err == service.ErrNotFound {
		writeError(w, http.StatusNotFound, "match not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load live state")
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (h *Handler) TeamRoutes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/teams/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}

	teamID, err := strconv.Atoi(parts[0])
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid team id")
		return
	}

	team, ok, err := h.service.GetTeamByID(teamID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load team")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "team not found")
		return
	}

	if len(parts) == 1 {
		writeJSON(w, http.StatusOK, team)
		return
	}

	switch parts[1] {
	case "seasons":
		items, err := h.service.ListTeamSeasons(teamID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load seasons")
			return
		}
		writeJSON(w, http.StatusOK, items)
	case "squad":
		items, err := h.service.ListTeamSquad(teamID, r.URL.Query().Get("season"))
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load squad")
			return
		}
		writeJSON(w, http.StatusOK, items)
	case "transfers":
		items, err := h.service.ListTeamTransfers(teamID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load transfers")
			return
		}
		total := int64(0)
		for _, t := range items {
			if t.ToTeamID == teamID {
				total += t.Fee
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"transfers": items, "totalSpent": total})
	case "stats":
		items, err := h.service.ListTeamCompetitionStats(teamID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load team stats")
			return
		}
		writeJSON(w, http.StatusOK, items)
	case "championships":
		items, err := h.service.ListTeamChampionships(teamID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load team championships")
			return
		}
		writeJSON(w, http.StatusOK, items)
	case "matches":
		items, err := h.service.ListTeamMatchLog(teamID, 20)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load team matches")
			return
		}
		writeJSON(w, http.StatusOK, items)
	default:
		writeError(w, http.StatusNotFound, "route not found")
	}
}

func (h *Handler) PlayerByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/players/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) != 1 {
		h.PlayerRoutes(w, r)
		return
	}
	playerID, err := strconv.Atoi(parts[0])
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid player id")
		return
	}
	player, ok, err := h.service.GetPlayerByID(playerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load player")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "player not found")
		return
	}
	writeJSON(w, http.StatusOK, player)
}

func pathID(r *http.Request, prefix string) (int, error) {
	path := strings.TrimPrefix(r.URL.Path, prefix)
	path = strings.TrimSuffix(path, "/")
	if idx := strings.Index(path, "/"); idx >= 0 {
		path = path[:idx]
	}
	return strconv.Atoi(path)
}
