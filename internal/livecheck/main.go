//go:build livecheck

// Command livecheck calls each endpoint once with its documented example
// (trimmed to one small page) and saves the raw JSON for `go run
// ./internal/gen -check <dir>`, which compares it with the generated types.
// It bills one request per endpoint (more for a few priced routes), so run it
// by hand only:
//
//	FETCHLAYER_API_KEY=… go run -tags livecheck ./internal/livecheck -out /tmp/fl-live [-only twitter,reddit] [-skip-existing]
//
// Never point -out inside the repository: responses hold third-party data.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	fetchlayer "github.com/fetchlayer-dev/fetchlayer-go"
)

type spec struct {
	Paths map[string]map[string]struct {
		OperationID string `json:"operationId"`
		RequestBody *struct {
			Content map[string]struct {
				Examples map[string]struct {
					Value map[string]any `json:"value"`
				} `json:"examples"`
			} `json:"content"`
		} `json:"requestBody"`
	} `json:"paths"`
}

func main() {
	out := flag.String("out", "/tmp/fl-live", "output directory (outside the repo)")
	only := flag.String("only", "", "comma-separated platform ids")
	ops := flag.String("ops", "", "comma-separated platform/operation ids")
	skip := flag.Bool("skip-existing", false, "skip endpoints already saved")
	par := flag.Int("p", 4, "parallel requests")
	bodiesFile := flag.String("bodies", "", "JSON file: {\"platform/operation\": {request body}} replacing the examples")
	flag.Parse()
	bodies := map[string]map[string]any{}
	if *bodiesFile != "" {
		raw, err := os.ReadFile(*bodiesFile)
		if err != nil {
			panic(err)
		}
		if err := json.Unmarshal(raw, &bodies); err != nil {
			panic(err)
		}
	}
	if os.Getenv(fetchlayer.EnvAPIKey) == "" {
		fmt.Fprintln(os.Stderr, "FETCHLAYER_API_KEY is not set")
		os.Exit(1)
	}
	client := fetchlayer.NewClient(fetchlayer.WithMaxRetries(2), fetchlayer.WithUserAgent("fetchlayer-go-livecheck"))
	want := map[string]bool{}
	for _, s := range strings.Split(*only, ",") {
		if s != "" {
			want[s] = true
		}
	}
	wantOp := map[string]bool{}
	for _, s := range strings.Split(*ops, ",") {
		if s != "" {
			wantOp[s] = true
		}
	}
	type job struct {
		platform, path, id string
		body               map[string]any
	}
	var jobs []job
	for _, pl := range fetchlayer.Platforms {
		if len(want) > 0 && !want[pl.ID] {
			continue
		}
		raw, err := os.ReadFile(filepath.Join("spec", pl.ID+".json"))
		if err != nil {
			panic(err)
		}
		var s spec
		if err := json.Unmarshal(raw, &s); err != nil {
			panic(err)
		}
		for path, item := range s.Paths {
			op, ok := item["post"]
			if !ok || op.RequestBody == nil {
				continue
			}
			if len(wantOp) > 0 && !wantOp[pl.ID+"/"+op.OperationID] {
				continue
			}
			var body map[string]any
			for _, ex := range op.RequestBody.Content["application/json"].Examples {
				body = ex.Value
				break
			}
			if b, ok := bodies[pl.ID+"/"+op.OperationID]; ok {
				body = b
			}
			if body == nil {
				body = map[string]any{}
			}
			delete(body, "maxItems")
			delete(body, "maxPages")
			for _, k := range []string{"pages"} {
				if _, ok := body[k]; ok {
					body[k] = 1
				}
			}
			for _, k := range []string{"limit", "count", "maxReviews", "maxResults"} {
				if v, ok := body[k].(float64); ok && v > 20 {
					body[k] = 20
				}
			}
			jobs = append(jobs, job{pl.ID, path, op.OperationID, body})
		}
	}
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].platform+jobs[i].id < jobs[j].platform+jobs[j].id })

	var wg sync.WaitGroup
	sem := make(chan struct{}, *par)
	var mu sync.Mutex
	for _, j := range jobs {
		file := filepath.Join(*out, j.platform, j.id+".json")
		if *skip {
			if _, err := os.Stat(file); err == nil {
				continue
			}
		}
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
			defer cancel()
			start := time.Now()
			var raw json.RawMessage
			path := j.path
			for _, pl := range fetchlayer.Platforms {
				for _, ep := range pl.Endpoints {
					if pl.ID == j.platform && ep.ID == j.id {
						path = strings.TrimPrefix(ep.Path, "/"+pl.ID)
					}
				}
			}
			err := client.Call(ctx, j.platform, "POST", path, j.body, &raw)
			status := "ok"
			if err != nil {
				var apiErr *fetchlayer.Error
				if errors.As(err, &apiErr) {
					status = fmt.Sprintf("%d %s: %.160s", apiErr.StatusCode, apiErr.Code, apiErr.Message)
				} else {
					status = "error: " + err.Error()
				}
			} else {
				_ = os.MkdirAll(filepath.Dir(file), 0o700)
				_ = os.WriteFile(file, raw, 0o600)
			}
			mu.Lock()
			fmt.Printf("%-22s %-26s %5.1fs %s\n", j.platform, j.id, time.Since(start).Seconds(), status)
			mu.Unlock()
		}()
	}
	wg.Wait()
}
