// Package quota implements token-bucket rate limiting and the full planning pipeline.
package quota

import (
	"fmt"
	"time"

	"notify-hub/internal/route"
	"notify-hub/internal/template"
)

// Bucket is a token bucket refilled at capacity tokens per minute, capped at capacity.
type Bucket struct {
	capacity int
	tokens   float64
}

// NewBucket returns a bucket starting full with the given capacity.
func NewBucket(capacity int) *Bucket {
	return &Bucket{capacity: capacity, tokens: float64(capacity)}
}

// Allow refills tokens for the elapsed time between last and now (rate =
// capacity per minute), then consumes one token if available. If fewer than
// one token is available it returns false and consumes nothing.
func Allow(b *Bucket, now, last time.Time) bool {
	if elapsed := now.Sub(last); elapsed > 0 {
		b.tokens += elapsed.Minutes() * float64(b.capacity)
		if b.tokens > float64(b.capacity) {
			b.tokens = float64(b.capacity)
		}
	}
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// Request is one notification request from the JSONL input.
type Request struct {
	Tenant   string
	Channel  string
	User     string
	Template string
	Vars     map[string]string
}

// Result summarizes the planned sends.
type Result struct {
	Sent     int
	Dropped  int
	Failures []string
}

// PlanRendered runs the full pipeline over reqs: template rendering, tenant
// lookup, channel routing, then token-bucket rate limiting. Consecutive
// requests are spaced window apart on a fixed timeline starting at base;
// each tenant shares one bucket. Rendering and routing failures are recorded
// in Failures; rate-limited requests also count toward Dropped.
func PlanRendered(reqs []Request, cfgs []route.TenantConfig, tl map[string]string, window time.Duration) (Result, error) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	buckets := make(map[string]*Bucket)
	lastAllow := make(map[string]time.Time)
	var res Result
	for i, req := range reqs {
		now := base.Add(time.Duration(i) * window)
		tpl, ok := tl[req.Template]
		if !ok {
			res.Failures = append(res.Failures, fmt.Sprintf("request %d: unknown template %q", i+1, req.Template))
			continue
		}
		if _, err := template.Render(tpl, req.Vars); err != nil {
			res.Failures = append(res.Failures, fmt.Sprintf("request %d: template %q: %v", i+1, req.Template, err))
			continue
		}
		cfg, err := route.Find(cfgs, req.Tenant)
		if err != nil {
			res.Failures = append(res.Failures, fmt.Sprintf("request %d: %v", i+1, err))
			continue
		}
		if err := route.Check(cfg, req.Channel); err != nil {
			res.Failures = append(res.Failures, fmt.Sprintf("request %d: %v", i+1, err))
			continue
		}
		b := buckets[req.Tenant]
		if b == nil {
			b = NewBucket(cfg.RatePerMin)
			buckets[req.Tenant] = b
			lastAllow[req.Tenant] = base
		}
		if !Allow(b, now, lastAllow[req.Tenant]) {
			res.Failures = append(res.Failures, fmt.Sprintf("request %d: rate limited (tenant %s, channel %s)", i+1, req.Tenant, req.Channel))
			continue
		}
		lastAllow[req.Tenant] = now
		res.Sent++
	}
	return res, nil
}
