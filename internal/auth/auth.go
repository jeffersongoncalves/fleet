// Package auth signs the user in with GitHub's OAuth device flow and keeps the token
// in the OS credential store (Windows Credential Manager, macOS Keychain, Secret Service).
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/zalando/go-keyring"
)

// Scopes: repo (read/merge/comment, private repos too), read:org (list orgs),
// workflow (merge Dependabot PRs that touch .github/workflows).
const Scopes = "repo read:org workflow"

// BaseURL is github.com; tests point it at a fake server.
var BaseURL = "https://github.com"

// DeviceCode is what the user needs to authorize the app in the browser.
type DeviceCode struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

// Start asks GitHub for a device code.
func Start(ctx context.Context, clientID string) (DeviceCode, error) {
	if clientID == "" {
		return DeviceCode{}, errors.New("no GitHub OAuth client ID configured")
	}
	var dc DeviceCode
	err := post(ctx, "/login/device/code", url.Values{"client_id": {clientID}, "scope": {Scopes}}, &dc)
	if err == nil && dc.DeviceCode == "" {
		err = errors.New("github returned no device code")
	}
	return dc, err
}

// Poll waits until the user authorizes (or denies, or the code expires) and returns the token.
func Poll(ctx context.Context, clientID string, dc DeviceCode) (string, error) {
	interval := time.Duration(max(dc.Interval, 1)) * time.Second
	deadline := time.Now().Add(time.Duration(dc.ExpiresIn) * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(interval):
		}
		var res struct {
			AccessToken string `json:"access_token"`
			Error       string `json:"error"`
			Description string `json:"error_description"`
			Interval    int    `json:"interval"`
		}
		err := post(ctx, "/login/oauth/access_token", url.Values{
			"client_id":   {clientID},
			"device_code": {dc.DeviceCode},
			"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
		}, &res)
		if err != nil {
			return "", err
		}
		switch res.Error {
		case "":
			if res.AccessToken == "" {
				return "", errors.New("github returned no access token")
			}
			return res.AccessToken, nil
		case "authorization_pending":
		case "slow_down":
			interval = time.Duration(max(res.Interval, int(interval/time.Second)+5)) * time.Second
		default: // expired_token, access_denied, incorrect_device_code, ...
			return "", fmt.Errorf("github login: %s %s", res.Error, res.Description)
		}
	}
	return "", errors.New("github login: device code expired")
}

func post(ctx context.Context, path string, form url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, BaseURL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return fmt.Errorf("github login: HTTP %d", res.StatusCode)
	}
	return json.NewDecoder(res.Body).Decode(out)
}

const service, user = "fleet", "github-token"

// Load returns the saved token, or "" when there is none.
func Load() (string, error) {
	token, err := keyring.Get(service, user)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", nil
	}
	return token, err
}

// Save stores the token in the OS credential store.
func Save(token string) error { return keyring.Set(service, user, token) }

// Forget removes the saved token.
func Forget() error {
	if err := keyring.Delete(service, user); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	return nil
}
