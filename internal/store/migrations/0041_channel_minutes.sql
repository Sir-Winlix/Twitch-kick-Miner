-- +goose Up
-- +goose StatementBegin
-- Watched minutes per account, platform and channel per local day. A channel
-- can be watched only while a watch lasts, so the channel history is kept
-- apart from watch_minutes, which stays the total watch time. No account FK:
-- history outlives a removed account.
CREATE TABLE IF NOT EXISTS channel_minutes (
    account_id TEXT NOT NULL,
    platform   TEXT NOT NULL,
    channel    TEXT NOT NULL,
    day        TEXT NOT NULL,
    minutes    INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (account_id, platform, channel, day)
);
CREATE INDEX IF NOT EXISTS idx_channel_minutes_day ON channel_minutes(day);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_channel_minutes_day;
DROP TABLE IF EXISTS channel_minutes;
-- +goose StatementEnd
