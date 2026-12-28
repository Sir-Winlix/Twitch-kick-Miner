package notify

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCampaignRenderers(t *testing.T) {
	fields := map[string]any{
		"platform": "twitch", "game": "Rust", "campaign": "Rust Weekend", "ends": "2027-01-15",
	}
	title, body := plainText(EventCampaign, fields)
	assert.Equal(t, "New drop campaign", title)
	assert.Contains(t, body, "Rust · Twitch")
	assert.Contains(t, body, "Campaign: Rust Weekend")
	assert.Contains(t, body, "Ends: 2027-01-15")

	tg := buildTelegramText(EventCampaign, fields)
	assert.Contains(t, tg, "<b>New drop campaign</b>")
	assert.Contains(t, tg, "Rust · Twitch")
	assert.Contains(t, tg, "Campaign: Rust Weekend")

	embed := buildEmbed(EventCampaign, fields)
	assert.Equal(t, "New drop campaign", embed["title"])
	assert.Equal(t, map[string]any{"name": "Rust · Twitch"}, embed["author"])
	assert.Contains(t, embed["fields"], map[string]any{"name": "Campaign", "value": "Rust Weekend", "inline": true})
	assert.Equal(t, "GrubDrops", embed["footer"].(map[string]any)["text"])
	assert.False(t, IsAlert(EventCampaign))
}
