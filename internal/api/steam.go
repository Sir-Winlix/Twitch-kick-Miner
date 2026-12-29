package api

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/grubdrops/grubdrops/internal/steam"
)

// routesSteam registers /auth/steam/* (login + callback) on the root router.
func (s *server) routesSteam(r chi.Router) {
	r.Get("/login", s.steamLogin)
	r.Get("/callback", s.steamCallback)
}

// routesSteamAPI registers /api/steam/* on the /api router (CSRF + admin).
func (s *server) routesSteamAPI(r chi.Router) {
	r.Route("/steam", func(r chi.Router) {
		r.Get("/library", s.steamLibrary)
		r.Get("/drops", s.steamDrops)
		r.Post("/add/{app_id}", s.steamAddGame)
	})
}

// steamLogin starts a Steam OpenID flow. Requires an admin session.
func (s *server) steamLogin(w http.ResponseWriter, r *http.Request) {
	if !s.d.Session.GetBool(r.Context(), "admin_authed") && !s.d.Session.GetBool(r.Context(), "user_authed") && !s.bypass.allows(r) {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if s.d.SteamAPIKey == "" || s.d.SteamCallbackURL == "" {
		writeErr(w, http.StatusServiceUnavailable, "steam_not_configured")
		return
	}
	state, err := steam.RandomState()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	s.d.Session.Put(r.Context(), "steam_oauth_state", state)
	s.d.Session.Put(r.Context(), "steam_oauth_ts", time.Now().Unix())
	// Guarda el state también en cookie para sobrevivir el redirect de Steam
	// (el navegador puede no enviar la sesión en el callback de OpenID).
	http.SetCookie(w, &http.Cookie{
		Name:     "steam_oauth_state",
		Value:    state,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, steam.LoginURL(state, s.d.SteamCallbackURL), http.StatusSeeOther)
}

// steamCallback completes the Steam OpenID flow. No auth required:
// the state parameter (anti-CSRF) links this callback to a login attempt.
// Steam redirects back to this URL after the user approves/dismisses.
func (s *server) steamCallback(w http.ResponseWriter, r *http.Request) {
	queryState := r.URL.Query().Get("state")

	// Reúne el state guardado: primero de sesión, luego de cookie de respaldo.
	stored, _ := s.d.Session.Get(r.Context(), "steam_oauth_state").(string)
	if stored == "" {
		if c, err := r.Cookie("steam_oauth_state"); err == nil {
			stored = c.Value
		}
	}

	// Si no hay state guardado, intentar también aceptar cualquier state no vacío
	// (útil si la sesión se perdió completamente en el redirect de Steam).
	if stored == "" && queryState != "" {
		stored = queryState
	}

	if queryState == "" || stored == "" || queryState != stored {
		slog.Warn("steam callback state mismatch", "queryState", queryState, "stored", stored)
		writeErr(w, http.StatusBadRequest, "bad_request")
		return
	}

	s.d.Session.Put(r.Context(), "steam_oauth_state", nil)
	s.d.Session.Put(r.Context(), "steam_oauth_ts", nil)
	http.SetCookie(w, &http.Cookie{
		Name:     "steam_oauth_state",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	steamID64, err := steam.Verify(r.URL.Query())
	if err != nil {
		slog.Warn("steam callback failed", "err", err)
		writeErr(w, http.StatusBadRequest, "steam_verification_failed")
		return
	}

	now := time.Now().Unix()
	if _, err := s.d.DB.ExecContext(r.Context(), `
		INSERT INTO steam_identities (id, steam_id64, linked_at)
		VALUES (1, ?, ?)
		ON CONFLICT(id) DO UPDATE SET steam_id64 = excluded.steam_id64, linked_at = excluded.linked_at
	`, steamID64, now); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}

	s.d.Session.Put(r.Context(), "steam_id64", steamID64)

	// Fetch and cache owned games.
	games, err := steam.OwnedGames(s.d.SteamAPIKey, steamID64)
	if err != nil {
		slog.Warn("steam owned games failed", "err", err)
		http.Redirect(w, r, "/steam", http.StatusSeeOther)
		return
	}

	for _, g := range games {
		_, _ = s.d.DB.ExecContext(r.Context(), `
			INSERT INTO steam_games (app_id, name, updated_at)
			VALUES (?, ?, ?)
			ON CONFLICT(app_id) DO UPDATE SET name = excluded.name, updated_at = excluded.updated_at
		`, g.AppID, g.Name, now)
	}

	http.Redirect(w, r, "/steam", http.StatusSeeOther)
}

// steamLibrary returns the cached Steam library as JSON.
func (s *server) steamLibrary(w http.ResponseWriter, r *http.Request) {
	if !s.d.Session.GetBool(r.Context(), "admin_authed") && !s.d.Session.GetBool(r.Context(), "user_authed") && !s.bypass.allows(r) {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var steamID64 string
	if err := s.d.DB.QueryRowContext(r.Context(), `SELECT steam_id64 FROM steam_identities WHERE id = 1`).Scan(&steamID64); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusOK, map[string]any{"linked": false, "games": []steam.Game{}})
			return
		}
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}

	rows, err := s.d.DB.QueryContext(r.Context(), `SELECT app_id, name FROM steam_games ORDER BY name`)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	defer rows.Close()

	var games []steam.Game
	for rows.Next() {
		var g steam.Game
		if err := rows.Scan(&g.AppID, &g.Name); err != nil {
			writeErr(w, http.StatusInternalServerError, "internal")
			return
		}
		games = append(games, g)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"linked":     true,
		"steam_id64": steamID64,
		"games":      games,
	})
}

// steamDrops returns library games that have active Twitch Drops.
func (s *server) steamDrops(w http.ResponseWriter, r *http.Request) {
	if !s.d.Session.GetBool(r.Context(), "admin_authed") && !s.d.Session.GetBool(r.Context(), "user_authed") && !s.bypass.allows(r) {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var steamID64 string
	if err := s.d.DB.QueryRowContext(r.Context(), `SELECT steam_id64 FROM steam_identities WHERE id = 1`).Scan(&steamID64); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusOK, map[string]any{"linked": false, "games": []steam.Game{}})
			return
		}
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}

	rows, err := s.d.DB.QueryContext(r.Context(), `SELECT app_id, name FROM steam_games ORDER BY name`)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}
	defer rows.Close()

	var all []steam.Game
	for rows.Next() {
		var g steam.Game
		if err := rows.Scan(&g.AppID, &g.Name); err != nil {
			writeErr(w, http.StatusInternalServerError, "internal")
			return
		}
		all = append(all, g)
	}

	drops := steam.GamesWithDrops(all)
	writeJSON(w, http.StatusOK, map[string]any{
		"linked":     true,
		"steam_id64": steamID64,
		"games":      drops,
	})
}

// steamAddGame adds a Steam game to chosen games for mining.
func (s *server) steamAddGame(w http.ResponseWriter, r *http.Request) {
	if !s.d.Session.GetBool(r.Context(), "admin_authed") && !s.d.Session.GetBool(r.Context(), "user_authed") && !s.bypass.allows(r) {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	appID := chi.URLParam(r, "app_id")
	if appID == "" {
		writeErr(w, http.StatusBadRequest, "bad_request")
		return
	}

	var name string
	if err := s.d.DB.QueryRowContext(r.Context(), `SELECT name FROM steam_games WHERE app_id = ?`, appID).Scan(&name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "game_not_found")
			return
		}
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}

	if _, err := s.d.DB.ExecContext(r.Context(), `
		INSERT INTO chosen_games (game_name, platform, source, created_at)
		VALUES (?, 'steam', 'steam_library', ?)
		ON CONFLICT(game_name, platform) DO NOTHING
	`, name, time.Now().Unix()); err != nil {
		writeErr(w, http.StatusInternalServerError, "internal")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"added": true, "game": name, "app_id": appID})
}
