package notify

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWhatsApp_SendsMessage(t *testing.T) {
	var got url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/whatsapp.php" {
			http.NotFound(w, r)
			return
		}
		got = r.URL.Query()
		_, _ = w.Write([]byte("Message sent - message id 1234"))
	}))
	defer srv.Close()

	filter := &VerbosityFilter{Allow: map[string]bool{EventClaim: true}}
	wa := NewWhatsApp("+34644123456", "123456", filter, nil)
	wa.APIBase = srv.URL
	err := wa.Notify(context.Background(), EventClaim, map[string]any{
		"platform": "twitch", "game": "Rust", "drop": "Tempered AK47", "req_min": 120, "cur_min": 120,
	})
	require.NoError(t, err)
	assert.Equal(t, "+34644123456", got.Get("phone"))
	assert.Equal(t, "123456", got.Get("apikey"))
	text := got.Get("text")
	assert.Contains(t, text, "Tempered AK47")
	assert.Contains(t, text, "Rust · Twitch")
	assert.Contains(t, text, "Claimed 120/120 min")
}

func TestWhatsApp_FilterBlocks(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer srv.Close()

	wa := NewWhatsApp("+34644123456", "123456", &VerbosityFilter{Allow: map[string]bool{EventClaim: true}}, nil)
	wa.APIBase = srv.URL
	require.NoError(t, wa.Notify(context.Background(), EventProgress, map[string]any{"drop": "x"}))
	assert.False(t, called)
}

func TestWhatsApp_CampaignMessage(t *testing.T) {
	var text string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		text = r.URL.Query().Get("text")
		_, _ = w.Write([]byte("OK"))
	}))
	defer srv.Close()

	wa := NewWhatsApp("+34644123456", "123456", &VerbosityFilter{Allow: map[string]bool{EventCampaign: true}}, nil)
	wa.APIBase = srv.URL
	err := wa.Notify(context.Background(), EventCampaign, map[string]any{
		"platform": "twitch", "game": "Rust", "campaign": "Rust Weekend", "ends": "2027-01-15",
	})
	require.NoError(t, err)
	assert.Contains(t, text, "New drop campaign")
	assert.Contains(t, text, "Rust · Twitch")
	assert.Contains(t, text, "Campaign: Rust Weekend")
	assert.Contains(t, text, "Ends: 2027-01-15")
}

func TestWhatsApp_ErrorsAreRedacted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ERROR: key 123456 is invalid for +34644123456"))
	}))
	defer srv.Close()

	wa := NewWhatsApp("+34644123456", "123456", nil, nil)
	wa.APIBase = srv.URL
	err := wa.Notify(context.Background(), EventClaim, map[string]any{"drop": "x"})
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "123456")
	assert.NotContains(t, err.Error(), "34644123456")
	assert.Contains(t, err.Error(), "REDACTED")
}

func TestWhatsApp_Non2xxFails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusForbidden)
	}))
	defer srv.Close()

	wa := NewWhatsApp("+34644123456", "123456", nil, nil)
	wa.APIBase = srv.URL
	err := wa.Notify(context.Background(), EventClaim, map[string]any{"drop": "x"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "403")
}

func TestWhatsApp_Validators(t *testing.T) {
	for _, ok := range []string{"+34644123456", "+14155552671", "+447700900000"} {
		assert.True(t, ValidWhatsAppPhone(ok), ok)
	}
	for _, bad := range []string{"", "644123456", "+34 644 123 456", "+0123456789", "+123456", "abc"} {
		assert.False(t, ValidWhatsAppPhone(bad), bad)
	}
	assert.True(t, ValidWhatsAppAPIKey("123456"))
	assert.True(t, ValidWhatsAppAPIKey("abc_DEF-12"))
	assert.False(t, ValidWhatsAppAPIKey(""))
	assert.False(t, ValidWhatsAppAPIKey("key with spaces"))
}
