package settings

import (
	"context"
	"errors"
	"strings"
	"testing"

	"codedock/backend/internal/networking"
)

type stubSettingsRepo struct{}

func (s *stubSettingsRepo) GetServerSettings(context.Context) (*ServerSettings, error) {
	return &ServerSettings{ID: DefaultSettingsID}, nil
}
func (s *stubSettingsRepo) UpdateServerSettings(context.Context, *ServerSettings) error { return nil }
func (s *stubSettingsRepo) ListProjects(context.Context) ([]map[string]any, error)      { return nil, nil }
func (s *stubSettingsRepo) IsNotificationEmailEnabled(context.Context) (bool, error) {
	return false, nil
}

func TestUpdateSettingsValidatesProxyErrorPageSize(t *testing.T) {
	svc := NewSettingsService(&stubSettingsRepo{})
	err := svc.UpdateSettings(context.Background(), &ServerSettings{
		ID:             DefaultSettingsID,
		ProxyErrorPage: strings.Repeat("x", networking.MaxCustomErrorPageBytes+1),
	})
	if !errors.Is(err, ErrInvalidProxyErrorPage) {
		t.Fatalf("expected ErrInvalidProxyErrorPage, got %v", err)
	}

	err = svc.UpdateSettings(context.Background(), &ServerSettings{
		ID:             DefaultSettingsID,
		ProxyErrorPage: "<html><body>Custom</body></html>",
	})
	if err != nil {
		t.Fatalf("expected valid custom HTML to pass, got %v", err)
	}
}
