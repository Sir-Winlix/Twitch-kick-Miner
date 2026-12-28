package notify

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// CallMeBotBase is the CallMeBot API root. Tests point a client at an httptest server.
const CallMeBotBase = "https://api.callmebot.com"

// whatsappMessageLimit caps the message CallMeBot sends.
const whatsappMessageLimit = 1500

var (
	whatsappPhoneRe = regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`)
	whatsappKeyRe   = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
)

// ValidWhatsAppPhone reports whether s is an international phone number:
// a plus sign, a non-zero country code and up to 15 digits in all.
func ValidWhatsAppPhone(s string) bool {
	return whatsappPhoneRe.MatchString(strings.TrimSpace(s))
}

// ValidWhatsAppAPIKey reports whether s can be a CallMeBot API key.
func ValidWhatsAppAPIKey(s string) bool {
	return whatsappKeyRe.MatchString(strings.TrimSpace(s))
}

// WhatsApp sends notify events through CallMeBot's WhatsApp API. Each user
// asks CallMeBot for an API key from their own number, then enters the number
// and the key in Settings.
type WhatsApp struct {
	Phone  string
	APIKey string
	Filter *VerbosityFilter
	HTTP   *http.Client
	// APIBase defaults to CallMeBotBase when empty.
	APIBase string
}

// NewWhatsApp sends to phone with apiKey. transport is the outbound proxy's, or nil.
func NewWhatsApp(phone, apiKey string, filter *VerbosityFilter, transport *http.Transport) *WhatsApp {
	client := &http.Client{Timeout: 10 * time.Second}
	// A nil *http.Transport in the interface field would panic on use.
	if transport != nil {
		client.Transport = transport
	}
	return &WhatsApp{Phone: phone, APIKey: apiKey, Filter: filter, HTTP: client}
}

func (w *WhatsApp) Notify(ctx context.Context, event Event, fields map[string]any) error {
	if w.Filter != nil && !w.Filter.Allow[event] {
		return nil
	}
	title, body := plainText(event, fields)
	text := title
	if body != "" {
		text += "\n" + body
	}
	q := url.Values{}
	q.Set("phone", w.Phone)
	q.Set("text", cutRunes(text, whatsappMessageLimit))
	q.Set("apikey", w.APIKey)
	base := w.APIBase
	if base == "" {
		base = CallMeBotBase
	}
	endpoint := strings.TrimRight(base, "/") + "/whatsapp.php?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return errors.New("invalid CallMeBot request")
	}
	req.Header.Set("User-Agent", "GrubDrops")
	client := w.HTTP
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		// The *url.Error quotes the URL, whose query holds the API key.
		return stripURL(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	if resp.StatusCode >= 300 {
		return fmt.Errorf("callmebot answered %s", resp.Status)
	}
	if msg := strings.TrimSpace(string(raw)); strings.Contains(strings.ToLower(msg), "error") {
		return errors.New("callmebot: " + w.redact(msg))
	}
	return nil
}

// redact removes the API key and phone number from text that may echo them.
func (w *WhatsApp) redact(s string) string {
	for _, secret := range []string{w.APIKey, url.QueryEscape(w.APIKey), w.Phone, url.QueryEscape(w.Phone)} {
		if secret != "" {
			s = strings.ReplaceAll(s, secret, "REDACTED")
		}
	}
	return s
}

// cutRunes shortens s to at most limit characters.
func cutRunes(s string, limit int) string {
	r := []rune(s)
	if len(r) <= limit {
		return s
	}
	return string(r[:limit-1]) + "…"
}
