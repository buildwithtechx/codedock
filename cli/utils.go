package main

import (
	"encoding/json"
	"os"
	"strings"

	"codedock/cli/client"
	"codedock/cli/config"
)

func getClient() (*client.Client, error) {
	serverURL, token, err := config.Resolve(flagProfile, flagServer, flagToken)
	if err != nil {
		return nil, err
	}
	return client.NewClient(serverURL, token), nil
}

func outputJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
