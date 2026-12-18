package sep2adminplane_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/GRIDAPPSD/ieee-2030_5-core-go/pkg/sep2"
	"github.com/GRIDAPPSD/ieee-2030_5-server-go/internal/dercontrol"
	"github.com/GRIDAPPSD/ieee-2030_5-server-go/pkg/store"
	"github.com/GRIDAPPSD/ieee-2030_5-server-go/pkg/store/memory"
)

func TestEmbeddedPlaneMountsDeviceProfilesAndControlRoutes(t *testing.T) {
	p := newPlane(t, baseConfig())
	for _, want := range []string{
		"GET /api/device-profiles",
		"PUT /api/device-profiles/{lfdi}",
		"GET /api/der/controls",
	} {
		if !slices.Contains(p.Patterns(), want) {
			t.Errorf("embedded plane does not mount %q", want)
		}
	}

	// The route answers, not only the pattern: a mounted route over a nil
	// store would 404 or panic.
	if w := send(p, http.MethodGet, "/api/device-profiles", "", true); w.Code != http.StatusOK {
		t.Errorf("GET /api/device-profiles = %d %s, want 200", w.Code, w.Body)
	}
	// An unknown device is the handler's own 404 JSON error; an unmounted
	// route is the mux's plain "404 page not found".
	w := send(p, http.MethodGet, "/api/der/controls?device=ABCDEF0123456789ABCDEF0123456789ABCDEF01", "", true)
	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "device not found") {
		t.Errorf("GET /api/der/controls = %d %s, want the handler's device-not-found error", w.Code, w.Body)
	}
}

func TestEmbeddedPlaneReportsCCM8ByDefault(t *testing.T) {
	w := send(newPlane(t, baseConfig()), http.MethodGet, "/dashboard/data", "", true)
	var body struct {
		TLSMode string `json:"tlsMode"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != http.StatusOK {
		t.Fatalf("GET /dashboard/data = %d %s (err %v)", w.Code, w.Body, err)
	}
	if body.TLSMode != "CCM-8" {
		t.Errorf("tlsMode = %q, want %q", body.TLSMode, "CCM-8")
	}
}

func TestEmbeddedPlaneReportsConfiguredTLSMode(t *testing.T) {
	cfg := baseConfig()
	cfg.TLSMode = "CCM-8 (proxy)"
	w := send(newPlane(t, cfg), http.MethodGet, "/dashboard/data", "", true)
	var body struct {
		TLSMode string `json:"tlsMode"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != http.StatusOK {
		t.Fatalf("GET /dashboard/data = %d %s (err %v)", w.Code, w.Body, err)
	}
	if body.TLSMode != "CCM-8 (proxy)" {
		t.Errorf("tlsMode = %q, want the configured value", body.TLSMode)
	}
}

func TestEmbeddedPlaneUsesSuppliedDeviceProfiles(t *testing.T) {
	profiles := memory.NewDeviceProfileStore()
	if err := profiles.Put(context.Background(), store.DeviceProfile{LFDI: "ABCDEF0123456789ABCDEF0123456789ABCDEF01", Name: "Roof PV"}); err != nil {
		t.Fatalf("seed profile: %v", err)
	}
	cfg := baseConfig()
	cfg.DeviceProfiles = profiles
	w := send(newPlane(t, cfg), http.MethodGet, "/api/device-profiles", "", true)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Roof PV") {
		t.Errorf("GET /api/device-profiles = %d %s, want 200 holding the seeded profile", w.Code, w.Body)
	}
}

func TestEmbeddedPlaneTreatsTypedNilDeviceProfilesAsUnset(t *testing.T) {
	cfg := baseConfig()
	cfg.DeviceProfiles = (*memory.DeviceProfileStore)(nil)
	if w := send(newPlane(t, cfg), http.MethodGet, "/api/device-profiles", "", true); w.Code != http.StatusOK {
		t.Errorf("GET /api/device-profiles with a typed-nil store = %d %s, want 200 over the default", w.Code, w.Body)
	}
}

func TestEmbeddedPlaneBlankTLSModeFallsBackAndConfiguredIsTrimmed(t *testing.T) {
	for _, tc := range []struct{ set, want string }{
		{"   ", "CCM-8"},
		{"  CCM-8 (proxy) ", "CCM-8 (proxy)"},
	} {
		cfg := baseConfig()
		cfg.TLSMode = tc.set
		w := send(newPlane(t, cfg), http.MethodGet, "/dashboard/data", "", true)
		var body struct {
			TLSMode string `json:"tlsMode"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != http.StatusOK {
			t.Fatalf("GET /dashboard/data = %d %s (err %v)", w.Code, w.Body, err)
		}
		if body.TLSMode != tc.want {
			t.Errorf("TLSMode %q: tlsMode = %q, want %q", tc.set, body.TLSMode, tc.want)
		}
	}
}

func TestEmbeddedReadOnlyPlaneMountsDeviceProfileRead(t *testing.T) {
	cfg := baseConfig()
	cfg.ReadOnly = true
	p := newPlane(t, cfg)
	if !slices.Contains(p.Patterns(), "GET /api/device-profiles") {
		t.Errorf("a ReadOnly plane does not mount GET /api/device-profiles")
	}
	if w := send(p, http.MethodGet, "/api/device-profiles", "", true); w.Code != http.StatusOK {
		t.Errorf("ReadOnly GET /api/device-profiles = %d %s, want 200", w.Code, w.Body)
	}
	if slices.Contains(p.Patterns(), "PUT /api/device-profiles/{lfdi}") {
		t.Errorf("a ReadOnly plane mounts the profile write")
	}
}

// A control written straight to the store has no lifecycle record, as the
// bridge's controls do. The list shows it, marked, with no invented origin.
func TestEmbeddedReadOnlyPlaneListsControlsWithoutLifecycleRecord(t *testing.T) {
	cfg := baseConfig()
	cfg.ReadOnly = true
	ctx := context.Background()
	if err := cfg.Stores.EndDevices.Create(ctx, "1", sep2.EndDevice{SFDI: "111", LFDI: "AA"}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().Unix()
	seed := func(id string, lifecycle *dercontrol.LifecycleRecord) {
		ctrl := sep2.DERControl{}
		ctrl.Interval = &sep2.DateTimeInterval{Start: now - 10, Duration: 3600}
		ctrl.MRID = "MRID-" + id
		ctrl.Href = "/edev/1/fsa/1/derp/1/derc/" + id
		if err := cfg.Stores.DERControls.Create(ctx, "1/1/1", id, ctrl); err != nil {
			t.Fatal(err)
		}
		if lifecycle != nil {
			if err := cfg.Stores.DERControlLifecycles.Create(ctx, "1/1/1", id, *lifecycle); err != nil {
				t.Fatal(err)
			}
		}
	}
	seed("ext", nil)
	seed("rec", &dercontrol.LifecycleRecord{})

	w := send(newPlane(t, cfg), http.MethodGet, "/api/der/controls?device=1", "", true)
	var body struct {
		Controls []struct {
			MRID             string `json:"mRID"`
			Origin           string `json:"origin"`
			IssuedExternally bool   `json:"issuedExternally"`
			EventStatus      struct {
				Status string `json:"status"`
			} `json:"eventStatus"`
		} `json:"controls"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != http.StatusOK {
		t.Fatalf("GET /api/der/controls = %d %s (err %v)", w.Code, w.Body, err)
	}
	if len(body.Controls) != 2 {
		t.Fatalf("listed %d controls, want 2: %s", len(body.Controls), w.Body)
	}
	for _, c := range body.Controls {
		switch c.MRID {
		case "MRID-ext":
			if !c.IssuedExternally || c.Origin != "" || c.EventStatus.Status != "active" {
				t.Errorf("external control = %+v, want issuedExternally, empty origin, active", c)
			}
		case "MRID-rec":
			if c.IssuedExternally || c.Origin != "admin" {
				t.Errorf("recorded control = %+v, want not external and origin admin", c)
			}
		default:
			t.Errorf("unexpected control %q", c.MRID)
		}
	}
}
