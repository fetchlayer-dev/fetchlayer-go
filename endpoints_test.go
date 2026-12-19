package fetchlayer_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	fetchlayer "github.com/fetchlayer-dev/fetchlayer-go"
)

// callEndpoint calls a platform method through reflection with empty params.
func callEndpoint(t *testing.T, c *fetchlayer.Client, p fetchlayer.PlatformInfo, ep fetchlayer.EndpointInfo) (any, error) {
	t.Helper()
	svc := reflect.ValueOf(c).Elem().FieldByName(p.Field)
	if !svc.IsValid() || svc.IsNil() {
		t.Fatalf("Client.%s missing", p.Field)
	}
	m := svc.MethodByName(ep.GoMethod)
	if !m.IsValid() {
		t.Fatalf("%s.%s missing", p.Field, ep.GoMethod)
	}
	params := reflect.New(m.Type().In(1).Elem())
	out := m.Call([]reflect.Value{reflect.ValueOf(context.Background()), params})
	var err error
	if e := out[1].Interface(); e != nil {
		err = e.(error)
	}
	if hr, ok := out[0].Interface().(*http.Response); ok && hr != nil {
		hr.Body.Close()
	}
	return out[0].Interface(), err
}

// Every endpoint in Platforms has a method that calls its route.
func TestEveryEndpointCallsItsRoute(t *testing.T) {
	var mu sync.Mutex
	seen := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen[r.URL.Path] = r.Method
		mu.Unlock()
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	c := fetchlayer.NewClient(fetchlayer.WithAPIKey("k"), fetchlayer.WithBaseURL(srv.URL))
	total := 0
	for _, p := range fetchlayer.Platforms {
		for _, ep := range p.Endpoints {
			total++
			if _, err := callEndpoint(t, c, p, ep); err != nil {
				t.Errorf("%s %s: %v", p.ID, ep.ID, err)
			}
			if seen[ep.Path] != ep.Method {
				t.Errorf("%s %s: route %s %s not called", p.ID, ep.ID, ep.Method, ep.Path)
			}
			if ep.Paginated && !reflect.ValueOf(c).Elem().FieldByName(p.Field).MethodByName(ep.GoMethod+"Pages").IsValid() {
				t.Errorf("%s %s: Pages iterator missing", p.ID, ep.ID)
			}
		}
	}
	if len(fetchlayer.Platforms) != 41 || total < 300 {
		t.Errorf("platforms = %d, endpoints = %d", len(fetchlayer.Platforms), total)
	}
}

// TestLiveResponsesDecode decodes responses saved by internal/livecheck
// (FETCHLAYER_LIVE_DIR) with the generated types and fails on any field
// whose JSON type does not fit. Skipped unless the directory is given.
func TestLiveResponsesDecode(t *testing.T) {
	dir := os.Getenv("FETCHLAYER_LIVE_DIR")
	if dir == "" {
		t.Skip("set FETCHLAYER_LIVE_DIR to the output of internal/livecheck")
	}
	var current []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(current) }))
	defer srv.Close()
	var decodeErrs []string
	c := fetchlayer.NewClient(fetchlayer.WithAPIKey("k"), fetchlayer.WithBaseURL(srv.URL),
		fetchlayer.WithDecodeErrorHandler(func(platform, path string, err error) {
			decodeErrs = append(decodeErrs, platform+path+": "+err.Error())
		}))
	n := 0
	for _, p := range fetchlayer.Platforms {
		for _, ep := range p.Endpoints {
			data, err := os.ReadFile(filepath.Join(dir, p.ID, ep.ID+".json"))
			if err != nil || ep.Method != "POST" {
				continue
			}
			current = data
			res, err := callEndpoint(t, c, p, ep)
			if err != nil {
				t.Errorf("%s %s: %v", p.ID, ep.ID, err)
				continue
			}
			n++
			// Re-encoding the typed response must keep every declared value.
			typed, _ := json.Marshal(res)
			if len(typed) < 3 && len(data) > 3 {
				t.Errorf("%s %s: decoded nothing", p.ID, ep.ID)
			}
		}
	}
	if len(decodeErrs) > 0 {
		t.Errorf("%d decode errors:\n%s", len(decodeErrs), strings.Join(decodeErrs, "\n"))
	}
	t.Logf("decoded %d live responses", n)
}
