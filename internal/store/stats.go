package store

import (
	"context"
	"database/sql"
	"time"
)

// ChannelMinutes records one watched minute per account, platform and channel
// per local day. The data drives the most-watched channels statistics.
type ChannelMinutes struct {
	DB *sql.DB
}

func NewChannelMinutes(db *sql.DB) *ChannelMinutes { return &ChannelMinutes{DB: db} }

// Add counts minutes on accountID's channel for day ("YYYY-MM-DD").
func (c *ChannelMinutes) Add(ctx context.Context, accountID, platform, channel, day string, minutes int) error {
	_, err := c.DB.ExecContext(ctx, `
INSERT INTO channel_minutes (account_id, platform, channel, day, minutes)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(account_id, platform, channel, day) DO UPDATE SET minutes = channel_minutes.minutes + excluded.minutes`,
		accountID, platform, channel, day, minutes)
	return err
}

// DayStat is one local day's watch minutes and claimed drops.
type DayStat struct {
	Day     string
	Minutes int
	Claims  int
}

// ChannelStat is one channel's watch minutes in a period.
type ChannelStat struct {
	Platform string
	Channel  string
	Minutes  int
}

// AccountStat is one account's watch minutes in a period.
type AccountStat struct {
	AccountID string
	Minutes   int
}

// GameStat is one game's claimed drops in a period.
type GameStat struct {
	Game   string
	Claims int
}

// Stats reads the aggregates behind the Statistics page.
type Stats struct {
	DB *sql.DB
}

func NewStats(db *sql.DB) *Stats { return &Stats{DB: db} }

// WatchTotal returns all-time watched minutes.
func (s *Stats) WatchTotal(ctx context.Context) (int, error) {
	var n int
	err := s.DB.QueryRowContext(ctx, `SELECT CAST(COALESCE(SUM(minutes), 0) AS INTEGER) FROM watch_minutes`).Scan(&n)
	return n, err
}

// WatchByDay returns watched minutes per day in [from, to] (inclusive).
func (s *Stats) WatchByDay(ctx context.Context, from, to string) (map[string]int, error) {
	rows, err := s.DB.QueryContext(ctx, `
SELECT day, CAST(COALESCE(SUM(minutes), 0) AS INTEGER) FROM watch_minutes
WHERE day >= ? AND day <= ? GROUP BY day ORDER BY day`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var day string
		var n int
		if err := rows.Scan(&day, &n); err != nil {
			return nil, err
		}
		out[day] = n
	}
	return out, rows.Err()
}

// WatchByAccount returns watched minutes per account in [from, to].
func (s *Stats) WatchByAccount(ctx context.Context, from, to string) ([]AccountStat, error) {
	rows, err := s.DB.QueryContext(ctx, `
SELECT account_id, CAST(COALESCE(SUM(minutes), 0) AS INTEGER) AS m FROM watch_minutes
WHERE day >= ? AND day <= ? GROUP BY account_id HAVING m > 0 ORDER BY m DESC, account_id ASC`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AccountStat
	for rows.Next() {
		var a AccountStat
		if err := rows.Scan(&a.AccountID, &a.Minutes); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// TopChannels returns the channels with the most watched minutes in [from, to].
func (s *Stats) TopChannels(ctx context.Context, from, to string, limit int) ([]ChannelStat, error) {
	rows, err := s.DB.QueryContext(ctx, `
SELECT platform, channel, CAST(COALESCE(SUM(minutes), 0) AS INTEGER) AS m FROM channel_minutes
WHERE day >= ? AND day <= ? GROUP BY platform, channel HAVING m > 0 ORDER BY m DESC, channel ASC LIMIT ?`, from, to, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChannelStat
	for rows.Next() {
		var c ChannelStat
		if err := rows.Scan(&c.Platform, &c.Channel, &c.Minutes); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// TopGames returns the games with the most claimed drops between from and to.
func (s *Stats) TopGames(ctx context.Context, from, to time.Time, limit int) ([]GameStat, error) {
	rows, err := s.DB.QueryContext(ctx, `
SELECT game, COUNT(*) AS n FROM claim_log
WHERE claimed_at >= ? AND claimed_at < ? AND game <> ''
GROUP BY game ORDER BY n DESC, game ASC LIMIT ?`, from.Unix(), to.Unix(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []GameStat
	for rows.Next() {
		var g GameStat
		if err := rows.Scan(&g.Game, &g.Claims); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// ClaimsByDay counts claimed drops per local day in [from, to].
func (s *Stats) ClaimsByDay(ctx context.Context, from, to time.Time, loc *time.Location) (map[string]int, error) {
	if loc == nil {
		loc = time.Local
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT claimed_at FROM claim_log WHERE claimed_at >= ? AND claimed_at < ?`, from.Unix(), to.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var at int64
		if err := rows.Scan(&at); err != nil {
			return nil, err
		}
		out[time.Unix(at, 0).In(loc).Format("2006-01-02")]++
	}
	return out, rows.Err()
}
