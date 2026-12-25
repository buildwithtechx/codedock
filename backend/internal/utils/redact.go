package utils

import (
	"regexp"
	"strings"
)

var redactionPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(password|secret|key|token|auth|dsn)\s*[:=]\s*["']?\*{3,}`),
	regexp.MustCompile(`:\/\/[^:@\s]+:\*{3,}@`),
	regexp.MustCompile(`["'][^"']*\*{4,}[^"']*["']`),
	regexp.MustCompile(`\*{6,}`),
}

var sensitiveEnvKeyPattern = regexp.MustCompile(`(?i)(secret|token|password|passwd|private_key|api_key|apikey|access_key|client_secret|auth_key|signing_key|encryption_key|credential|dsn|database_url|redis_url|mongo_uri|webhook_secret|session_key|jwt_key)`)

// IsSensitiveEnvKey reports whether an environment variable name likely holds a secret.
// Used to avoid redacting non-secret values like IPs, numeric IDs, or "production".
func IsSensitiveEnvKey(key string) bool {
	return sensitiveEnvKeyPattern.MatchString(strings.TrimSpace(key))
}

// RedactSecrets masks only values belonging to variables marked secret or matching
// sensitive key patterns, leaving benign values (IDs, IPs, "production", URLs) readable.
func RedactSecrets(text string, env map[string]string, isSecret map[string]bool) string {
	if text == "" || len(env) == 0 {
		return text
	}
	out := text
	for k, v := range env {
		if v == "" || len(v) < 4 {
			continue
		}
		if !(isSecret[k] || IsSensitiveEnvKey(k)) {
			continue
		}
		out = strings.ReplaceAll(out, v, "[REDACTED]")
	}
	return out
}

// HasRedactedConfiguration detects unrecoverable redacted secrets (e.g. "://***@" or "***")
// in configuration dumps, connection strings, or build logs.
func HasRedactedConfiguration(values ...string) bool {
	if len(values) == 0 {
		return false
	}
	for _, val := range values {
		trimmed := strings.TrimSpace(val)
		if trimmed == "" {
			continue
		}
		if strings.Contains(val, "://***@") || trimmed == "***" || strings.Contains(val, "=\"***\"") || strings.Contains(val, "=***") {
			return true
		}
		for _, re := range redactionPatterns {
			if re.MatchString(val) {
				return true
			}
		}
	}
	return false
}
