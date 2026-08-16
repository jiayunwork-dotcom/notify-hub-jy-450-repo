package route

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRouteUnknownChannel(t *testing.T) {
	// A channel not enabled for the tenant must be rejected.
	cfg := TenantConfig{Tenant: "acme", RatePerMin: 10, Channels: []string{"email", "sms"}}
	if err := Check(cfg, "email"); err != nil {
		t.Fatalf("enabled channel should pass, got error: %v", err)
	}
	if err := Check(cfg, "push"); err == nil {
		t.Fatal("want error for channel not enabled, got nil")
	}
}

func TestFindUnknownTenant(t *testing.T) {
	// Looking up a tenant that is not configured must fail; a known one must match.
	cfgs := []TenantConfig{{Tenant: "acme", RatePerMin: 1, Channels: []string{"email"}}}
	got, err := Find(cfgs, "acme")
	if err != nil || got.Tenant != "acme" {
		t.Fatalf("want acme config, got %+v err %v", got, err)
	}
	if _, err := Find(cfgs, "nobody"); err == nil {
		t.Fatal("want error for unknown tenant, got nil")
	}
	// An empty config list also reports unknown tenant.
	if _, err := Find(nil, "acme"); err == nil {
		t.Fatal("want error for empty config list, got nil")
	}
}

func TestLoadConfigBadRow(t *testing.T) {
	dir := t.TempDir()

	// A row with the wrong number of fields must be rejected.
	bad := filepath.Join(dir, "bad.csv")
	if err := os.WriteFile(bad, []byte("tenant,rate_per_min,channels\nacme,1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(bad); err == nil {
		t.Fatal("want error for row with wrong field count, got nil")
	}

	// A non-numeric rate must be rejected.
	badRate := filepath.Join(dir, "badrate.csv")
	if err := os.WriteFile(badRate, []byte("tenant,rate_per_min,channels\nacme,fast,email\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(badRate); err == nil {
		t.Fatal("want error for non-numeric rate, got nil")
	}

	// A valid file with BOM, header and '|' channels parses correctly.
	good := filepath.Join(dir, "good.csv")
	content := "\xef\xbb\xbftenant,rate_per_min,channels\nacme,2,email|sms\nbeta,60,push\n"
	if err := os.WriteFile(good, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfgs, err := LoadConfig(good)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfgs) != 2 {
		t.Fatalf("want 2 tenants, got %d", len(cfgs))
	}
	if cfgs[0].Tenant != "acme" || cfgs[0].RatePerMin != 2 || len(cfgs[0].Channels) != 2 {
		t.Fatalf("unexpected first config: %+v", cfgs[0])
	}
}
