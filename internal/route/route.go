// Package route loads tenant configuration and validates channel routing.
package route

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// TenantConfig describes one tenant's rate limit and enabled channels.
type TenantConfig struct {
	Tenant     string
	RatePerMin int
	Channels   []string
}

// LoadConfig reads tenant config from a CSV file with header
// "tenant,rate_per_min,channels"; the channels column uses '|' to separate
// channel names. A leading UTF-8 BOM is tolerated; malformed rows are errors.
func LoadConfig(path string) ([]TenantConfig, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open config: %w", err)
	}
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	var cfgs []TenantConfig
	lineNo := 0
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			f.Close()
			return nil, fmt.Errorf("parse config %q: %w", path, err)
		}
		lineNo++
		if lineNo == 1 {
			// Tolerate a UTF-8 BOM on the header and skip the header row.
			row[0] = strings.TrimPrefix(row[0], "\xef\xbb\xbf")
			if strings.EqualFold(strings.TrimSpace(row[0]), "tenant") {
				continue
			}
		}
		if len(row) != 3 {
			f.Close()
			return nil, fmt.Errorf("config %q line %d: want 3 fields, got %d", path, lineNo, len(row))
		}
		tenant := strings.TrimSpace(row[0])
		rate, err := strconv.Atoi(strings.TrimSpace(row[1]))
		if err != nil {
			f.Close()
			return nil, fmt.Errorf("config %q line %d: bad rate_per_min %q", path, lineNo, row[1])
		}
		if tenant == "" || rate <= 0 {
			f.Close()
			return nil, fmt.Errorf("config %q line %d: empty tenant or non-positive rate", path, lineNo)
		}
		var channels []string
		for _, c := range strings.Split(row[2], "|") {
			c = strings.TrimSpace(c)
			if c != "" {
				channels = append(channels, c)
			}
		}
		if len(channels) == 0 {
			f.Close()
			return nil, fmt.Errorf("config %q line %d: no channels", path, lineNo)
		}
		cfgs = append(cfgs, TenantConfig{Tenant: tenant, RatePerMin: rate, Channels: channels})
	}
	f.Close()
	if len(cfgs) == 0 {
		return nil, fmt.Errorf("config %q contains no tenant rows", path)
	}
	return cfgs, nil
}

// Find returns the config for tenant; an unknown tenant is an error.
func Find(cfgs []TenantConfig, tenant string) (TenantConfig, error) {
	for _, c := range cfgs {
		if c.Tenant == tenant {
			return c, nil
		}
	}
	return TenantConfig{}, fmt.Errorf("unknown tenant %q", tenant)
}

// Check reports an error if channel is not enabled for the tenant.
func Check(cfg TenantConfig, channel string) error {
	for _, c := range cfg.Channels {
		if c == channel {
			return nil
		}
	}
	return fmt.Errorf("tenant %q has not enabled channel %q", cfg.Tenant, channel)
}
