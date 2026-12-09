// Command copilot answers questions about production incidents.
//
//	copilot ask [--model M] [--max-tokens N] [--timeout D] "<question>"
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/toporoff/incident-copilot/internal/config"
	"github.com/toporoff/incident-copilot/internal/llmclient"
	"github.com/toporoff/incident-copilot/internal/logging"
)

// Exit codes.
const (
	exitOK    = 0
	exitError = 1 // runtime failure (config, API, not implemented)
	exitUsage = 2 // bad command line
)

const usage = `usage: copilot ask [flags] "<question>"

Flags must come before the question.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, os.Getenv))
}

// run is main without process globals, so it can be tested and its defers run
// before os.Exit.
func run(args []string, stdout, stderr io.Writer, getenv func(string) string) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	switch args[0] {
	case "ask":
		return runAsk(args[1:], stdout, stderr, getenv)
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return exitOK
	default:
		fmt.Fprintf(stderr, "copilot: unknown command %q\n%s", args[0], usage)
		return exitUsage
	}
}

type askOptions struct {
	Model     string
	MaxTokens int
	Timeout   time.Duration
	Question  string
}

// parseAsk parses the arguments after "ask". It returns flag.ErrHelp for -h.
func parseAsk(args []string, stderr io.Writer) (askOptions, error) {
	var o askOptions
	fs := flag.NewFlagSet("ask", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, usage, "\n")
		fs.PrintDefaults()
	}
	fs.StringVar(&o.Model, "model", "claude-haiku-5-5", "model ID")
	fs.IntVar(&o.MaxTokens, "max-tokens", 1024, "maximum output tokens")
	fs.DurationVar(&o.Timeout, "timeout", 60*time.Second, "overall deadline for the call, including retries")
	if err := fs.Parse(args); err != nil {
		return askOptions{}, err
	}

	switch {
	case fs.NArg() != 1:
		return askOptions{}, fmt.Errorf("expected exactly one question argument, got %d (flags go before the question)", fs.NArg())
	case fs.Arg(0) == "":
		return askOptions{}, errors.New("question must not be empty")
	case o.Model == "":
		return askOptions{}, errors.New("--model must not be empty")
	case o.MaxTokens <= 0:
		return askOptions{}, fmt.Errorf("--max-tokens must be > 0, got %d", o.MaxTokens)
	case o.Timeout <= 0:
		return askOptions{}, fmt.Errorf("--timeout must be > 0, got %s", o.Timeout)
	}
	o.Question = fs.Arg(0)
	return o, nil
}

func runAsk(args []string, stdout, stderr io.Writer, getenv func(string) string) int {
	opts, err := parseAsk(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return exitOK
	}
	if err != nil {
		fmt.Fprintf(stderr, "copilot ask: %v\n", err)
		return exitUsage
	}

	logger, err := logging.New(stderr, getenv("COPILOT_LOG_LEVEL"))
	if err != nil {
		fmt.Fprintf(stderr, "copilot: %v\n", err)
		return exitError
	}
	cfg, err := config.Load(getenv)
	if err != nil {
		fmt.Fprintf(stderr, "copilot: %v (export it, e.g. from .env; see .env.example)\n", err)
		return exitError
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	client := llmclient.New(cfg.BaseURL, cfg.APIKey(), llmclient.WithLogger(logger))
	resp, err := client.Generate(ctx, llmclient.Request{
		Model:     opts.Model,
		Prompt:    opts.Question,
		MaxTokens: opts.MaxTokens,
	})
	if err != nil {
		fmt.Fprintf(stderr, "copilot: generate: %v\n", err)
		return exitError
	}

	fmt.Fprintln(stdout, resp.Text)
	fmt.Fprintf(stderr, "tokens in=%d out=%d cache_read=%d cache_write=%d cost=$%.6f latency=%s attempts=%d\n",
		resp.Usage.InputTokens, resp.Usage.OutputTokens,
		resp.Usage.CacheReadTokens, resp.Usage.CacheWriteTokens,
		resp.CostUSD, resp.Latency.Round(time.Millisecond), resp.Attempts)
	return exitOK
}
