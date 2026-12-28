package api

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSettings_WhatsAppSaveAndMask(t *testing.T) {
	ctx := context.Background()
	e := newSettingsEnv(t)
	code, b := e.do("PUT", "/settings", map[string]any{
		"whatsapp_phone": "+34644123456", "whatsapp_apikey": "998877",
	})
	require.Equal(t, 200, code)
	assert.NotContains(t, string(b), "998877")
	var got map[string]any
	require.NoError(t, json.Unmarshal(b, &got))
	assert.Equal(t, map[string]any{
		"configured": true, "phone": "+34644123456", "apikey_set": true,
	}, got["whatsapp"])

	phone, _ := e.st.WhatsAppPhone(ctx)
	key, _ := e.st.WhatsAppAPIKey(ctx)
	assert.Equal(t, "+34644123456", phone)
	assert.Equal(t, "998877", key)

	// Sending the GET body back changes nothing.
	code, _ = e.do("PUT", "/settings", got)
	require.Equal(t, 200, code)
	key, _ = e.st.WhatsAppAPIKey(ctx)
	assert.Equal(t, "998877", key)

	// A new phone without a new key drops the saved key: it belonged to the old number.
	code, _ = e.do("PUT", "/settings", map[string]any{"whatsapp_phone": "+34644999999"})
	require.Equal(t, 200, code)
	key, _ = e.st.WhatsAppAPIKey(ctx)
	assert.Empty(t, key)

	// Empty values disconnect.
	code, b = e.do("PUT", "/settings", map[string]any{"whatsapp_phone": "", "whatsapp_apikey": ""})
	require.Equal(t, 200, code)
	require.NoError(t, json.Unmarshal(b, &got))
	wa := got["whatsapp"].(map[string]any)
	assert.Equal(t, false, wa["configured"])
	assert.Equal(t, false, wa["apikey_set"])
}

func TestSettings_WhatsAppInvalid(t *testing.T) {
	e := newSettingsEnv(t)
	for _, body := range []map[string]any{
		{"whatsapp_phone": "644123456"},
		{"whatsapp_phone": "+34 644 123 456"},
		{"whatsapp_phone": "+0123456789"},
		{"whatsapp_apikey": "key with spaces"},
		{"whatsapp_apikey": "abc$def"},
	} {
		code, _ := e.do("PUT", "/settings", body)
		assert.Equal(t, 400, code, body)
	}
	phone, _ := e.st.WhatsAppPhone(context.Background())
	assert.Empty(t, phone)
	assert.Equal(t, 0, e.updates)
}

func TestNotifyTest_WhatsApp(t *testing.T) {
	e := newSettingsEnv(t)
	ctx := context.Background()
	code, _ := e.do("POST", "/settings/notify-test?target=whatsapp", nil)
	assert.Equal(t, 400, code)

	require.NoError(t, e.st.SetWhatsAppPhone(ctx, "+34644123456"))
	code, _ = e.do("POST", "/settings/notify-test?target=whatsapp", nil)
	assert.Equal(t, 400, code, "phone alone is not configured")

	require.NoError(t, e.st.SetWhatsAppAPIKey(ctx, "123456"))
	code, _ = e.do("POST", "/settings/notify-test?target=whatsapp", nil)
	assert.Equal(t, 204, code)
	assert.Equal(t, []string{"whatsapp"}, e.n.targets)
}

func TestSettings_NotifyCampaignToggle(t *testing.T) {
	e := newSettingsEnv(t)
	ctx := context.Background()
	on, _ := e.st.NotifyCampaign(ctx)
	assert.True(t, on, "default on")

	code, b := e.do("PUT", "/settings", map[string]any{"notify": map[string]any{"campaign": false}})
	require.Equal(t, 200, code)
	var got settingsBody
	require.NoError(t, json.Unmarshal(b, &got))
	assert.False(t, got.Notify.Campaign)
	on, _ = e.st.NotifyCampaign(ctx)
	assert.False(t, on)
}
