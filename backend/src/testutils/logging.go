package testutils

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/TylerWon/hike-log/backend/src/logging"
)

/*
Replaces the default logger with one that writes JSON to a buffer, wrapped like the one in main.go. Restores the original
logger when the test ends.
*/
func CaptureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()

	original := slog.Default()
	t.Cleanup(func() { slog.SetDefault(original) })

	buf := &bytes.Buffer{}
	slog.SetDefault(slog.New(logging.NewCustomLogHandler(slog.NewJSONHandler(buf, nil))))
	return buf
}

// Parses the JSON log lines in buf.
func ParseLogs(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()

	var lines []map[string]any
	for _, raw := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if raw == "" {
			continue
		}
		var line map[string]any
		if err := json.Unmarshal([]byte(raw), &line); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, line)
	}
	return lines
}
