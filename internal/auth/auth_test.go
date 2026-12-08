package auth

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func server(t *testing.T, tokenReplies ...string) {
	t.Helper()
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		switch r.URL.Path {
		case "/login/device/code":
			if r.Form.Get("client_id") != "cid" || r.Form.Get("scope") != Scopes {
				t.Errorf("bad device request: %v", r.Form)
			}
			_, _ = io.WriteString(w, `{"device_code":"dc","user_code":"ABCD-1234","verification_uri":"https://github.com/login/device","expires_in":30,"interval":0}`)
		case "/login/oauth/access_token":
			if r.Form.Get("device_code") != "dc" {
				t.Errorf("bad token request: %v", r.Form)
			}
			_, _ = io.WriteString(w, tokenReplies[n])
			n++
		}
	}))
	t.Cleanup(srv.Close)
	old := BaseURL
	BaseURL = srv.URL
	t.Cleanup(func() { BaseURL = old })
}

func TestDeviceFlowWaitsForAuthorization(t *testing.T) {
	server(t, `{"error":"authorization_pending"}`, `{"access_token":"gho_x","token_type":"bearer"}`)
	dc, err := Start(context.Background(), "cid")
	if err != nil || dc.UserCode != "ABCD-1234" {
		t.Fatalf("start: %v %+v", err, dc)
	}
	token, err := Poll(context.Background(), "cid", dc)
	if err != nil || token != "gho_x" {
		t.Fatalf("poll: %q %v", token, err)
	}
}

func TestDeviceFlowDenied(t *testing.T) {
	server(t, `{"error":"access_denied","error_description":"The user has denied your application access."}`)
	dc, _ := Start(context.Background(), "cid")
	if _, err := Poll(context.Background(), "cid", dc); err == nil || !strings.Contains(err.Error(), "access_denied") {
		t.Fatalf("want access_denied, got %v", err)
	}
}

func TestStartNeedsClientID(t *testing.T) {
	if _, err := Start(context.Background(), ""); err == nil {
		t.Fatal("started without a client ID")
	}
}
