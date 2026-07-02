package httpapi

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"strings"

	"footballscore/internal/auth"
)

//go:embed web/*
var webFS embed.FS

type RouterDeps struct {
	Handler *Handler
	Auth    *auth.Service
	Uploads http.Handler
}

func NewRouter(deps RouterDeps) http.Handler {
	mux := http.NewServeMux()
	h := deps.Handler

	mux.HandleFunc("/health", h.Health)
	mux.HandleFunc("/swagger", SwaggerUI)
	mux.HandleFunc("/swagger/", SwaggerUI)
	mux.HandleFunc("/openapi.yaml", OpenAPISpec)

	mux.HandleFunc("/championships", h.Championships)
	mux.HandleFunc("/championships/", h.ChampionshipRoutes)
	mux.HandleFunc("/matches", h.Matches)
	mux.HandleFunc("/matches/", h.MatchByID)
	mux.HandleFunc("/teams", h.Teams)
	mux.HandleFunc("/teams/", h.TeamRoutes)
	mux.HandleFunc("/players", h.Players)
	mux.HandleFunc("/players/", h.PlayerByID)

	mux.HandleFunc("/api/auth/register", h.Register)
	mux.HandleFunc("/api/auth/login", h.Login)
	mux.Handle("/api/auth/me", auth.Middleware(deps.Auth)(http.HandlerFunc(h.Me)))

	mux.Handle("/api/subscriptions", auth.Middleware(deps.Auth)(http.HandlerFunc(h.Subscriptions)))
	mux.Handle("/api/subscriptions/teams/", auth.Middleware(deps.Auth)(http.HandlerFunc(h.SubscribeTeam)))
	mux.Handle("/api/subscriptions/players/", auth.Middleware(deps.Auth)(http.HandlerFunc(h.SubscribePlayer)))

	mux.Handle("/api/admin/", auth.Middleware(deps.Auth)(auth.AdminMiddleware(http.HandlerFunc(h.AdminRoutes))))

	mux.HandleFunc("/api/matches/", h.MatchLive)

	if deps.Uploads != nil {
		mux.Handle("/uploads/", deps.Uploads)
	}

	webRoot, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Printf("web fs unavailable: %v", err)
	} else {
		fileServer := http.FileServer(http.FS(webRoot))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/uploads/") {
				http.NotFound(w, r)
				return
			}
			path := strings.TrimPrefix(r.URL.Path, "/")
			if path == "" {
				path = "index.html"
			}
			if _, err := webRoot.Open(path); err != nil {
				r.URL.Path = "/"
				fileServer.ServeHTTP(w, r)
				return
			}
			fileServer.ServeHTTP(w, r)
		})
	}

	return withCORS(loggingMiddleware(mux))
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
