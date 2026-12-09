// Package llmtest provides a fake Anthropic Messages API server for tests.
//
// It is scripted, not smart: request i gets modes[i] (the last mode repeats),
// so a test can say "429, 500, then 200" and assert on Requests(). It knows
// nothing about llmclient's retry logic.
package llmtest

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// Mode selects how the server answers one request.
type Mode int

const (
	// ModeOK answers 200 with a Messages API JSON body.
	ModeOK Mode = iota
	// Mode429 answers 429 rate_limit_error with a Retry-After header.
	Mode429
	// Mode500 answers 500 api_error.
	Mode500
	// ModeSlow waits SlowDelay (or until the client goes away), then answers like ModeOK.
	ModeSlow
)

// Defaults; override with options.
const (
	DefaultRetryAfter = "1" // seconds
	DefaultSlowDelay  = 2 * time.Second
	DefaultText       = "fake answer"
	DefaultInput      = 12
	DefaultOutput     = 5
)

// Server is a fake Anthropic API. It is closed automatically via t.Cleanup.
type Server struct {
	*httptest.Server

	retryAfter string
	slowDelay  time.Duration

	mu       sync.Mutex
	modes    []Mode
	requests int
}

// Option configures a Server.
type Option func(*Server)

// WithRetryAfter sets the Retry-After header value sent with 429.
func WithRetryAfter(v string) Option { return func(s *Server) { s.retryAfter = v } }

// WithSlowDelay sets how long ModeSlow waits before answering.
func WithSlowDelay(d time.Duration) Option { return func(s *Server) { s.slowDelay = d } }

// New starts a server that answers request i with modes[i]; the last mode
// repeats. With no modes, every request gets ModeOK.
func New(t testing.TB, modes []Mode, opts ...Option) *Server {
	t.Helper()
	s := &Server{
		retryAfter: DefaultRetryAfter,
		slowDelay:  DefaultSlowDelay,
		modes:      append([]Mode(nil), modes...),
	}
	for _, opt := range opts {
		opt(s)
	}
	s.Server = httptest.NewServer(http.HandlerFunc(s.handle))
	t.Cleanup(s.Close)
	return s
}

// Requests returns how many requests reached /v1/messages.
func (s *Server) Requests() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requests
}

func (s *Server) next() Mode {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.requests
	s.requests++
	switch {
	case len(s.modes) == 0:
		return ModeOK
	case i < len(s.modes):
		return s.modes[i]
	default:
		return s.modes[len(s.modes)-1]
	}
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/v1/messages" || r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	// Drain the body: net/http only notices a client disconnect (and cancels
	// r.Context()) once the handler has consumed the request body.
	if _, err := io.Copy(io.Discard, r.Body); err != nil {
		return
	}
	switch s.next() {
	case ModeOK:
		writeOK(w)
	case Mode429:
		w.Header().Set("Retry-After", s.retryAfter)
		writeError(w, http.StatusTooManyRequests, "rate_limit_error", "fake rate limit")
	case Mode500:
		writeError(w, http.StatusInternalServerError, "api_error", "fake internal error")
	case ModeSlow:
		// Selecting on the request context keeps a cancelled client from
		// blocking Server.Close for the whole delay.
		t := time.NewTimer(s.slowDelay)
		defer t.Stop()
		select {
		case <-t.C:
			writeOK(w)
		case <-r.Context().Done():
		}
	}
}

func writeOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"id":"msg_fake","type":"message","role":"assistant","model":"fake",`+
		`"content":[{"type":"text","text":%q}],"stop_reason":"end_turn","stop_sequence":null,`+
		`"usage":{"input_tokens":%d,"output_tokens":%d,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}`,
		DefaultText, DefaultInput, DefaultOutput)
}

func writeError(w http.ResponseWriter, status int, typ, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"type":"error","error":{"type":%q,"message":%q}}`, typ, msg)
}
