package campaignalert

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/grubdrops/grubdrops/internal/discover"
	"github.com/grubdrops/grubdrops/internal/notify"
	"github.com/grubdrops/grubdrops/internal/platform"
	"github.com/grubdrops/grubdrops/internal/store"
)

type fakeNotifier struct {
	events []string
	fields []map[string]any
	err    error
}

func (f *fakeNotifier) Notify(_ context.Context, event notify.Event, fields map[string]any) error {
	f.events = append(f.events, event)
	f.fields = append(f.fields, fields)
	return f.err
}

type fakeGames struct {
	games []store.ChosenGame
	err   error
}

func (f fakeGames) InUse(context.Context) ([]store.ChosenGame, error) { return f.games, f.err }

func snap(camps ...platform.Campaign) discover.Snapshot {
	return discover.Snapshot{Results: map[string]discover.Result{
		"twitch": {Campaigns: camps},
	}}
}

func TestObserve_FirstSnapshotIsBaseline(t *testing.T) {
	n := &fakeNotifier{}
	m := New(n, fakeGames{games: []store.ChosenGame{{Name: "Rust"}}}, nil, nil)
	m.Observe(context.Background(), snap(platform.Campaign{ID: "c1", Platform: "twitch", Game: "Rust", Name: "Rust Week"}))
	assert.Empty(t, n.events)

	// The same campaign seen again does not alert.
	m.Observe(context.Background(), snap(platform.Campaign{ID: "c1", Platform: "twitch", Game: "Rust", Name: "Rust Week"}))
	assert.Empty(t, n.events)
}

func TestObserve_NewCampaignForChosenGameNotifiesOnce(t *testing.T) {
	n := &fakeNotifier{}
	m := New(n, fakeGames{games: []store.ChosenGame{{Name: "Rust"}}}, nil, nil)
	ctx := context.Background()
	m.Observe(ctx, snap(platform.Campaign{ID: "c1", Platform: "twitch", Game: "Rust", Name: "Rust Week"}))

	ends := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)
	m.Observe(ctx, snap(
		platform.Campaign{ID: "c1", Platform: "twitch", Game: "Rust", Name: "Rust Week"},
		platform.Campaign{ID: "c2", Platform: "twitch", Game: "Rust", Name: "Rust Weekend", EndsAt: ends},
	))
	require.Equal(t, []string{notify.EventCampaign}, n.events)
	assert.Equal(t, map[string]any{
		"platform": "twitch", "game": "Rust", "campaign": "Rust Weekend", "ends": "2027-01-15",
	}, n.fields[0])

	// A second refresh with the same catalog is silent.
	m.Observe(ctx, snap(
		platform.Campaign{ID: "c1", Platform: "twitch", Game: "Rust", Name: "Rust Week"},
		platform.Campaign{ID: "c2", Platform: "twitch", Game: "Rust", Name: "Rust Weekend", EndsAt: ends},
	))
	assert.Len(t, n.events, 1)
}

func TestObserve_IgnoresGamesNotChosen(t *testing.T) {
	n := &fakeNotifier{}
	m := New(n, fakeGames{games: []store.ChosenGame{{Name: "Rust"}}}, nil, nil)
	ctx := context.Background()
	m.Observe(ctx, snap())
	m.Observe(ctx, snap(
		platform.Campaign{ID: "c1", Platform: "kick", Game: "Fortnite", Name: "Fortnite Drops"},
	))
	assert.Empty(t, n.events)
}

func TestObserve_MatchesBySlugAndTwitchID(t *testing.T) {
	n := &fakeNotifier{}
	m := New(n, fakeGames{games: []store.ChosenGame{
		{Name: "Counter-Strike 2", Slug: "counter-strike-2", TwitchGameID: "32399"},
	}}, nil, nil)
	ctx := context.Background()
	m.Observe(ctx, snap())
	m.Observe(ctx, snap(
		platform.Campaign{ID: "c1", Platform: "kick", Game: "Counter Strike 2", Name: "CS2 Drops"},
		platform.Campaign{ID: "c2", Platform: "twitch", Game: "CS2", GameID: "32399", Name: "CS2 Week"},
	))
	assert.Len(t, n.events, 2)
}

func TestObserve_ToggleOffIsSilent(t *testing.T) {
	n := &fakeNotifier{}
	off := func(context.Context) (bool, error) { return false, nil }
	m := New(n, fakeGames{games: []store.ChosenGame{{Name: "Rust"}}}, off, nil)
	ctx := context.Background()
	m.Observe(ctx, snap())
	m.Observe(ctx, snap(platform.Campaign{ID: "c1", Platform: "twitch", Game: "Rust", Name: "Rust Week"}))
	assert.Empty(t, n.events)
}

func TestObserve_SettingAndGamesErrorsAreSilent(t *testing.T) {
	n := &fakeNotifier{}
	broken := func(context.Context) (bool, error) { return false, errors.New("boom") }
	m := New(n, fakeGames{games: []store.ChosenGame{{Name: "Rust"}}}, broken, nil)
	ctx := context.Background()
	m.Observe(ctx, snap())
	m.Observe(ctx, snap(platform.Campaign{ID: "c1", Platform: "twitch", Game: "Rust", Name: "Rust Week"}))
	assert.Empty(t, n.events)

	n2 := &fakeNotifier{}
	m2 := New(n2, fakeGames{err: errors.New("boom")}, nil, nil)
	m2.Observe(ctx, snap())
	m2.Observe(ctx, snap(platform.Campaign{ID: "c1", Platform: "twitch", Game: "Rust", Name: "Rust Week"}))
	assert.Empty(t, n2.events)
}
