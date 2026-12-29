// Package steam implements Steam OpenID login and library lookup via the
// public Steam Web API.
package steam

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
)

// Game is a Steam-owned game returned by IPlayerService/GetOwnedGames.
type Game struct {
	AppID int    `json:"appid"`
	Name  string `json:"name"`
}

const (
	openIDLogin = "https://steamcommunity.com/openid/login"
	ownedGames  = "https://api.steampowered.com/IPlayerService/GetOwnedGames/v1/"
)

// LoginURL builds the Steam OpenID authentication request.
func LoginURL(state, redirectURL string) string {
	params := url.Values{}
	params.Set("openid.ns", "http://specs.openid.net/auth/2.0")
	params.Set("openid.mode", "checkid_setup")
	params.Set("openid.return_to", redirectURL)
	params.Set("openid.realm", redirectURL)
	params.Set("openid.identity", "http://specs.openid.net/auth/2.0/identifier_select")
	params.Set("openid.claimed_id", "http://specs.openid.net/auth/2.0/identifier_select")
	params.Set("openid.state", state)
	return openIDLogin + "?" + params.Encode()
}

// Verify validates the OpenID response from Steam and returns the SteamID64.
func Verify(values url.Values) (string, error) {
	check := url.Values{}
	for k, v := range values {
		check.Set(k, v[0])
	}
	check.Set("openid.mode", "check_authentication")

	req, err := http.NewRequest("POST", openIDLogin, strings.NewReader(check.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if !strings.Contains(string(body), "is_valid:true") {
		return "", errors.New("steam openid verification failed")
	}

	claimedID := values.Get("openid.claimed_id")
	parts := strings.Split(claimedID, "/")
	if len(parts) == 0 {
		return "", errors.New("missing steam claimed_id")
	}
	steamID64 := parts[len(parts)-1]
	if steamID64 == "" {
		return "", errors.New("empty steam id64")
	}
	return steamID64, nil
}

// OwnedGames returns the games owned by a Steam user using the public Web API.
func OwnedGames(apiKey, steamID64 string) ([]Game, error) {
	params := url.Values{}
	params.Set("key", apiKey)
	params.Set("steamid", steamID64)
	params.Set("include_appinfo", "1")
	params.Set("format", "json")

	req, err := http.NewRequest("GET", ownedGames+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var wrapper struct {
		Response struct {
			Games []Game `json:"games"`
		} `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		return nil, err
	}
	return wrapper.Response.Games, nil
}

// RandomState generates a CSRF-safe state token.
func RandomState() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%013d", n), nil
}
