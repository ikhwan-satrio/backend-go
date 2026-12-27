package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestClassifyLogLine(t *testing.T) {
	tests := []struct {
		name string
		line string
		want tuiLogKind
	}{
		{
			name: "db success",
			line: "2026/12/27 00:00:00 \x1b[36m[DB]\x1b[0m \x1b[32m✓\x1b[0m 1.2ms rows=1 | SELECT 1",
			want: tuiDBSuccess,
		},
		{
			name: "db error",
			line: "2026/12/27 00:00:00 \x1b[36m[DB]\x1b[0m \x1b[31m✗\x1b[0m 1.2ms rows=0 | SELECT 1 | error: boom",
			want: tuiDBError,
		},
		{
			name: "db slow",
			line: "2026/12/27 00:00:00 \x1b[36m[DB]\x1b[0m \x1b[33m✓\x1b[0m 250ms rows=1 | SELECT 1 | slow",
			want: tuiDBWarn,
		},
		{
			name: "db warn",
			line: "2026/12/27 00:00:00 \x1b[36m[DB]\x1b[0m \x1b[33m!\x1b[0m warning",
			want: tuiDBWarn,
		},
		{
			name: "db info",
			line: "2026/12/27 00:00:00 \x1b[36m[DB]\x1b[0m \x1b[36mi\x1b[0m slow query log",
			want: tuiDBInfo,
		},
		{
			name: "other",
			line: "2026/12/27 00:00:00 \x1b[94m[HTTP]\x1b[0m request",
			want: tuiOther,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classifyLogLine(tt.line); got != tt.want {
				t.Fatalf("classifyLogLine() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTuiFilters(t *testing.T) {
	if !filterAll.matches(tuiOther) || !filterAll.matches(tuiDBError) {
		t.Fatal("filterAll should match every kind")
	}
	if !filterDBSuccess.matches(tuiDBSuccess) || filterDBSuccess.matches(tuiDBError) {
		t.Fatal("filterDBSuccess should only match success")
	}
	if !filterDBError.matches(tuiDBError) || filterDBError.matches(tuiDBSuccess) {
		t.Fatal("filterDBError should only match errors")
	}
	if !filterGeneral.matches(tuiOther) || filterGeneral.matches(tuiDBInfo) {
		t.Fatal("filterGeneral should only match non-DB lines")
	}
}

func TestWatchTUIRender(t *testing.T) {
	ui := &watchTUI{filter: filterDBError}
	ui.addLine("2026/12/27 00:00:00 \x1b[36m[DB]\x1b[0m \x1b[32m✓\x1b[0m 1.2ms rows=1 | SELECT ok")
	ui.addLine("2026/12/27 00:00:00 \x1b[36m[DB]\x1b[0m \x1b[31m✗\x1b[0m 1.2ms rows=0 | SELECT fail")

	var out bytes.Buffer
	ui.render(&out)
	rendered := out.String()
	if !strings.Contains(rendered, "filter: DB error") {
		t.Fatalf("expected active filter label, got %q", rendered)
	}
	if !strings.Contains(rendered, "SELECT fail") {
		t.Fatalf("expected error log line, got %q", rendered)
	}
	if strings.Contains(rendered, "SELECT ok") {
		t.Fatalf("success line should be filtered out, got %q", rendered)
	}
}
