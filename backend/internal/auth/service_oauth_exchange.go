package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type oauthConfig struct {
	AuthURLBuilder  func(p *OAuthProviderConfig, state string) string
	TokenURLBuilder func(p *OAuthProviderConfig) string
	UserURLBuilder  func(p *OAuthProviderConfig) string
	ExchangeFunc    func(client *http.Client, p *OAuthProviderConfig, code string) (string, bool, error)
}

func (cfg oauthConfig) doExchange(client *http.Client, p *OAuthProviderConfig, code string) (string, bool, error) {
	if cfg.ExchangeFunc != nil {
		return cfg.ExchangeFunc(client, p, code)
	}
	tokenURL := cfg.TokenURLBuilder(p)
	userURL := cfg.UserURLBuilder(p)

	values := url.Values{
		"client_id": {p.ClientID}, "client_secret": {p.ClientSecret},
		"code": {code}, "grant_type": {"authorization_code"}, "redirect_uri": {p.RedirectURI},
	}
	req, _ := http.NewRequest("POST", tokenURL, strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	return executeOAuthFlow(client, req, userURL, func(r io.Reader) (string, bool, error) {
		return parseOAuthUserInfo(p.ProviderName, r)
	})
}

func parseOAuthUserInfo(providerName string, r io.Reader) (string, bool, error) {
	var userInfo struct {
		Email         string `json:"email"`
		EmailVerified *bool  `json:"email_verified"`
		Verified      *bool  `json:"verified"`
		ConfirmedAt   string `json:"confirmed_at"`
	}
	b, _ := io.ReadAll(r)
	if err := json.Unmarshal(b, &userInfo); err == nil && userInfo.Email != "" {
		verified := false
		if userInfo.EmailVerified != nil {
			verified = *userInfo.EmailVerified
		} else if userInfo.Verified != nil {
			verified = *userInfo.Verified
		} else if normalizeProviderName(providerName) == "gitlab" && strings.TrimSpace(userInfo.ConfirmedAt) != "" {
			verified = true
		}
		return userInfo.Email, verified, nil
	}
	return "", false, fmt.Errorf("could not extract email from %s user info", providerName)
}

var providerConfigs = map[string]oauthConfig{
	"github": {
		AuthURLBuilder: func(p *OAuthProviderConfig, state string) string {
			return fmt.Sprintf("https://github.com/login/oauth/authorize?client_id=%s&redirect_uri=%s&scope=user:email&state=%s",
				url.QueryEscape(p.ClientID), url.QueryEscape(p.RedirectURI), url.QueryEscape(state))
		},
		ExchangeFunc: exchangeGitHub,
	},
	"gitlab": {
		AuthURLBuilder: func(p *OAuthProviderConfig, state string) string {
			base := p.BaseURL
			if base == "" {
				base = "https://gitlab.com"
			}
			return fmt.Sprintf("%s/oauth/authorize?client_id=%s&redirect_uri=%s&response_type=code&scope=read_user+openid+profile+email&state=%s",
				strings.TrimRight(base, "/"), url.QueryEscape(p.ClientID), url.QueryEscape(p.RedirectURI), url.QueryEscape(state))
		},
		TokenURLBuilder: func(p *OAuthProviderConfig) string {
			base := p.BaseURL
			if base == "" {
				base = "https://gitlab.com"
			}
			return strings.TrimRight(base, "/") + "/oauth/token"
		},
		UserURLBuilder: func(p *OAuthProviderConfig) string {
			base := p.BaseURL
			if base == "" {
				base = "https://gitlab.com"
			}
			return strings.TrimRight(base, "/") + "/api/v4/user"
		},
	},
	"google": {
		AuthURLBuilder: func(p *OAuthProviderConfig, state string) string {
			return fmt.Sprintf("https://accounts.google.com/o/oauth2/v2/auth?client_id=%s&redirect_uri=%s&response_type=code&scope=openid+email+profile&state=%s",
				url.QueryEscape(p.ClientID), url.QueryEscape(p.RedirectURI), url.QueryEscape(state))
		},
		TokenURLBuilder: func(p *OAuthProviderConfig) string { return "https://oauth2.googleapis.com/token" },
		UserURLBuilder:  func(p *OAuthProviderConfig) string { return "https://openidconnect.googleapis.com/v1/userinfo" },
	},
	"microsoft": {
		AuthURLBuilder: func(p *OAuthProviderConfig, state string) string {
			tenant := p.Tenant
			if tenant == "" {
				tenant = "common"
			}
			return fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/authorize?client_id=%s&redirect_uri=%s&response_type=code&scope=openid+email+profile&state=%s",
				url.PathEscape(tenant), url.QueryEscape(p.ClientID), url.QueryEscape(p.RedirectURI), url.QueryEscape(state))
		},
		TokenURLBuilder: func(p *OAuthProviderConfig) string {
			tenant := p.Tenant
			if tenant == "" {
				tenant = "common"
			}
			return fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", tenant)
		},
		UserURLBuilder: func(p *OAuthProviderConfig) string { return "https://graph.microsoft.com/oidc/userinfo" },
	},
	"discord": {
		AuthURLBuilder: func(p *OAuthProviderConfig, state string) string {
			return fmt.Sprintf("https://discord.com/api/oauth2/authorize?client_id=%s&redirect_uri=%s&response_type=code&scope=identify+email&state=%s",
				url.QueryEscape(p.ClientID), url.QueryEscape(p.RedirectURI), url.QueryEscape(state))
		},
		TokenURLBuilder: func(p *OAuthProviderConfig) string { return "https://discord.com/api/oauth2/token" },
		UserURLBuilder:  func(p *OAuthProviderConfig) string { return "https://discord.com/api/users/@me" },
	},
	"authentik": {
		AuthURLBuilder: func(p *OAuthProviderConfig, state string) string {
			return fmt.Sprintf("%s/application/o/authorize/?client_id=%s&redirect_uri=%s&response_type=code&scope=openid+email+profile&state=%s",
				strings.TrimRight(p.BaseURL, "/"), url.QueryEscape(p.ClientID), url.QueryEscape(p.RedirectURI), url.QueryEscape(state))
		},
		TokenURLBuilder: func(p *OAuthProviderConfig) string {
			return strings.TrimRight(p.BaseURL, "/") + "/application/o/token/"
		},
		UserURLBuilder: func(p *OAuthProviderConfig) string {
			return strings.TrimRight(p.BaseURL, "/") + "/application/o/userinfo/"
		},
	},
	"zitadel": {
		AuthURLBuilder: func(p *OAuthProviderConfig, state string) string {
			return fmt.Sprintf("%s/oauth/v2/authorize?client_id=%s&redirect_uri=%s&response_type=code&scope=openid+email+profile&state=%s",
				strings.TrimRight(p.BaseURL, "/"), url.QueryEscape(p.ClientID), url.QueryEscape(p.RedirectURI), url.QueryEscape(state))
		},
		TokenURLBuilder: func(p *OAuthProviderConfig) string {
			return strings.TrimRight(p.BaseURL, "/") + "/oauth/v2/token"
		},
		UserURLBuilder: func(p *OAuthProviderConfig) string {
			return strings.TrimRight(p.BaseURL, "/") + "/oidc/v1/userinfo"
		},
	},
	"clerk": {
		AuthURLBuilder: func(p *OAuthProviderConfig, state string) string {
			return fmt.Sprintf("%s/oauth/authorize?client_id=%s&redirect_uri=%s&response_type=code&scope=openid+email+profile&state=%s",
				strings.TrimRight(p.BaseURL, "/"), url.QueryEscape(p.ClientID), url.QueryEscape(p.RedirectURI), url.QueryEscape(state))
		},
		TokenURLBuilder: func(p *OAuthProviderConfig) string { return strings.TrimRight(p.BaseURL, "/") + "/oauth/token" },
		UserURLBuilder: func(p *OAuthProviderConfig) string {
			return strings.TrimRight(p.BaseURL, "/") + "/oauth/userinfo"
		},
	},
	"infomaniak": {
		AuthURLBuilder: func(p *OAuthProviderConfig, state string) string {
			return fmt.Sprintf("%s/oauth/authorize?client_id=%s&redirect_uri=%s&response_type=code&scope=openid+email+profile&state=%s",
				strings.TrimRight(p.BaseURL, "/"), url.QueryEscape(p.ClientID), url.QueryEscape(p.RedirectURI), url.QueryEscape(state))
		},
		TokenURLBuilder: func(p *OAuthProviderConfig) string { return strings.TrimRight(p.BaseURL, "/") + "/oauth/token" },
		UserURLBuilder: func(p *OAuthProviderConfig) string {
			return strings.TrimRight(p.BaseURL, "/") + "/oauth/userinfo"
		},
	},
	"bitbucket": {
		AuthURLBuilder: func(p *OAuthProviderConfig, state string) string {
			return fmt.Sprintf("https://bitbucket.org/site/oauth2/authorize?client_id=%s&response_type=code&state=%s",
				url.QueryEscape(p.ClientID), url.QueryEscape(state))
		},
		ExchangeFunc: exchangeBitbucket,
	},
}

func normalizeProviderName(name string) string {
	n := strings.ToLower(name)
	if n == "azuread" {
		return "microsoft"
	}
	return n
}

func ExchangeCode(p *OAuthProviderConfig, code string) (string, bool, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	providerName := normalizeProviderName(p.ProviderName)
	cfg, ok := providerConfigs[providerName]
	if !ok || (cfg.ExchangeFunc == nil && cfg.TokenURLBuilder == nil) {
		return "", false, fmt.Errorf("unsupported oauth provider for exchange: %s", p.ProviderName)
	}
	return cfg.doExchange(client, p, code)
}

func GetAuthorizationURL(p *OAuthProviderConfig, state string) (string, error) {
	if !p.Enabled || p.ClientID == "" {
		return "", fmt.Errorf("oauth provider %s is not enabled or configured", p.ProviderName)
	}
	providerName := normalizeProviderName(p.ProviderName)
	cfg, ok := providerConfigs[providerName]
	if !ok || cfg.AuthURLBuilder == nil {
		return "", fmt.Errorf("unsupported oauth provider: %s", p.ProviderName)
	}
	if (strings.ToLower(p.ProviderName) == "authentik" || strings.ToLower(p.ProviderName) == "zitadel" || strings.ToLower(p.ProviderName) == "clerk" || strings.ToLower(p.ProviderName) == "infomaniak") && p.BaseURL == "" {
		return "", fmt.Errorf("base url is required for %s oauth", p.ProviderName)
	}
	return cfg.AuthURLBuilder(p, state), nil
}

func executeOAuthFlow(client *http.Client, req *http.Request, userURL string, parseEmail func(io.Reader) (string, bool, error)) (string, bool, error) {
	resp, err := client.Do(req)
	if err != nil {
		return "", false, err
	}
	defer resp.Body.Close()
	var tokenResp struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil || tokenResp.AccessToken == "" {
		return "", false, fmt.Errorf("failed to get access token")
	}
	userReq, _ := http.NewRequest("GET", userURL, nil)
	userReq.Header.Set("Authorization", "Bearer "+tokenResp.AccessToken)
	userResp, err := client.Do(userReq)
	if err != nil {
		return "", false, err
	}
	defer userResp.Body.Close()
	return parseEmail(userResp.Body)
}

func exchangeGitHub(client *http.Client, p *OAuthProviderConfig, code string) (string, bool, error) {
	body, _ := json.Marshal(map[string]string{
		"client_id": p.ClientID, "client_secret": p.ClientSecret,
		"code": code, "redirect_uri": p.RedirectURI,
	})
	req, _ := http.NewRequest("POST", "https://github.com/login/oauth/access_token", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	return executeOAuthFlow(client, req, "https://api.github.com/user/emails", func(r io.Reader) (string, bool, error) {
		var emails []struct {
			Email    string `json:"email"`
			Primary  bool   `json:"primary"`
			Verified bool   `json:"verified"`
		}
		if err := json.NewDecoder(r).Decode(&emails); err == nil {
			for _, e := range emails {
				if e.Primary {
					return e.Email, e.Verified, nil
				}
			}
			if len(emails) > 0 {
				return emails[0].Email, emails[0].Verified, nil
			}
		}
		return "", false, fmt.Errorf("could not retrieve email from github")
	})
}

func exchangeBitbucket(client *http.Client, p *OAuthProviderConfig, code string) (string, bool, error) {
	values := url.Values{
		"client_id": {p.ClientID}, "client_secret": {p.ClientSecret},
		"code": {code}, "grant_type": {"authorization_code"},
	}
	req, _ := http.NewRequest("POST", "https://bitbucket.org/site/oauth2/access_token", strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	return executeOAuthFlow(client, req, "https://api.bitbucket.org/2.0/user/emails", func(r io.Reader) (string, bool, error) {
		var emailResp struct {
			Values []struct {
				Email       string `json:"email"`
				IsPrimary   bool   `json:"is_primary"`
				IsConfirmed bool   `json:"is_confirmed"`
			} `json:"values"`
		}
		if err := json.NewDecoder(r).Decode(&emailResp); err == nil {
			for _, e := range emailResp.Values {
				if e.IsPrimary {
					return e.Email, e.IsConfirmed, nil
				}
			}
		}
		return "", false, fmt.Errorf("could not retrieve email from bitbucket")
	})
}
