// Package logging builds the process logger: JSON lines on stderr.
package logging

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
)

// New returns a JSON logger writing to w. level is the value of
// COPILOT_LOG_LEVEL: debug, info, warn or error (case-insensitive);
// empty means info.
func New(w io.Writer, level string) (*slog.Logger, error) {
	var lvl slog.Level
	if s := strings.TrimSpace(level); s != "" {
		if err := lvl.UnmarshalText([]byte(s)); err != nil {
			return nil, fmt.Errorf("logging: invalid COPILOT_LOG_LEVEL %q: %w", level, err)
		}
	}
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: lvl})), nil
}
