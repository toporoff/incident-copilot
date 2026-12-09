package main

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"strings"
	"testing"
	"time"
)

func TestParseAsk(t *testing.T) {
	defaults := askOptions{Model: "claude-haiku-5-5", MaxTokens: 1024, Timeout: 60 * time.Second}
	with := func(f func(*askOptions)) askOptions { o := defaults; f(&o); return o }

	tests := []struct {
		name    string
		args    []string
		want    askOptions
		wantErr bool
	}{
		{"defaults", []string{"hi"}, with(func(o *askOptions) { o.Question = "hi" }), false},
		{"all flags double dash", []string{"--model", "claude-sonnet-5-5", "--max-tokens", "64", "--timeout", "5s", "why?"},
			askOptions{Model: "claude-sonnet-5-5", MaxTokens: 64, Timeout: 5 * time.Second, Question: "why?"}, false},
		{"single dash and = form", []string{"-max-tokens=10", "q"}, with(func(o *askOptions) { o.MaxTokens = 10; o.Question = "q" }), false},
		{"no question", []string{}, askOptions{}, true},
		{"empty question", []string{""}, askOptions{}, true},
		{"two questions", []string{"a", "b"}, askOptions{}, true},
		{"flag after question", []string{"hi", "--model", "x"}, askOptions{}, true},
		{"zero max tokens", []string{"--max-tokens", "0", "q"}, askOptions{}, true},
		{"negative timeout", []string{"--timeout", "-1s", "q"}, askOptions{}, true},
		{"bad duration", []string{"--timeout", "soon", "q"}, askOptions{}, true},
		{"empty model", []string{"--model", "", "q"}, askOptions{}, true},
		{"unknown flag", []string{"--temperature", "1", "q"}, askOptions{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseAsk(tt.args, io.Discard)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseAskHelp(t *testing.T) {
	if _, err := parseAsk([]string{"-h"}, io.Discard); !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("err = %v, want flag.ErrHelp", err)
	}
}

func TestRun(t *testing.T) {
	const key = "sk-ant-secret-value"
	withKey := map[string]string{
		"ANTHROPIC_API_KEY": key,
		// Unroutable on purpose: the stub must not call it, and nothing here may reach the real API.
		"ANTHROPIC_BASE_URL": "http://127.0.0.1:1",
	}
	tests := []struct {
		name       string
		args       []string
		env        map[string]string
		wantCode   int
		wantStderr string
	}{
		{"no args", nil, withKey, exitUsage, "usage"},
		{"unknown command", []string{"frobnicate"}, withKey, exitUsage, "unknown command"},
		{"ask without question", []string{"ask"}, withKey, exitUsage, "exactly one question"},
		{"missing key", []string{"ask", "hi"}, map[string]string{}, exitError, "ANTHROPIC_API_KEY is not set"},
		{"bad log level", []string{"ask", "hi"}, map[string]string{"ANTHROPIC_API_KEY": key, "COPILOT_LOG_LEVEL": "loud"}, exitError, "COPILOT_LOG_LEVEL"},
		{"stub generate", []string{"ask", "hi"}, withKey, exitError, "not implemented"},
		{"help", []string{"ask", "-h"}, withKey, exitOK, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr, func(k string) string { return tt.env[k] })
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d (stderr: %s)", code, tt.wantCode, stderr.String())
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tt.wantStderr)
			}
			if out := stdout.String() + stderr.String(); strings.Contains(out, key) {
				t.Errorf("output leaks API key: %s", out)
			}
		})
	}
}
