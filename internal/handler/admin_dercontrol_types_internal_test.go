package handler

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/GRIDAPPSD/ieee-2030_5-core-go/pkg/sep2"
	"github.com/GRIDAPPSD/ieee-2030_5-server-go/internal/dercontrol"
)

func TestControlTypeName_LegacyShapesOnlyElseCombined(t *testing.T) {
	tr, fa := true, false
	pct := sep2.PerCent(10)
	pf := &sep2.FixedPowerFactor{Displacement: 900}
	tw := &sep2.ActivePower{Value: 1}
	tests := []struct {
		name string
		base *sep2.DERControlBase
		want string
	}{
		{"nil", nil, ""},
		{"empty", &sep2.DERControlBase{}, "other"},
		{"connect pair", &sep2.DERControlBase{OpModConnect: &tr, OpModEnergize: &tr}, "connect"},
		{"disconnect pair", &sep2.DERControlBase{OpModConnect: &fa, OpModEnergize: &fa}, "disconnect"},
		{"connect alone", &sep2.DERControlBase{OpModConnect: &tr}, "combined"},
		{"energize alone", &sep2.DERControlBase{OpModEnergize: &tr}, "combined"},
		{"connect true energize false", &sep2.DERControlBase{OpModConnect: &tr, OpModEnergize: &fa}, "combined"},
		{"maxLimW", &sep2.DERControlBase{OpModMaxLimW: &pct}, "maxLimW"},
		{"fixedPFInjectW", &sep2.DERControlBase{OpModFixedPFInjectW: pf}, "fixedPFInjectW"},
		{"targetW", &sep2.DERControlBase{OpModTargetW: tw}, "targetW"},
		{"two functions", &sep2.DERControlBase{OpModMaxLimW: &pct, OpModFixedPFInjectW: pf}, "combined"},
		{"connect pair and maxLimW", &sep2.DERControlBase{OpModConnect: &tr, OpModEnergize: &tr, OpModMaxLimW: &pct}, "combined"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := dercontrol.TypeName(tc.base); got != tc.want {
				t.Errorf("TypeName = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNewDERControlView_EndedAtTheLastSecond(t *testing.T) {
	ctrl := sep2.DERControl{}
	ctrl.Interval = &sep2.DateTimeInterval{Start: 1000, Duration: 100}
	for _, tc := range []struct {
		now  int64
		want bool
	}{{1099, false}, {1100, true}, {1101, true}} {
		v := newDERControlView(dercontrol.Scope{}, ctrl, dercontrol.LifecycleRecord{}, tc.now)
		if v.Ended != tc.want {
			t.Errorf("now %d: ended = %v, want %v", tc.now, v.Ended, tc.want)
		}
	}
}

// #1155: a refused origin is a 400 refusal, not an internal error.
func TestMapIssuerError_InvalidOrigin(t *testing.T) {
	wrapped := fmt.Errorf("issue: %w", dercontrol.ErrInvalidOrigin)
	var l derControlLog
	if got := mapIssuerError(wrapped, &l); got != refuseOriginInvalid || got.status != http.StatusBadRequest || got.code != "origin_invalid" {
		t.Errorf("mapIssuerError(ErrInvalidOrigin) = %+v, want origin_invalid 400", got)
	}
	if got := mapIssuerError(errors.New("boom"), &l); got != refuseInternal {
		t.Errorf("control: an unrelated error maps to %+v, want internal", got)
	}
}

type loggedStringer string

func (s loggedStringer) String() string { return string(s) }

// A derControlLog line reaches the log with every text-bearing value type
// escaped, not only string and error (#1236); auditLog does the escaping.
func TestDERControlLogAddEscapesEveryTextType(t *testing.T) {
	var l derControlLog
	l.add("supersedes", []string{"ok", "a\nINFO forged"})
	l.add("stringer", loggedStringer("x\ny"))
	l.add("count", 3)
	_, rec := captureAudit(t, l.attrs)
	if got, _ := rec["supersedes"].([]any); len(got) != 2 || got[0] != "ok" || got[1] != `a\nINFO forged` {
		t.Errorf("[]string value = %#v, want the element escaped", rec["supersedes"])
	}
	if rec["stringer"] != `x\ny` {
		t.Errorf("Stringer value = %#v, want x\\ny escaped", rec["stringer"])
	}
	if rec["count"] != float64(3) {
		t.Errorf("control: an int stays a number, got %#v", rec["count"])
	}
}

// One word table serves every admin view; a value the table does not define
// is "unknown", never a synthesized word.
func TestEventStatusName_OneTableForEveryView(t *testing.T) {
	for _, tc := range []struct {
		s    uint8
		want string
	}{
		{sep2.EventStatusScheduled, "scheduled"},
		{sep2.EventStatusActive, "active"},
		{sep2.EventStatusCancelled, "cancelled"},
		{sep2.EventStatusCancelledWithRandomization, "cancelled"},
		{sep2.EventStatusSuperseded, "superseded"},
		{sep2.EventStatusComplete, "completed"},
		{6, "unknown"},
		{255, "unknown"},
	} {
		if got := eventStatusName(tc.s); got != tc.want {
			t.Errorf("eventStatusName(%d) = %q, want %q", tc.s, got, tc.want)
		}
		if got := eventStatusOf(&sep2.EventStatus{CurrentStatus: tc.s}).Status; got != tc.want {
			t.Errorf("flow reservation view of %d = %q, want %q", tc.s, got, tc.want)
		}
		if got := eventStatusView(sep2.EventStatus{CurrentStatus: tc.s, DateTime: 77}); got.Status != tc.want || got.CurrentStatus != tc.s || got.DateTime != 77 {
			t.Errorf("eventStatusView(%d) = %+v, want status %q, currentStatus %d, dateTime 77", tc.s, got, tc.want, tc.s)
		}
	}
}
