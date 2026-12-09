package llmclient_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/toporoff/incident-copilot/internal/llmclient"
	"github.com/toporoff/incident-copilot/internal/llmclient/llmtest"
)

func TestGenerateStubReturnsErrNotImplemented(t *testing.T) {
	srv := llmtest.New(t, nil)
	c := llmclient.New(srv.URL, "test-key", llmclient.WithHTTPClient(srv.Client()))

	_, err := c.Generate(context.Background(), llmclient.Request{
		Model: "claude-haiku-5-5", Prompt: "hi", MaxTokens: 16,
	})
	if !errors.Is(err, llmclient.ErrNotImplemented) {
		t.Fatalf("Generate error = %v, want ErrNotImplemented", err)
	}
	if n := srv.Requests(); n != 0 {
		t.Fatalf("stub made %d requests, want 0", n)
	}
}

func TestCostStubReturnsErrNotImplemented(t *testing.T) {
	_, err := llmclient.Cost("claude-haiku-5-5", llmclient.Usage{InputTokens: 1})
	if !errors.Is(err, llmclient.ErrNotImplemented) {
		t.Fatalf("Cost error = %v, want ErrNotImplemented", err)
	}
}

func TestClientRedactsAPIKey(t *testing.T) {
	const key = "sk-ant-secret-value"
	c := llmclient.New("http://example.invalid", key)
	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		if out := fmt.Sprintf(verb, c); strings.Contains(out, key) {
			t.Errorf("%s leaks key: %s", verb, out)
		}
	}
}
