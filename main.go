package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"notify-hub/internal/quota"
	"notify-hub/internal/route"
	"notify-hub/internal/template"
)

const usage = "usage: notify-hub -req requests.jsonl -templates templates.txt -config tenants.csv"

func main() {
	reqPath := flag.String("req", "", "path to requests JSONL file")
	tplPath := flag.String("templates", "", "path to key=value templates file")
	cfgPath := flag.String("config", "", "path to tenant config CSV file")
	flag.Parse()

	if *reqPath == "" || *tplPath == "" || *cfgPath == "" {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err := run(*reqPath, *tplPath, *cfgPath); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(reqPath, tplPath, cfgPath string) error {
	tl, err := template.LoadTemplates(tplPath)
	if err != nil {
		return err
	}
	cfgs, err := route.LoadConfig(cfgPath)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(reqPath)
	if err != nil {
		return fmt.Errorf("read requests: %w", err)
	}
	var reqs []quota.Request
	for i, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimPrefix(raw, "\xef\xbb\xbf"))
		if line == "" {
			continue
		}
		var r quota.Request
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			return fmt.Errorf("requests line %d: %w", i+1, err)
		}
		reqs = append(reqs, r)
	}

	res, err := quota.PlanRendered(reqs, cfgs, tl, time.Second)
	if err != nil {
		return err
	}

	fmt.Println("send plan:")
	for _, f := range res.Failures {
		fmt.Println("  [skip]", f)
	}
	fmt.Printf("stats: sent=%d dropped=%d failed=%d total=%d\n",
		res.Sent, res.Dropped, len(res.Failures), len(reqs))
	return nil
}
