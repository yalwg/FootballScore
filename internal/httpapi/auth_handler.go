package httpapi

import (
	"encoding/json"
	"net/http"

	"footballscore/internal/auth"
	"footballscore/internal/service"
)

type AuthHandler struct {
	service *service.FootballService
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.service.Register(req.Email, req.Password)
	if err == service.ErrEmailTaken {
		writeError(w, http.StatusConflict, "email already registered")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "registration failed")
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.service.Login(req.Email, req.Password)
	if err == service.ErrInvalidCredentials {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "login failed")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authorization required")
		return
	}
	user, err := h.service.Me(claims.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load profile")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h *Handler) Subscriptions(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authorization required")
		return
	}
	switch r.Method {
	case http.MethodGet:
		teams, err := h.service.ListUserTeamSubscriptions(claims.UserID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load subscriptions")
			return
		}
		players, err := h.service.ListUserPlayerSubscriptions(claims.UserID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load subscriptions")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"teams": teams, "players": players})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) SubscribeTeam(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authorization required")
		return
	}
	teamID, err := pathID(r, "/api/subscriptions/teams/")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid team id")
		return
	}
	if r.Method == http.MethodPost {
		if err := h.service.SubscribeTeam(claims.UserID, teamID); err != nil {
			writeError(w, http.StatusInternalServerError, "subscription failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "subscribed"})
		return
	}
	if err := h.service.UnsubscribeTeam(claims.UserID, teamID); err != nil {
		writeError(w, http.StatusInternalServerError, "unsubscribe failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "unsubscribed"})
}

func (h *Handler) SubscribePlayer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authorization required")
		return
	}
	playerID, err := pathID(r, "/api/subscriptions/players/")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid player id")
		return
	}
	if r.Method == http.MethodPost {
		if err := h.service.SubscribePlayer(claims.UserID, playerID); err != nil {
			writeError(w, http.StatusInternalServerError, "subscription failed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "subscribed"})
		return
	}
	if err := h.service.UnsubscribePlayer(claims.UserID, playerID); err != nil {
		writeError(w, http.StatusInternalServerError, "unsubscribe failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "unsubscribed"})
}
