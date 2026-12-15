package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/GRIDAPPSD/ieee-2030_5-core-go/pkg/sep2"
	"github.com/GRIDAPPSD/ieee-2030_5-server-go/internal/dercontrol"
)

// #1340: auditLog is the one place a client-shaped value is escaped, so a
// caller that hands it raw text, a slice or an error cannot forge a line.

// captureAudit lives in this package because the tests of unexported log
// builders need it; the handler_test helpers cannot be imported from here.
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
		{"stringer", loggedStringer(evil), want},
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

// The JSON handler escapes a raw line break itself, so the proof is the
// decoded value: it must hold the two-character escape, not a line break.
func TestAuditLog_LineBreaksAreEscapedBeforeTheHandler(t *testing.T) {
	raw, rec := captureAudit(t, []any{"k", "x\ny\rz"})
	if got := rec["k"]; got != `x\ny\rz` {
		t.Errorf("k = %#v, want the escaped form x\\ny\\rz", got)
	}
	if strings.ContainsAny(strings.TrimSuffix(raw, "\n"), "\r\n") {
		t.Errorf("raw line holds a line break: %q", raw)
	}
}

// requested_w and encoded_w are numeric arrays that log consumers sum, and a
// duration is a number of nanoseconds; neither may become a string.
func TestAuditLog_NonTextValuesKeepTheirType(t *testing.T) {
	_, rec := captureAudit(t, []any{"watts", []float64{40000, 12.5}, "took", 2 * time.Second})
	watts, ok := rec["watts"].([]any)
	if !ok || len(watts) != 2 || watts[0] != float64(40000) || watts[1] != 12.5 {
		t.Errorf("watts = %#v, want the JSON array [40000, 12.5]", rec["watts"])
	}
	if rec["took"] != float64(2*time.Second) {
		t.Errorf("took = %#v, want the number %v", rec["took"], float64(2*time.Second))
	}
}

func TestAuditLog_AttrElementsAreEscaped(t *testing.T) {
	_, rec := captureAudit(t, []any{
		slog.String("a", "x\ny"),
		slog.Any("b", errors.New("e\nf")),
		slog.Int("n", 3),
		"k", "p\nq",
	})
	for k, want := range map[string]any{"a": `x\ny`, "b": `e\nf`, "n": float64(3), "k": `p\nq`} {
		if rec[k] != want {
			t.Errorf("%s = %#v, want %#v", k, rec[k], want)
		}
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

// A control's curve link reaches the line through dercontrol.LogAttrs, so
// the catalog must hand the href over raw for auditLog to escape once.
func TestAuditLog_CurveHrefIsEscapedOnce(t *testing.T) {
	base := &sep2.DERControlBase{OpModFreqWatt: &sep2.DERCurveLink{Href: "/dc/a\nb"}}
	var l derControlLog
	for _, a := range dercontrol.LogAttrs(base) {
		l.add(a.Key, a.Value)
	}
	_, rec := captureAudit(t, l.attrs)
	if rec["curve"] != `/dc/a\nb` {
		t.Errorf("curve = %#v, want one escape", rec["curve"])
	}
}
