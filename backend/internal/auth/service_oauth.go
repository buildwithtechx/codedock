package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"codedock/backend/configs"
	"codedock/backend/internal/users"
	"codedock/backend/internal/utils"
)

type OAuthService struct {
	oauthRepo       OAuthRepository
	userRepo        users.UserRepository
	tokenService    *TokenService
	pendingTOTP     sync.Map
	pendingRecovery sync.Map
}

func NewOAuthService(or OAuthRepository, ur users.UserRepository, ts *TokenService) *OAuthService {
	return &OAuthService{
		oauthRepo:    or,
		userRepo:     ur,
		tokenService: ts,
	}
}

func getEnvOAuthProvider(name string) *OAuthProviderConfig {
	name = strings.ToLower(name)
	cfg := config.Get()
	var id, secret string
	switch name {
	case "github":
		id = cfg.OAuth.GitHubClientID
		secret = cfg.OAuth.GitHubClientSecret
	case "google":
		id = cfg.OAuth.GoogleClientID
		secret = cfg.OAuth.GoogleClientSecret
	}
	if id != "" && secret != "" {
		return &OAuthProviderConfig{
			ID:           "env-" + name,
			ProviderName: name,
			ClientID:     id,
			ClientSecret: secret,
			Enabled:      true,
			AllowSignup:  true,
		}
	}
	return nil
}

func (s *OAuthService) ListProviders(ctx context.Context) ([]OAuthProviderConfig, error) {
	return s.oauthRepo.ListProviders(ctx)
}

func (s *OAuthService) ListEnabledProviders(ctx context.Context) ([]OAuthProviderConfig, error) {
	allProviders, err := s.oauthRepo.ListProviders(ctx)
	if err != nil {
		var notFound *utils.NotFoundError
		if !errors.As(err, &notFound) {
			return nil, fmt.Errorf("failed to list oauth providers: %w", err)
		}
		allProviders = []OAuthProviderConfig{}
	}
	providerMap := make(map[string]bool)
	var enabledProviders []OAuthProviderConfig
	for _, p := range allProviders {
		if p.Enabled {
			p.ClientSecret = ""
			enabledProviders = append(enabledProviders, p)
			providerMap[strings.ToLower(p.ProviderName)] = true
		}
	}

	for _, name := range []string{"github", "google"} {
		if !providerMap[name] {
			if envP := getEnvOAuthProvider(name); envP != nil {
				envP.ClientSecret = ""
				enabledProviders = append(enabledProviders, *envP)
			}
		}
	}

	return enabledProviders, nil
}

func (s *OAuthService) GetProvider(ctx context.Context, idOrName string) (*OAuthProviderConfig, error) {
	if idOrName == "" {
		return nil, errors.New("provider id or name required")
	}
	p, err := s.oauthRepo.GetProvider(ctx, idOrName)
	if err == nil && p != nil && p.Enabled {
		return p, nil
	}
	if envP := getEnvOAuthProvider(idOrName); envP != nil {
		return envP, nil
	}
	if p != nil {
		return p, nil
	}
	return nil, err
}

func (s *OAuthService) SaveProvider(ctx context.Context, p *OAuthProviderConfig) error {
	var allowSignup *bool
	if p != nil {
		v := p.AllowSignup
		allowSignup = &v
	}
	return s.saveProviderWithSignup(ctx, p, allowSignup)
}

func (s *OAuthService) saveProviderWithSignup(ctx context.Context, p *OAuthProviderConfig, allowSignup *bool) error {
	if p == nil || p.ProviderName == "" {
		return errors.New("valid provider required")
	}
	existing, err := s.oauthRepo.GetProvider(ctx, p.ProviderName)
	if err != nil {
		var notFound *utils.NotFoundError
		if !errors.As(err, &notFound) {
			return fmt.Errorf("failed to get provider: %w", err)
		}
	}
	if existing != nil {
		if p.ID == "" {
			p.ID = existing.ID
		}
		if p.ClientSecret == "" {
			p.ClientSecret = existing.ClientSecret
		}
		if allowSignup == nil {
			p.AllowSignup = existing.AllowSignup
		} else {
			p.AllowSignup = *allowSignup
		}
		if p.CreatedAt.IsZero() {
			p.CreatedAt = existing.CreatedAt
		}
	} else {
		if p.ID == "" {
			p.ID = uuid.New().String()
		}
		if allowSignup == nil {
			p.AllowSignup = true
		} else {
			p.AllowSignup = *allowSignup
		}
	}
	now := time.Now()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	return s.oauthRepo.SaveProvider(ctx, p)
}

func (s *OAuthService) GetUserTOTP(ctx context.Context, userID string) (string, []string, error) {
	if userID == "" {
		return "", nil, errors.New("user id required")
	}
	return s.oauthRepo.GetUserTOTPSecret(ctx, userID)
}

func (s *OAuthService) UpdateUserTOTP(ctx context.Context, userID string, enabled bool, secret string, recoveryCodes []string) error {
	if userID == "" {
		return errors.New("user id required")
	}
	return s.oauthRepo.UpdateUserTOTP(ctx, userID, enabled, secret, recoveryCodes)
}

func (s *OAuthService) HandleCallback(ctx context.Context, providerName, code string) (string, string, *users.User, error) {
	p, err := s.GetProvider(ctx, providerName)
	if err != nil || p == nil {
		return "", "", nil, errors.New("oauth provider not found: " + providerName)
	}
	email, verified, err := ExchangeCode(p, code)
	if err != nil || email == "" {
		return "", "", nil, errors.New("failed oauth code exchange")
	}
	if !verified {
		return "", "", nil, errors.New("oauth provider did not return a verified email address")
	}
	u, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		var notFound *utils.NotFoundError
		if !errors.As(err, &notFound) {
			return "", "", nil, err
		}
		u = nil
	}
	if u == nil {
		if !p.AllowSignup {
			return "", "", nil, errors.New("account creation is disabled for this oauth provider")
		}
		users.FirstUserSetupLock.Lock()
		u, err = s.userRepo.GetUserByEmail(ctx, email)
		var notFound *utils.NotFoundError
		if errors.As(err, &notFound) {
			err = nil
		}
		if err == nil && u == nil {
			role := users.UserRoleMember
			if count, err := s.userRepo.CountUsers(ctx); err == nil && count == 0 {
				role = users.UserRoleOwner
			}
			u = &users.User{
				ID:           uuid.New().String(),
				Email:        email,
				PasswordHash: "oauth-login-no-password",
				Role:         role,
				IsActive:     true,
				CreatedAt:    time.Now(),
				UpdatedAt:    time.Now(),
			}
			if err := s.userRepo.CreateUser(ctx, u); err != nil {
				users.FirstUserSetupLock.Unlock()
				return "", "", nil, errors.New("failed to create user account from oauth: " + err.Error())
			}
		}
		users.FirstUserSetupLock.Unlock()
		if err != nil && u == nil {
			return "", "", nil, err
		}
	}
	token, err := s.tokenService.GenerateToken(u)
	if err != nil {
		return "", "", nil, errors.New("failed generating token")
	}
	refreshToken, err := s.tokenService.GenerateRefreshToken(u)
	if err != nil {
		return "", "", nil, errors.New("failed generating refresh token")
	}
	uCopy := *u
	uCopy.PasswordHash = ""
	return token, refreshToken, &uCopy, nil
}

func (s *OAuthService) Setup2FA(ctx context.Context, userID, email string) (*TwoFASetupResponse, error) {
	secret, err := GenerateTOTPSecret()
	if err != nil {
		return nil, errors.New("failed generating totp secret")
	}
	recoveryCodes, err := GenerateRecoveryCodes(8)
	if err != nil {
		return nil, errors.New("failed generating recovery codes")
	}
	s.pendingTOTP.Store(userID, secret)
	s.pendingRecovery.Store(userID, recoveryCodes)

	return &TwoFASetupResponse{
		QRCodeURI:     GenerateTOTPQRUri(email, secret),
		RecoveryCodes: recoveryCodes,
	}, nil
}

func (s *OAuthService) Verify2FA(ctx context.Context, userID, passcode string) error {
	secretAny, ok := s.pendingTOTP.Load(userID)
	if !ok {
		return errors.New("totp setup has not been initiated or has expired")
	}
	secret := secretAny.(string)

	if !ValidateTOTP(secret, passcode) {
		return errors.New("invalid 6-digit totp verification code")
	}

	recoveryAny, ok := s.pendingRecovery.Load(userID)
	if !ok {
		return errors.New("recovery codes missing")
	}
	recoveryCodes, ok := recoveryAny.([]string)
	if !ok {
		return errors.New("invalid recovery codes format")
	}

	err := s.oauthRepo.UpdateUserTOTP(ctx, userID, true, secret, recoveryCodes)
	if err == nil {
		s.pendingTOTP.Delete(userID)
		s.pendingRecovery.Delete(userID)
	}
	return err
}

func (s *OAuthService) Validate2FA(ctx context.Context, userID, passcode string) error {
	secret, _, err := s.oauthRepo.GetUserTOTPSecret(ctx, userID)
	if err != nil {
		return errors.New("failed to get totp secret")
	}
	if secret == "" {
		return errors.New("2fa is not enabled")
	}
	if !ValidateTOTP(secret, passcode) {
		return ErrInvalidPasscode
	}
	return nil
}

func (s *OAuthService) Disable2FA(ctx context.Context, userID string) error {
	return s.oauthRepo.UpdateUserTOTP(ctx, userID, false, "", nil)
}
