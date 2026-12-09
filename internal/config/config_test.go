package config_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/toporoff/incident-copilot/internal/config"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name     string
		env      map[string]string
		wantErr  error
		wantBase string
		wantKey  string
	}{
		{"missing key", map[string]string{}, config.ErrMissingAPIKey, "", ""},
		{"blank key", map[string]string{"ANTHROPIC_API_KEY": "  "}, config.ErrMissingAPIKey, "", ""},
		{"key only uses default base URL", map[string]string{"ANTHROPIC_API_KEY": "k1"}, nil, config.DefaultBaseURL, "k1"},
		{"base URL override", map[string]string{"ANTHROPIC_API_KEY": "k2", "ANTHROPIC_BASE_URL": "http://127.0.0.1:9999"}, nil, "http://127.0.0.1:9999", "k2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := config.Load(env(tt.env))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if cfg.BaseURL != tt.wantBase {
				t.Errorf("BaseURL = %q, want %q", cfg.BaseURL, tt.wantBase)
			}
			if cfg.APIKey() != tt.wantKey {
				t.Errorf("APIKey() mismatch")
			}
		})
	}
}

func TestConfigRedactsAPIKey(t *testing.T) {
	const key = "sk-ant-secret-value"
	cfg, err := config.Load(env(map[string]string{"ANTHROPIC_API_KEY": key}))
	if err != nil {
		t.Fatal(err)
	}

	jsonOut, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var logBuf bytes.Buffer
	slog.New(slog.NewJSONHandler(&logBuf, nil)).Info("cfg", "cfg", cfg)

	outputs := map[string]string{
		"%v":   fmt.Sprintf("%v", cfg),
		"%+v":  fmt.Sprintf("%+v", cfg),
		"%#v":  fmt.Sprintf("%#v", cfg),
		"%s":   fmt.Sprintf("%s", cfg),
		"&%v":  fmt.Sprintf("%v", &cfg),
		"json": string(jsonOut),
		"slog": logBuf.String(),
	}
	for name, out := range outputs {
		if strings.Contains(out, key) {
			t.Errorf("%s leaks key: %s", name, out)
		}
	}
	if !strings.Contains(outputs["%v"], "<redacted>") {
		t.Errorf("%%v = %s, want <redacted> marker", outputs["%v"])
	}
}
