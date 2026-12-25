package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"

	"codedock/backend/internal/users"
	"codedock/backend/internal/utils"
)

type memOAuthRepo struct {
	providers map[string]*OAuthProviderConfig
}

func (m *memOAuthRepo) ListProviders(context.Context) ([]OAuthProviderConfig, error) {
	out := make([]OAuthProviderConfig, 0, len(m.providers))
	for _, p := range m.providers {
		out = append(out, *p)
	}
	return out, nil
}
func (m *memOAuthRepo) GetProvider(_ context.Context, idOrName string) (*OAuthProviderConfig, error) {
	if p, ok := m.providers[idOrName]; ok {
		cp := *p
		return &cp, nil
	}
	return nil, utils.NewNotFoundError("Provider", idOrName)
}
func (m *memOAuthRepo) SaveProvider(_ context.Context, p *OAuthProviderConfig) error {
	cp := *p
	m.providers[p.ProviderName] = &cp
	return nil
}
func (m *memOAuthRepo) GetUserTOTPSecret(context.Context, string) (string, []string, error) {
	return "", nil, nil
}
func (m *memOAuthRepo) UpdateUserTOTP(context.Context, string, bool, string, []string) error {
	return nil
}

type stubUserRepoForOAuth struct {
	users.UserRepository
	byEmail map[string]*users.User
}

func (s *stubUserRepoForOAuth) GetUserByEmail(_ context.Context, email string) (*users.User, error) {
	if u, ok := s.byEmail[email]; ok {
		return u, nil
	}
	return nil, utils.NewNotFoundError("User", email)
}

func TestParseOAuthUserInfo_GitLabVerification(t *testing.T) {
	tests := []struct {
		name     string
		provider string
		body     string
		wantMail string
		wantOK   bool
	}{
		{
			name:     "gitlab confirmed_at populated",
			provider: "gitlab",
			body:     `{"email":"dev@gitlab.example","confirmed_at":"2026-01-01T00:00:00Z"}`,
			wantMail: "dev@gitlab.example",
			wantOK:   true,
		},
		{
			name:     "gitlab confirmed_at empty/null",
			provider: "gitlab",
			body:     `{"email":"new@gitlab.example","confirmed_at":null}`,
			wantMail: "new@gitlab.example",
			wantOK:   false,
		},
		{
			name:     "gitlab email_verified false overrides confirmed_at",
			provider: "gitlab",
			body:     `{"email":"x@gitlab.example","email_verified":false,"confirmed_at":"2026-01-01T00:00:00Z"}`,
			wantMail: "x@gitlab.example",
			wantOK:   false,
		},
		{
			name:     "non-gitlab ignores confirmed_at",
			provider: "google",
			body:     `{"email":"x@google.example","confirmed_at":"2026-01-01T00:00:00Z"}`,
			wantMail: "x@google.example",
			wantOK:   false,
		},
		{
			name:     "oidc email_verified true",
			provider: "google",
			body:     `{"email":"ok@google.example","email_verified":true}`,
			wantMail: "ok@google.example",
			wantOK:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			email, verified, err := parseOAuthUserInfo(tc.provider, strings.NewReader(tc.body))
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if email != tc.wantMail || verified != tc.wantOK {
				t.Fatalf("got (%q, %v), want (%q, %v)", email, verified, tc.wantMail, tc.wantOK)
			}
		})
	}
}

func TestSaveProviderPreservesOmittedAllowSignup(t *testing.T) {
	repo := &memOAuthRepo{providers: map[string]*OAuthProviderConfig{}}
	svc := NewOAuthService(repo, nil, nil)
	h := NewOAuthHandler(svc)
	e := echo.New()

	// New provider omitting allowSignup defaults to true
	req := httptest.NewRequest(http.MethodPut, "/settings/oauth/providers", bytes.NewBufferString(`{"providerName":"github","enabled":true,"clientId":"cid-1"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	if err := h.SaveProvider(e.NewContext(req, rec)); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("create failed: code=%d err=%v", rec.Code, err)
	}
	if !repo.providers["github"].AllowSignup {
		t.Fatal("expected new provider with omitted allowSignup to default to true")
	}

	// Explicit allowSignup: false updates DB to false
	req = httptest.NewRequest(http.MethodPut, "/settings/oauth/providers", bytes.NewBufferString(`{"providerName":"github","enabled":true,"clientId":"cid-1","allowSignup":false}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	if err := h.SaveProvider(e.NewContext(req, rec)); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("disable signup failed: code=%d err=%v", rec.Code, err)
	}
	if repo.providers["github"].AllowSignup {
		t.Fatal("expected explicit allowSignup:false to be saved")
	}

	// Subsequent save omitting allowSignup preserves false
	req = httptest.NewRequest(http.MethodPut, "/settings/oauth/providers", bytes.NewBufferString(`{"providerName":"github","enabled":true,"clientId":"cid-2"}`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec = httptest.NewRecorder()
	if err := h.SaveProvider(e.NewContext(req, rec)); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("update failed: code=%d err=%v", rec.Code, err)
	}
	if repo.providers["github"].AllowSignup {
		t.Fatal("expected omitted allowSignup to preserve existing false value")
	}
	var resp struct {
		Data OAuthProviderConfig `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Data.ClientID != "cid-2" {
		t.Fatalf("expected updated clientId cid-2, got %q", resp.Data.ClientID)
	}
}

func TestHandleCallbackRejectsUnverifiedEmailForExistingUser(t *testing.T) {
	origTransport := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		var body string
		switch req.URL.Path {
		case "/oauth/token":
			body = `{"access_token":"tok"}`
		case "/api/v4/user":
			body = `{"email":"alice@example.com","confirmed_at":null}`
		default:
			body = `{}`
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       ioNopCloser(body),
		}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = origTransport })

	oauthRepo := &memOAuthRepo{providers: map[string]*OAuthProviderConfig{
		"gitlab": {
			ID:           "gl-1",
			ProviderName: "gitlab",
			Enabled:      true,
			AllowSignup:  true,
			ClientID:     "cid",
			ClientSecret: "sec",
			RedirectURI:  "https://codedock.example/callback",
			BaseURL:      "https://gitlab.example",
		},
	}}
	userRepo := &stubUserRepoForOAuth{byEmail: map[string]*users.User{
		"alice@example.com": {ID: "u-1", Email: "alice@example.com", Role: users.UserRoleOwner, IsActive: true},
	}}
	svc := NewOAuthService(oauthRepo, userRepo, nil)
	if _, _, _, err := svc.HandleCallback(context.Background(), "gitlab", "code-1"); err == nil {
		t.Fatal("expected unverified email to be rejected even when local user exists")
	}
}

func TestOAuthCallbackRefreshCookieAlwaysSecure(t *testing.T) {
	origTransport := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		body := `{"email":"alice@example.com","email_verified":true}`
		if req.URL.Path == "/oauth/token" {
			body = `{"access_token":"tok"}`
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       ioNopCloser(body),
		}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = origTransport })

	oauthRepo := &memOAuthRepo{providers: map[string]*OAuthProviderConfig{
		"gitlab": {
			ID:           "gl-1",
			ProviderName: "gitlab",
			Enabled:      true,
			AllowSignup:  true,
			ClientID:     "cid",
			ClientSecret: "sec",
			RedirectURI:  "http://codedock.example/callback",
			BaseURL:      "https://gitlab.example",
		},
	}}
	userRepo := &stubUserRepoForOAuth{byEmail: map[string]*users.User{
		"alice@example.com": {ID: "u-1", Email: "alice@example.com", Role: users.UserRoleMember, IsActive: true},
	}}
	ts := &TokenService{secretKey: []byte("secret-1"), refreshSecretKey: []byte("secret-2")}
	svc := NewOAuthService(oauthRepo, userRepo, ts)
	h := NewOAuthHandler(svc)
	e := echo.New()

	req := httptest.NewRequest(http.MethodGet, "http://codedock.example/api/auth/oauth/gitlab/callback?code=abc&state=xyz", nil)
	req.AddCookie(&http.Cookie{Name: "oauth_state_gitlab", Value: "xyz"})
	rec := httptest.NewRecorder()
	if err := h.OAuthCallback(e.NewContext(req, rec)); err != nil {
		t.Fatalf("unexpected callback error: %v", err)
	}
	var refreshCookie *http.Cookie
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == "codedock_refresh_token" {
			refreshCookie = ck
		}
	}
	if refreshCookie == nil {
		t.Fatal("expected codedock_refresh_token cookie to be set")
	}
	if !refreshCookie.Secure {
		t.Fatal("expected codedock_refresh_token cookie to have Secure=true on plain HTTP callback")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func ioNopCloser(s string) *nopCloser { return &nopCloser{Reader: strings.NewReader(s)} }

type nopCloser struct{ *strings.Reader }

func (n *nopCloser) Close() error { return nil }
