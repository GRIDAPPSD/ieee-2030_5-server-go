package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
)

// #1340: auditLog is the one place a client-shaped value is escaped, so a
// caller that hands it raw text, a slice or an error cannot forge a line.

type stringerVal string

func (s stringerVal) String() string { return string(s) }

func captureAudit(t *testing.T, attrs []any) (raw string, rec map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	r := httptest.NewRequest("POST", "/x", nil)
	auditLog(slog.New(slog.NewJSONHandler(&buf, nil)), r, slog.LevelWarn, "m", "ev", attrs)
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("log line is not one JSON object: %v: %q", err, buf.String())
	}
	return buf.String(), rec
}

func TestAuditLog_EscapesEveryClientValue(t *testing.T) {
	const evil = "a\r\nb\\c"
	const want = `a\r\nb\\c`
	for _, tc := range []struct {
		name string
		val  any
		want any
	}{
		{"string", evil, want},
		{"error", errors.New(evil), want},
		{"stringer", stringerVal(evil), want},
		{"string slice", []string{evil, "ok"}, []any{want, "ok"}},
		{"number", 7, float64(7)},
		{"bool", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, rec := captureAudit(t, []any{"k", tc.val})
			got := rec["k"]
			if s, ok := got.([]any); ok {
				w := tc.want.([]any)
				if len(s) != len(w) || s[0] != w[0] || s[1] != w[1] {
					t.Errorf("k = %v, want %v", got, w)
				}
				return
			}
			if got != tc.want {
				t.Errorf("k = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestAuditLog_NoCRorLFReachesTheLine(t *testing.T) {
	raw, _ := captureAudit(t, []any{"k", "x\ny\rz"})
	if strings.ContainsAny(strings.TrimSuffix(raw, "\n"), "\r\n") {
		t.Errorf("raw line holds a line break: %q", raw)
	}
}

func TestAuditLog_BuildersDoNotEscapeTwice(t *testing.T) {
	var l derControlLog
	l.add("mrid", "a\nb")
	_, rec := captureAudit(t, l.attrs)
	if rec["mrid"] != `a\nb` {
		t.Errorf("derControlLog mrid = %#v, want one escape", rec["mrid"])
	}
	var f frWriteLog
	f.add("k", "a\nb")
	_, rec = captureAudit(t, f.attrs)
	if rec["k"] != `a\nb` {
		t.Errorf("frWriteLog k = %#v, want one escape", rec["k"])
	}
}
