// Package api serves the v2 JSON API, the OIDC callback routes and the
// embedded SPA.
package api

import (
	"context"
	"database/sql"
	"io/fs"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/grubdrops/grubdrops/internal/auth/oidc"
	"github.com/grubdrops/grubdrops/internal/authcheck"
	"github.com/grubdrops/grubdrops/internal/collect"
	"github.com/grubdrops/grubdrops/internal/discover"
	mlog "github.com/grubdrops/grubdrops/internal/log"
	"github.com/grubdrops/grubdrops/internal/platform"
	"github.com/grubdrops/grubdrops/internal/store"
	"github.com/grubdrops/grubdrops/internal/store/gen"
	"github.com/grubdrops/grubdrops/internal/update"
)

// Deps holds everything the API needs. Session, DB and Q are required for the
// auth routes; OIDC and SPA may be nil (SSO off, no SPA served).
type Deps struct {
	DB            *sql.DB
	Q             *gen.Queries
	Session       *scs.SessionManager
	OIDC          *oidc.Provider
	SecureCookies bool
	Version       string
	SPA           fs.FS
	Hub           *Hub

	// Overview and runners.
	Pool         RunnerPool
	Minutes      *store.WatchMinutes
	Claims       *store.ClaimLog
	Scans        *store.AccountScans
	Zone         func() *time.Location               // nil = time.Local
	Now          func() time.Time                    // nil = time.Now
	UpdateStatus func(current string) (bool, string) // nil = no update known

	// Steam integration (optional).
	SteamAPIKey      string
	SteamCallbackURL string

	// Games.
	Chosen *store.ChosenGames
	// Lists holds the named game lists and each account's list and skips;
	// nil serves 503.
	Lists        *store.GameLists
	Board        *collect.Board
	GamesChanged func()        // nil-safe; must return at once, the reload runs in the background
	GamesSettle  time.Duration // how long after a save GamesChanged's reload waits; reported to the UI
	// ListChanged reloads the given accounts after a named list's games
	// changed or the list was deleted. Nil-safe; must return at once.
	ListChanged func(accountIDs []string)
	// LookupCategory turns a pasted category link's slug into the game's
	// name; nil rejects links.
	LookupCategory func(ctx context.Context, platform, slug string) (name string, ok bool, err error)

	// Discover lists every current campaign; nil serves 503.
	Discover *discover.Service

	// Force watch. ForceWatch nil serves 503. ForceLive reads the live
	// cache without blocking: nil result = not checked yet; nil func = all
	// unknown.
	ForceWatch   *store.ForceWatch
	ForceLive    func(platform, login string) *bool
	ForceChanged func() // nil-safe; must return at once, the reload runs in the background

	// Points: cached channel-points balances. Points nil serves 503.
	// PointsEvery is the refresh interval reported to the UI; 0 = the
	// points package default. PointsRefresh starts a read of every balance
	// without blocking, or reports false and the cooldown left; nil serves
	// 503.
	Points        *store.PointsBalances
	PointsEvery   time.Duration
	PointsRefresh func() (bool, time.Duration)

	// RewardCodes: Twitch reward codes, decrypted for the admin. Nil serves 503.
	RewardCodes *store.RewardCodes

	// NeedsLink: completed drops refused for a missing game account link.
	// Nil serves 503.
	NeedsLink *store.NeedsLinkDrops
	// Feed: the in-app notification feed behind the bell. Nil serves 503.
	Feed *store.NotificationFeed

	// Accounts and logins.
	Sessions  *store.SessionStore
	Registry  *platform.Registry
	RootCtx   context.Context
	Registrar KickChannelRegistrar
	// AccountChanged rebuilds the account's runner: create, pause or
	// resume, login, game list or skips, Restart. Nil-safe.
	AccountChanged func(id string)
	// AccountSettingsChanged applies a saved skip sleep or points mode to
	// the running runner without a rebuild. Nil-safe.
	AccountSettingsChanged func(id string)
	AccountRemoved         func(id string)       // nil-safe
	AccountRenamed         func(id, name string) // nil-safe; must not block
	// CheckLogin runs one account's auth probe now; nil serves 503.
	CheckLogin func(ctx context.Context, id string) (authcheck.Result, error)

	// Settings and notifications.
	Settings        *store.Settings
	Notifier        Notifier
	WebhookFallback string // env webhook used when none is stored
	// Env Telegram defaults, each used when its stored value is empty.
	TelegramTokenFallback string
	TelegramChatFallback  string
	OnSettingsUpdate      func()            // nil-safe
	SetZone               func(name string) // nil-safe
	// ShareCatalogReady reports an enabled Android Twitch login to share
	// from and an enabled TV one to share with. nil = not ready.
	ShareCatalogReady func(ctx context.Context) bool

	// Health and updates.
	Ring         *mlog.Ring
	StartTime    time.Time
	Commit       string
	KickSidecars func() []string
	RunCanary    func(context.Context) error
	Update       *update.Checker
}

type server struct {
	d      Deps
	bypass bypass
	// api is the /api sub-router (CSRF applied). Public routes register on it
	// directly; admin-only routes register on protected.
	api       chi.Router
	protected chi.Router
	// canaryRunning is set while a run-now canary is in flight.
	canaryRunning atomic.Bool
	// canaryRerun asks for one more canary run once the one in flight ends.
	canaryRerun atomic.Bool
	// twitch holds the in-flight Twitch device logins, account ID -> *twitchFlow.
	twitch sync.Map
	// scan is POST /api/scan's cooldown.
	scan scanGate
}

func newServer(d Deps) *server {
	s := &server{d: d, bypass: readBypass()}
	s.api = chi.NewRouter()
	s.api.Use(CSRF(d.SecureCookies))
	s.api.NotFound(func(w http.ResponseWriter, _ *http.Request) { writeErr(w, http.StatusNotFound, "not_found") })
	s.api.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) { writeErr(w, http.StatusMethodNotAllowed, "bad_request") })
	s.routesAuth(s.api)
	s.protected = s.api.Group(func(r chi.Router) { r.Use(requireAdmin(d.Session, s.bypass)) })
	return s
}

// handler assembles the full router. Later tasks add resources through
// routesX methods called on s.protected here.
func (s *server) handler() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

	r.Group(func(r chi.Router) {
		r.Use(s.d.Session.LoadAndSave)
		r.Route("/auth/oidc", s.routesOIDC)
		r.Route("/auth/steam", s.routesSteam)
		r.Mount("/api", s.api)
	})

	// Drops, then Rewards, became Inventory; keep old bookmarks working.
	toInventory := func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/inventory", http.StatusMovedPermanently)
	}
	r.Get("/rewards", toInventory)
	r.Get("/drops", toInventory)
	r.Get("/steam", s.steamPage)

	r.NotFound(s.spa())
	return r
}

// NewRouter builds the HTTP handler: /healthz, /auth/oidc/*, /api/* and the
// SPA fallback.
func NewRouter(d Deps) http.Handler {
	s := newServer(d)
	s.routesProtected(s.protected)
	return s.handler()
}

// routesProtected registers every admin-only resource. Add one line per
// resource: s.routesX(r).
func (s *server) routesProtected(r chi.Router) {
	s.routesEvents(r)
	s.routesOverview(r)
	s.routesGames(r)
	s.routesLists(r)
	s.routesScan(r)
	s.routesForceWatch(r)
	s.routesPoints(r)
	s.routesRewards(r)
	s.routesNeedsLink(r)
	s.routesNotifications(r)
	s.routesCampaigns(r)
	s.routesSteamAPI(r)
	s.routesDiscover(r)
	s.routesClaims(r)
	s.routesAccounts(r)
	s.routesSettings(r)
	s.routesHealth(r)
	s.routesAdmin(r)
}

// notBuiltHTML is served with 503 when the embedded SPA has no index.html.
const notBuiltHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>GrubDrops</title>
<style>body{font-family:system-ui,sans-serif;margin:3rem auto;max-width:36rem;padding:0 1rem}</style>
</head>
<body>
<h1>GrubDrops</h1>
<p>UI not built, run <code>npm --prefix web run build</code></p>
</body>
</html>
`

// spa serves the embedded SPA, falling back to index.html for unknown paths.
// Paths under /api/ and /auth/ get a JSON 404 instead, and missing files under
// /_app/ get a plain 404. index.html is never cached; hashed assets are
// immutable. Without an index.html it serves notBuiltHTML with 503.
func (s *server) spa() http.HandlerFunc {
	var files http.Handler
	if s.d.SPA != nil {
		files = http.FileServerFS(s.d.SPA)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if strings.HasPrefix(p, "/api/") || p == "/api" || strings.HasPrefix(p, "/auth/") {
			writeErr(w, http.StatusNotFound, "not_found")
			return
		}
		if files == nil {
			http.NotFound(w, r)
			return
		}
		if _, err := fs.Stat(s.d.SPA, "index.html"); err != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(notBuiltHTML))
			return
		}
		clean := strings.TrimPrefix(p, "/")
		if clean != "" {
			if st, err := fs.Stat(s.d.SPA, clean); err == nil && !st.IsDir() {
				if strings.HasPrefix(p, "/_app/immutable/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else {
					w.Header().Set("Cache-Control", "no-cache")
				}
				files.ServeHTTP(w, r)
				return
			}
		}
		if strings.HasPrefix(p, "/_app/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/"
		files.ServeHTTP(w, r2)
	}
}

// steamPage serves a minimal Steam library/drops page.
// steamPage serves a minimal Steam library/drops page.
func (s *server) steamPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	html := `<!doctype html>
<html lang="es"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Steam Drops · GrubDrops</title>
<style>body{font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;margin:0;background:#0f0f11;color:#eee}a{color:#66b2ff}.container{max-width:700px;margin:40px auto;padding:0 20px}.card{background:#1a1a1e;border:1px solid #333;border-radius:12px;padding:24px;margin:20px 0}.btn{background:#1b2838;border:1px solid #2a475e;color:#fff;padding:10px 18px;border-radius:6px;cursor:pointer;font-weight:600}.btn:hover{border-color:#3a6b8c}.btn:disabled{opacity:.5;cursor:not-allowed}.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(200px,1fr));gap:12px}.game{background:#111;border:1px solid #222;border-radius:8px;padding:10px}.game h3{margin:0 0 6px;font-size:14px}.game p{margin:0;color:#888;font-size:12px}.row{display:flex;justify-content:space-between;align-items:center;margin-top:10px}.badge{background:#2a475e;color:#fff;padding:2px 8px;border-radius:4px;font-size:11px}.hidden{display:none}.err{color:#ff6b6b;margin:10px 0}.ok{color:#6bff8b;margin:10px 0}</style></head>
<body><div class="container"><h1>Steam Drops</h1><div id="status" class="hidden"></div>
<div class="card"><h2>Vincular cuenta de Steam</h2><p>Inicia sesión con Steam para ver tu biblioteca y los juegos con Drops activos.</p><button class="btn" id="btnLogin">Conectar Steam</button></div>
<div class="card" id="cardLibrary" style="display:none"><h2>Tu biblioteca <span id="steamId" class="badge"></span></h2><div id="dropsList" class="grid"></div><div class="row"><strong id="dropsCount">0 juegos con Drops</strong><button class="btn" id="btnAddAll">Añadir todos a minería</button></div></div></div>
<script>async function load(){const res=await fetch('/api/steam/library');const data=await res.json();const status=document.getElementById('status');const card=document.getElementById('cardLibrary');const login=document.getElementById('btnLogin');if(!data.linked){status.className='hidden';card.style.display='none';login.style.display='inline-block';return}document.getElementById('steamId').textContent=data.steam_id64;login.style.display='none';card.style.display='block';const grid=document.getElementById('dropsList');grid.innerHTML='';const dres=await fetch('/api/steam/drops');const drops=await dres.json();const games=drops.games||[];document.getElementById('dropsCount').textContent=games.length+' juegos con Drops';for(const g of games){const el=document.createElement('div');el.className='game';el.dataset.appid=g.app_id;el.dataset.name=g.name;el.innerHTML='<h3>'+g.name+'</h3><p>AppID: '+g.app_id+'</p><div class="row"><span class="badge">Drops activos</span><button class="btn" onclick="addGame(this.parentElement.parentElement.dataset.appid,this.parentElement.parentElement.dataset.name)">Añadir</button></div>';grid.appendChild(el)}}async function addGame(appId,name){const res=await fetch('/api/steam/add/'+appId,{method:'POST'});const data=await res.json();const status=document.getElementById('status');status.className=data.added?'ok':'err';status.textContent=data.added?('Añadido: '+name):(data.error||'Error');setTimeout(()=>{status.className='hidden'},3000)}document.getElementById('btnLogin').onclick=()=>location.href='/auth/steam/login';document.getElementById('btnAddAll').onclick=async()=>{const res=await fetch('/api/steam/drops');const data=await res.json();for(const g of data.games||[]){await addGame(g.app_id,g.name)}};load();</script></body></html>`
	w.Write([]byte(html))
}
