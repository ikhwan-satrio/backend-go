package database

import (
	"backend-go/internal/logging"
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestDBLoggerTraceSymbols(t *testing.T) {
	var buf bytes.Buffer
	l := newDBLoggerWithWriter(&buf)

	l.Trace(context.Background(), time.Now(), func() (string, int64) {
		return "SELECT 1", 1
	}, nil)
	if !strings.Contains(buf.String(), "✓") || !strings.Contains(buf.String(), logging.Green) {
		t.Fatalf("expected green checkmark for successful query, got %q", buf.String())
	}

	buf.Reset()
	l.Trace(context.Background(), time.Now(), func() (string, int64) {
		return "SELECT * FROM missing", 0
	}, errors.New("no such table: missing"))
	if !strings.Contains(buf.String(), "✗") || !strings.Contains(buf.String(), logging.Red) {
		t.Fatalf("expected red cross for failed query, got %q", buf.String())
	}
}
