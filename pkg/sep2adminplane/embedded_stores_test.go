package sep2adminplane_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/GRIDAPPSD/ieee-2030_5-server-go/pkg/sep2adminplane"
	"github.com/GRIDAPPSD/ieee-2030_5-server-go/pkg/sep2server"
	"github.com/GRIDAPPSD/ieee-2030_5-server-go/pkg/store"
	"github.com/GRIDAPPSD/ieee-2030_5-server-go/pkg/store/memory"
)

// embeddedConfig is what an embedder writes: the stores NewStores builds,
// untouched, and no setting beyond the credential and host.
func embeddedConfig() sep2adminplane.Config {
	return sep2adminplane.Config{
		Stores:       sep2server.NewStores(),
		AdminKey:     testKey,
		AllowedHosts: []string{"localhost"},
	}
}

func TestEmbeddedPlaneMountsDeviceProfilesAndControlRoutes(t *testing.T) {
	p := newPlane(t, embeddedConfig())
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
	w := send(newPlane(t, embeddedConfig()), http.MethodGet, "/dashboard/data", "", true)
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
	cfg := embeddedConfig()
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
	cfg := embeddedConfig()
	cfg.DeviceProfiles = profiles
	w := send(newPlane(t, cfg), http.MethodGet, "/api/device-profiles", "", true)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Roof PV") {
		t.Errorf("GET /api/device-profiles = %d %s, want 200 holding the seeded profile", w.Code, w.Body)
	}
}
