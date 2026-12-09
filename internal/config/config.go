// Package config loads runtime settings from the environment.
//
// It does not read .env: load that into the environment yourself
// (e.g. `set -a; . ./.env; set +a`), so secrets never pass through this code
// as file contents.
package config

import (
	"errors"
	"fmt"
	"strings"
)

// DefaultBaseURL is the Anthropic API endpoint used when ANTHROPIC_BASE_URL is unset.
const DefaultBaseURL = "https://api.anthropic.com"

// ErrMissingAPIKey is returned when ANTHROPIC_API_KEY is unset or blank.
var ErrMissingAPIKey = errors.New("config: ANTHROPIC_API_KEY is not set")

// Config holds runtime settings. The API key is unexported so it is not
// marshalled to JSON, and String/GoString redact it for fmt and logs.
type Config struct {
	BaseURL string
	apiKey  string
}

// Load reads settings through getenv (pass os.Getenv; tests pass a map lookup).
func Load(getenv func(string) string) (Config, error) {
	key := strings.TrimSpace(getenv("ANTHROPIC_API_KEY"))
	if key == "" {
		return Config{}, ErrMissingAPIKey
	}
	base := strings.TrimSpace(getenv("ANTHROPIC_BASE_URL"))
	if base == "" {
		base = DefaultBaseURL
	}
	return Config{BaseURL: base, apiKey: key}, nil
}

// APIKey returns the secret. Pass it only to the HTTP client; never log it.
func (c Config) APIKey() string { return c.apiKey }

// String redacts the API key.
func (c Config) String() string {
	key := "<unset>"
	if c.apiKey != "" {
		key = "<redacted>"
	}
	return fmt.Sprintf("config.Config{BaseURL: %q, APIKey: %s}", c.BaseURL, key)
}

// GoString redacts the API key for %#v, which otherwise prints unexported fields.
func (c Config) GoString() string { return c.String() }
