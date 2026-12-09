package llmtest_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/toporoff/incident-copilot/internal/llmclient/llmtest"
)

func post(t *testing.T, ctx context.Context, srv *llmtest.Server) (*http.Response, error) {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/v1/messages", strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	return srv.Client().Do(req)
}

func TestModes(t *testing.T) {
	tests := []struct {
		name           string
		mode           llmtest.Mode
		wantStatus     int
		wantRetryAfter string
		wantBody       string
	}{
		{"ok", llmtest.ModeOK, http.StatusOK, "", `"text":"fake answer"`},
		{"rate limited", llmtest.Mode429, http.StatusTooManyRequests, "7", `"rate_limit_error"`},
		{"server error", llmtest.Mode500, http.StatusInternalServerError, "", `"api_error"`},
		{"slow then ok", llmtest.ModeSlow, http.StatusOK, "", `"output_tokens":5`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := llmtest.New(t, []llmtest.Mode{tt.mode},
				llmtest.WithRetryAfter("7"), llmtest.WithSlowDelay(10*time.Millisecond))
			resp, err := post(t, context.Background(), srv)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.wantStatus)
			}
			if got := resp.Header.Get("Retry-After"); got != tt.wantRetryAfter {
				t.Errorf("Retry-After = %q, want %q", got, tt.wantRetryAfter)
			}
			if !strings.Contains(string(body), tt.wantBody) {
				t.Errorf("body %s does not contain %s", body, tt.wantBody)
			}
			if n := srv.Requests(); n != 1 {
				t.Errorf("Requests() = %d, want 1", n)
			}
		})
	}
}

func TestScriptLastModeRepeats(t *testing.T) {
	srv := llmtest.New(t, []llmtest.Mode{llmtest.Mode429, llmtest.Mode500, llmtest.ModeOK})
	want := []int{429, 500, 200, 200}
	for i, w := range want {
		resp, err := post(t, context.Background(), srv)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != w {
			t.Errorf("request %d: status = %d, want %d", i, resp.StatusCode, w)
		}
	}
	if n := srv.Requests(); n != len(want) {
		t.Errorf("Requests() = %d, want %d", n, len(want))
	}
}

func TestSlowHonoursClientCancel(t *testing.T) {
	srv := llmtest.New(t, []llmtest.Mode{llmtest.ModeSlow}, llmtest.WithSlowDelay(time.Minute))
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := post(t, ctx, srv)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("cancel took %s; slow mode did not release", d)
	}
	// Close blocks until handlers return; it must not wait out the minute.
	closeStart := time.Now()
	srv.Close()
	if d := time.Since(closeStart); d > 5*time.Second {
		t.Fatalf("Close took %s; handler ignored client disconnect", d)
	}
}

func TestUnknownPathIs404(t *testing.T) {
	srv := llmtest.New(t, nil)
	resp, err := srv.Client().Get(srv.URL + "/v1/other")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", resp.StatusCode)
	}
	if n := srv.Requests(); n != 0 {
		t.Errorf("Requests() = %d, want 0", n)
	}
}
