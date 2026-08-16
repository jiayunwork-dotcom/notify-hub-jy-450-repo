package quota

import (
	"strings"
	"testing"
	"time"

	"notify-hub/internal/route"
)

var base = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

func TestBucketRefill(t *testing.T) {
	// A capacity-1 bucket allows the first call, denies an immediate retry,
	// and allows again after one full minute of refill.
	b := NewBucket(1)
	if !Allow(b, base, base) {
		t.Fatal("first Allow should succeed with a full bucket")
	}
	if Allow(b, base, base) {
		t.Fatal("second immediate Allow should be denied")
	}
	if !Allow(b, base.Add(time.Minute), base) {
		t.Fatal("Allow after one minute of refill should succeed")
	}
}

func TestBucketDeny(t *testing.T) {
	// A capacity-2 bucket admits exactly 2 immediate calls, then denies
	// without consuming tokens; partial refill below 1 token still denies.
	b := NewBucket(2)
	if !Allow(b, base, base) || !Allow(b, base, base) {
		t.Fatal("first two Allow calls should succeed")
	}
	if Allow(b, base, base) {
		t.Fatal("third immediate Allow should be denied")
	}
	if b.tokens != 0 {
		t.Fatalf("denied call must not consume tokens, got %v", b.tokens)
	}
	if Allow(b, base.Add(15*time.Second), base) {
		t.Fatal("0.5 refilled tokens should still be denied")
	}
}

func TestPlanEndToEnd(t *testing.T) {
	// Three requests: the first is sent, the second is dropped by the shared
	// per-tenant bucket (rate 1/min, tiny spacing), the third fails template
	// rendering due to a missing variable.
	cfgs := []route.TenantConfig{{Tenant: "acme", RatePerMin: 1, Channels: []string{"email"}}}
	tl := map[string]string{"welcome": "Hello {{name}}"}
	reqs := []Request{
		{Tenant: "acme", Channel: "email", User: "u1", Template: "welcome", Vars: map[string]string{"name": "A"}},
		{Tenant: "acme", Channel: "email", User: "u2", Template: "welcome", Vars: map[string]string{"name": "B"}},
		{Tenant: "acme", Channel: "email", User: "u3", Template: "welcome", Vars: map[string]string{}},
	}
	res, err := PlanRendered(reqs, cfgs, tl, time.Millisecond)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Sent != 1 || res.Dropped != 1 || len(res.Failures) != 2 {
		t.Fatalf("want sent=1 dropped=1 failures=2, got %+v", res)
	}
	if !strings.Contains(res.Failures[0], "rate limited") {
		t.Fatalf("first failure should be the rate limit drop, got: %q", res.Failures[0])
	}
	if !strings.Contains(res.Failures[1], "missing") {
		t.Fatalf("second failure should be the missing variable, got: %q", res.Failures[1])
	}

	// Empty input yields a zero result without error.
	empty, err := PlanRendered(nil, cfgs, tl, time.Second)
	if err != nil || empty.Sent != 0 || empty.Dropped != 0 || len(empty.Failures) != 0 {
		t.Fatalf("nil input should give zero result, got %+v err %v", empty, err)
	}
}
