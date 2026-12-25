package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"codedock/backend/internal/config"
	"codedock/backend/internal/users"
)

type TokenService struct {
	secretKey        []byte
	refreshSecretKey []byte
}

func NewTokenService() (*TokenService, error) {
	cfg := config.Get()
	secret := cfg.Security.JWTSecret
	if secret == "" {
		return nil, errors.New("CODEDOCK_JWT_SECRET environment variable is required")
	}
	refreshSecret := cfg.Security.RefreshSecret
	if refreshSecret == "" {
		refreshSecret = secret
	}
	return &TokenService{
		secretKey:        []byte(secret),
		refreshSecretKey: []byte(refreshSecret),
	}, nil
}

func (ts *TokenService) GenerateToken(u *users.User) (string, error) {
	if u == nil {
		return "", errors.New("user cannot be nil when generating token")
	}
	claims := jwt.MapClaims{
		"sub":           u.ID,
		"email":         u.Email,
		"role":          u.Role,
		"emailVerified": u.EmailVerified,
		"totpEnabled":   u.TOTPEnabled,
		"exp":           time.Now().Add(72 * time.Hour).Unix(),
		"iat":           time.Now().Unix(),
		"iss":           "codedock-auth",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(ts.secretKey)
}

func (ts *TokenService) ValidateToken(tokenStr string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method: must be HS256")
		}
		return ts.secretKey, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims or signature")
	}
	return claims, nil
}

func (ts *TokenService) ValidateAccessToken(tokenStr string) (jwt.MapClaims, error) {
	return ts.ValidateToken(tokenStr)
}

func (ts *TokenService) GeneratePasswordResetToken(u *users.User) (string, error) {
	pwdHash := u.PasswordHash
	if len(pwdHash) > 10 {
		pwdHash = pwdHash[:10]
	}
	claims := jwt.MapClaims{
		"email":    u.Email,
		"pwd_hash": pwdHash,
		"exp":      time.Now().Add(1 * time.Hour).Unix(),
		"iss":      "codedock-password-reset",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(ts.secretKey)
}

func (ts *TokenService) ValidatePasswordResetToken(tokenStr string) (string, string, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method: must be HS256")
		}
		return ts.secretKey, nil
	})
	if err != nil {
		return "", "", err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", "", errors.New("invalid token claims or signature")
	}

	if iss, ok := claims["iss"].(string); !ok || iss != "codedock-password-reset" {
		return "", "", errors.New("invalid token issuer")
	}

	email, ok := claims["email"].(string)
	if !ok || email == "" {
		return "", "", errors.New("invalid token claims")
	}
	pwdHash, _ := claims["pwd_hash"].(string)
	return email, pwdHash, nil
}

func (ts *TokenService) GenerateRefreshToken(u *users.User) (string, error) {
	if u == nil {
		return "", errors.New("user cannot be nil when generating token")
	}
	pwdHash := u.PasswordHash
	if len(pwdHash) > 10 {
		pwdHash = pwdHash[:10]
	}
	claims := jwt.MapClaims{
		"sub":      u.ID,
		"pwd_hash": pwdHash,
		"exp":      time.Now().Add(7 * 24 * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
		"iss":      "codedock-refresh",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(ts.refreshSecretKey)
}

func (ts *TokenService) ValidateRefreshToken(tokenStr string) (string, string, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method: must be HS256")
		}
		return ts.refreshSecretKey, nil
	})
	if err != nil {
		return "", "", err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", "", errors.New("invalid token claims or signature")
	}

	if iss, ok := claims["iss"].(string); !ok || iss != "codedock-refresh" {
		return "", "", errors.New("invalid token issuer")
	}

	sub, ok := claims["sub"].(string)
	if !ok || sub == "" {
		return "", "", errors.New("invalid token claims")
	}
	pwdHash, _ := claims["pwd_hash"].(string)
	return sub, pwdHash, nil
}

func (ts *TokenService) GenerateEmailVerificationToken(email string) (string, error) {
	claims := jwt.MapClaims{
		"email": email,
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
		"iss":   "codedock-email-verification",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(ts.secretKey)
}

func (ts *TokenService) ValidateEmailVerificationToken(tokenStr string) (string, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, errors.New("unexpected signing method: must be HS256")
		}
		return ts.secretKey, nil
	})
	if err != nil {
		return "", err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", errors.New("invalid token claims or signature")
	}

	if iss, ok := claims["iss"].(string); !ok || iss != "codedock-email-verification" {
		return "", errors.New("invalid token issuer")
	}

	email, ok := claims["email"].(string)
	if !ok || email == "" {
		return "", errors.New("invalid token claims")
	}
	return email, nil
}
