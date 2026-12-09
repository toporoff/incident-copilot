// Package llmclient is the single seam between incident-copilot and the
// Anthropic Messages API: one Generate(ctx, req) call.
//
// The request/retry/backoff/streaming loop and usage/cost accounting are
// hand-written by the owner (CLAUDE.md, Rule 1). This file only holds the
// types, constructor and stubs.
package llmclient

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// Sentinel errors callers distinguish with errors.Is.
var (
	// ErrNotImplemented is returned by stubs that the owner has not written yet.
	ErrNotImplemented = errors.New("llmclient: not implemented")
	// ErrRetriesExhausted means every allowed attempt failed with a retryable error.
	ErrRetriesExhausted = errors.New("llmclient: retries exhausted")
	// ErrClient means the API rejected the request (4xx other than 429); retrying will not help.
	ErrClient = errors.New("llmclient: client error")
)

// Request is one generation request.
type Request struct {
	Model     string
	System    string
	Prompt    string
	MaxTokens int
}

// Usage is token accounting as reported by the API.
type Usage struct {
	InputTokens      int
	OutputTokens     int
	CacheReadTokens  int
	CacheWriteTokens int
}

// Response is the result of one Generate call, across all attempts.
type Response struct {
	Text     string
	Usage    Usage
	Latency  time.Duration
	Attempts int
	CostUSD  float64
}

// Client calls the Anthropic Messages API. It holds the API key, so it
// implements String and GoString to keep the key out of logs and %v/%#v.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	logger     *slog.Logger
}

// Option configures a Client.
type Option func(*Client)

// WithHTTPClient overrides the HTTP client (e.g. a test server's client).
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

// WithLogger sets the logger used for the per-call log line.
func WithLogger(l *slog.Logger) Option {
	return func(c *Client) { c.logger = l }
}

// New returns a Client for baseURL (e.g. "https://api.anthropic.com").
func New(baseURL, apiKey string, opts ...Option) *Client {
	c := &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		// No Timeout here on purpose: per-attempt and overall deadlines
		// come from the context so they can be cancelled.
		httpClient: &http.Client{},
		logger:     slog.New(slog.DiscardHandler),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Generate sends req and returns the model's answer.
//
// TODO(owner): implement by hand (week 1).
// Scope: build and send the Messages API request, retry 429/5xx with bounded
// attempts, backoff with jitter (honour Retry-After), cancellable sleeps via
// select on ctx.Done(), optional streaming, parse usage, compute CostUSD via
// Cost, fill Latency/Attempts, and log one slog line per call.
func (c *Client) Generate(ctx context.Context, req Request) (Response, error) {
	return Response{}, ErrNotImplemented
}

// String redacts the API key.
func (c *Client) String() string {
	if c == nil {
		return "llmclient.Client(nil)"
	}
	return fmt.Sprintf("llmclient.Client{baseURL: %q, apiKey: %s}", c.baseURL, redact(c.apiKey))
}

// GoString redacts the API key for %#v, which otherwise prints unexported fields.
func (c *Client) GoString() string { return c.String() }

func redact(secret string) string {
	if secret == "" {
		return "<unset>"
	}
	return "<redacted>"
}
