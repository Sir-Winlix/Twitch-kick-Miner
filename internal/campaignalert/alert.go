// Package campaignalert notifies once about each new drop campaign for a
// game the user mines, after the Discover catalog fetches.
package campaignalert

import (
	"context"
	"log/slog"
	"strings"
	"sync"

	"github.com/grubdrops/grubdrops/internal/discover"
	"github.com/grubdrops/grubdrops/internal/gameslug"
	"github.com/grubdrops/grubdrops/internal/notify"
	"github.com/grubdrops/grubdrops/internal/platform"
	"github.com/grubdrops/grubdrops/internal/store"
)

// Games lists the games the user mines.
type Games interface {
	InUse(context.Context) ([]store.ChosenGame, error)
}

// Monitor remembers the campaigns it has seen and sends one EventCampaign for
// each new campaign whose game is in the user's lists or chosen games.
type Monitor struct {
	Notifier notify.Notifier
	Games    Games
	// Enabled reports whether the new campaign switch is on. Nil means on.
	Enabled func(context.Context) (bool, error)
	Logger  *slog.Logger

	mu      sync.Mutex
	seen    map[string]bool
	started bool
}

func New(n notify.Notifier, games Games, enabled func(context.Context) (bool, error), logger *slog.Logger) *Monitor {
	return &Monitor{Notifier: n, Games: games, Enabled: enabled, Logger: logger}
}

func campaignKey(c platform.Campaign) string { return c.Platform + "\x00" + c.ID }

// Observe compares snap with the previous one. The first call records the
// catalog as the baseline and sends nothing.
func (m *Monitor) Observe(ctx context.Context, snap discover.Snapshot) {
	current := make(map[string]platform.Campaign)
	for _, res := range snap.Results {
		for _, c := range res.Campaigns {
			current[campaignKey(c)] = c
		}
	}

	m.mu.Lock()
	if !m.started {
		m.started = true
		m.seen = make(map[string]bool, len(current))
		for k := range current {
			m.seen[k] = true
		}
		m.mu.Unlock()
		return
	}
	var fresh []platform.Campaign
	for k, c := range current {
		if !m.seen[k] {
			fresh = append(fresh, c)
		}
	}
	next := make(map[string]bool, len(current))
	for k := range current {
		next[k] = true
	}
	m.seen = next
	m.mu.Unlock()

	if len(fresh) == 0 || m.Notifier == nil {
		return
	}
	if m.Enabled != nil {
		on, err := m.Enabled(ctx)
		if err != nil {
			m.logger().Warn("campaign alert: read setting failed", "kind", "error", "err", err)
			return
		}
		if !on {
			return
		}
	}
	if m.Games == nil {
		return
	}
	games, err := m.Games.InUse(ctx)
	if err != nil {
		m.logger().Warn("campaign alert: list games failed", "kind", "error", "err", err)
		return
	}
	match := newGameMatcher(games)
	for _, c := range fresh {
		if !match.wants(c) {
			continue
		}
		if err := m.Notifier.Notify(ctx, notify.EventCampaign, CampaignFields(c)); err != nil {
			m.logger().Warn("campaign alert: notify failed", "kind", "error", "platform", c.Platform, "campaign", c.Name, "err", err)
		}
	}
}

func (m *Monitor) logger() *slog.Logger {
	if m.Logger != nil {
		return m.Logger
	}
	return slog.Default()
}

// CampaignFields are the notify fields for a campaign event.
func CampaignFields(c platform.Campaign) map[string]any {
	f := map[string]any{
		"platform": c.Platform,
		"game":     c.Game,
		"campaign": c.Name,
	}
	if !c.EndsAt.IsZero() {
		f["ends"] = c.EndsAt.UTC().Format("2006-01-02")
	}
	return f
}

type gameMatcher map[string]bool

func newGameMatcher(games []store.ChosenGame) gameMatcher {
	m := gameMatcher{}
	for _, g := range games {
		for _, s := range []string{g.Slug, gameslug.Slug(g.Name), gameslug.Slug(g.TwitchName)} {
			if s != "" {
				m["slug:"+s] = true
			}
		}
		if g.TwitchGameID != "" {
			m["id:"+g.TwitchGameID] = true
		}
		for _, n := range []string{g.Name, g.TwitchName} {
			if n != "" {
				m["name:"+strings.ToLower(n)] = true
			}
		}
	}
	return m
}

func (m gameMatcher) wants(c platform.Campaign) bool {
	if c.GameID != "" && m["id:"+c.GameID] {
		return true
	}
	if slug := gameslug.Slug(c.Game); slug != "" && m["slug:"+slug] {
		return true
	}
	return c.Game != "" && m["name:"+strings.ToLower(c.Game)]
}
