package fetchlayer_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	fetchlayer "github.com/fetchlayer-dev/fetchlayer-go"
	"github.com/fetchlayer-dev/fetchlayer-go/instagram"
	"github.com/fetchlayer-dev/fetchlayer-go/reddit"
	"github.com/fetchlayer-dev/fetchlayer-go/twitter"
)

type recorded struct {
	method, path, query string
	header              http.Header
	body                map[string]any
}

type fake struct {
	mu       sync.Mutex
	reqs     []recorded
	handlers []http.HandlerFunc
}

func (f *fake) get(i int) recorded {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reqs[i]
}

func (f *fake) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.reqs)
}

// newFake starts a server answering each request with the next handler (the
// last one repeats) and returns a client for it.
func newFake(t *testing.T, opts []fetchlayer.Option, handlers ...http.HandlerFunc) (*fetchlayer.Client, *fake) {
	t.Helper()
	f := &fake{handlers: handlers}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := recorded{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, header: r.Header.Clone()}
		if b, _ := io.ReadAll(r.Body); len(b) > 0 {
			if err := json.Unmarshal(b, &rec.body); err != nil {
				t.Errorf("request body is not a JSON object: %s", b)
			}
		}
		f.mu.Lock()
		f.reqs = append(f.reqs, rec)
		i := min(len(f.reqs)-1, len(f.handlers)-1)
		f.mu.Unlock()
		f.handlers[i](w, r)
	}))
	t.Cleanup(srv.Close)
	all := append([]fetchlayer.Option{
		fetchlayer.WithAPIKey("test-key"),
		fetchlayer.WithBaseURL(srv.URL),
		fetchlayer.WithMaxRetryWait(time.Second),
	}, opts...)
	return fetchlayer.NewClient(all...), f
}

func reply(status int, body string, headers ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		for i := 0; i+1 < len(headers); i += 2 {
			w.Header().Set(headers[i], headers[i+1])
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func TestCallSendsAuthBodyAndDecodes(t *testing.T) {
	c, f := newFake(t, nil, reply(200, `{"itemCount":1,"nextCursor":"c2","tweets":[{"id":"1","text":"hi","author":{"handle":"go"}}],"brandNew":true}`))
	res, err := c.Twitter.Search(context.Background(), &twitter.SearchParams{Query: fetchlayer.Ptr("golang"), Count: fetchlayer.Ptr[int64](20)})
	if err != nil {
		t.Fatal(err)
	}
	r := f.get(0)
	if r.method != "POST" || r.path != "/twitter/search" {
		t.Errorf("route = %s %s", r.method, r.path)
	}
	if got := r.header.Get("Authorization"); got != "Bearer test-key" {
		t.Errorf("Authorization = %q", got)
	}
	if ua := r.header.Get("User-Agent"); !strings.HasPrefix(ua, "fetchlayer-go/") {
		t.Errorf("User-Agent = %q", ua)
	}
	if r.body["query"] != "golang" || r.body["count"] != float64(20) {
		t.Errorf("body = %v", r.body)
	}
	if _, sent := r.body["cursor"]; sent {
		t.Error("unset optional field was sent")
	}
	if _, sent := r.body["timeoutMs"]; sent {
		t.Error("timeoutMs sent without a deadline or default")
	}
	if res.GetItemCount() != 1 || res.GetNextCursor() != "c2" || len(res.Tweets) != 1 {
		t.Fatalf("decoded %+v", res)
	}
	if res.Tweets[0].GetAuthor().GetHandle() != "go" {
		t.Error("nested getter chain failed")
	}
	if !strings.Contains(string(res.RawJSON), `"brandNew":true`) {
		t.Error("RawJSON does not hold the body")
	}
	var nilTweet *twitter.Tweet
	if nilTweet.GetAuthor().GetHandle() != "" {
		t.Error("getters must be nil-safe")
	}
}

func TestUserAgentOption(t *testing.T) {
	c, f := newFake(t, []fetchlayer.Option{fetchlayer.WithUserAgent("my-agent/1.0")}, reply(200, `{}`))
	if _, err := c.Reddit.Search(context.Background(), &reddit.SearchParams{Query: "go"}); err != nil {
		t.Fatal(err)
	}
	if ua := f.get(0).header.Get("User-Agent"); !strings.HasPrefix(ua, "my-agent/1.0 fetchlayer-go/") {
		t.Errorf("User-Agent = %q", ua)
	}
}

func TestAPIKeyFromEnvironment(t *testing.T) {
	t.Setenv(fetchlayer.EnvAPIKey, "env-key")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer env-key" {
			w.WriteHeader(401)
			return
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	defer srv.Close()
	c := fetchlayer.NewClient(fetchlayer.WithBaseURL(srv.URL))
	if _, err := c.Reddit.Search(context.Background(), &reddit.SearchParams{Query: "go"}); err != nil {
		t.Fatal(err)
	}
}

func timeoutOf(t *testing.T, f *fake) any {
	t.Helper()
	return f.get(0).body["timeoutMs"]
}

func TestTimeoutMs(t *testing.T) {
	ok := reply(200, `{}`)
	t.Run("client default", func(t *testing.T) {
		c, f := newFake(t, []fetchlayer.Option{fetchlayer.WithTimeoutMs(30000)}, ok)
		if _, err := c.Reddit.Search(context.Background(), &reddit.SearchParams{Query: "go"}); err != nil {
			t.Fatal(err)
		}
		if got := timeoutOf(t, f); got != float64(30000) {
			t.Errorf("timeoutMs = %v", got)
		}
	})
	t.Run("request value wins", func(t *testing.T) {
		c, f := newFake(t, []fetchlayer.Option{fetchlayer.WithTimeoutMs(30000)}, ok)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if _, err := c.Twitter.Search(ctx, &twitter.SearchParams{Query: fetchlayer.Ptr("x"), TimeoutMs: fetchlayer.Ptr[int64](5000)}); err != nil {
			t.Fatal(err)
		}
		if got := timeoutOf(t, f); got != float64(5000) {
			t.Errorf("timeoutMs = %v", got)
		}
	})
	t.Run("context deadline forwarded", func(t *testing.T) {
		c, f := newFake(t, nil, ok)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if _, err := c.Twitter.Search(ctx, &twitter.SearchParams{Query: fetchlayer.Ptr("x")}); err != nil {
			t.Fatal(err)
		}
		ms, _ := timeoutOf(t, f).(float64)
		if ms < 19000 || ms > 20000 {
			t.Errorf("timeoutMs = %v, want about 20000", ms)
		}
	})
	t.Run("capped to the platform maximum", func(t *testing.T) {
		c, f := newFake(t, nil, ok)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		if _, err := c.Reddit.Search(ctx, &reddit.SearchParams{Query: "go"}); err != nil {
			t.Fatal(err)
		}
		if got := timeoutOf(t, f); got != float64(55000) {
			t.Errorf("reddit timeoutMs = %v, want 55000", got)
		}
	})
	t.Run("deadline forwarding off", func(t *testing.T) {
		c, f := newFake(t, []fetchlayer.Option{fetchlayer.WithDeadlineTimeout(false)}, ok)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if _, err := c.Reddit.Search(ctx, &reddit.SearchParams{Query: "go"}); err != nil {
			t.Fatal(err)
		}
		if got := timeoutOf(t, f); got != nil {
			t.Errorf("timeoutMs = %v, want none", got)
		}
	})
}

func TestErrorDecoding(t *testing.T) {
	c, _ := newFake(t, nil, reply(400, `{"error":"query: required","status":400,"code":"invalid_input","retryable":false,"requestId":"req-1","missing":["query"]}`, "X-Request-Id", "req-1"))
	_, err := c.Reddit.Search(context.Background(), &reddit.SearchParams{})
	var apiErr *fetchlayer.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *fetchlayer.Error", err)
	}
	if apiErr.StatusCode != 400 || apiErr.Code != fetchlayer.CodeInvalidInput || apiErr.RequestID != "req-1" ||
		apiErr.Retryable || len(apiErr.Missing) != 1 || apiErr.Message != "query: required" {
		t.Errorf("error = %+v", apiErr)
	}
	if fetchlayer.ErrorCode(err) != "invalid_input" || fetchlayer.IsRetryable(err) {
		t.Error("ErrorCode / IsRetryable")
	}
	if !strings.Contains(err.Error(), "invalid_input") || !strings.Contains(err.Error(), "req-1") {
		t.Errorf("Error() = %q", err.Error())
	}
}

func TestRetries(t *testing.T) {
	busy := reply(503, `{"error":"busy","code":"accounts_unavailable","retryable":true,"requestId":"r"}`, "Retry-After", "0.01")
	t.Run("503 then success", func(t *testing.T) {
		c, f := newFake(t, nil, busy, busy, reply(200, `{"itemCount":3}`))
		res, err := c.Twitter.Search(context.Background(), &twitter.SearchParams{Query: fetchlayer.Ptr("x")})
		if err != nil {
			t.Fatal(err)
		}
		if f.count() != 3 || res.GetItemCount() != 3 {
			t.Errorf("requests = %d, itemCount = %d", f.count(), res.GetItemCount())
		}
	})
	t.Run("retryable 429 is retried", func(t *testing.T) {
		c, f := newFake(t, nil, reply(429, `{"code":"temporarily_unavailable","retryable":true}`, "Retry-After", "0"), reply(200, `{}`))
		if _, err := c.Reddit.Search(context.Background(), &reddit.SearchParams{Query: "go"}); err != nil {
			t.Fatal(err)
		}
		if f.count() != 2 {
			t.Errorf("requests = %d", f.count())
		}
	})
	t.Run("quota_exceeded follows retryable false", func(t *testing.T) {
		c, f := newFake(t, nil, reply(429, `{"code":"quota_exceeded","retryable":false}`, "Retry-After", "1"))
		_, err := c.Reddit.Search(context.Background(), &reddit.SearchParams{Query: "go"})
		if fetchlayer.ErrorCode(err) != fetchlayer.CodeQuotaExceeded || fetchlayer.IsRetryable(err) || f.count() != 1 {
			t.Errorf("err = %v, retryable = %v, requests = %d", err, fetchlayer.IsRetryable(err), f.count())
		}
	})
	t.Run("not retryable is not retried", func(t *testing.T) {
		c, f := newFake(t, nil, reply(429, `{"code":"spend_cap_reached","retryable":false}`))
		_, err := c.Reddit.Search(context.Background(), &reddit.SearchParams{Query: "go"})
		if fetchlayer.ErrorCode(err) != fetchlayer.CodeSpendCapReached || f.count() != 1 {
			t.Errorf("err = %v, requests = %d", err, f.count())
		}
	})
	t.Run("gives up after max retries", func(t *testing.T) {
		c, f := newFake(t, []fetchlayer.Option{fetchlayer.WithMaxRetries(2)}, busy)
		_, err := c.Reddit.Search(context.Background(), &reddit.SearchParams{Query: "go"})
		var apiErr *fetchlayer.Error
		if !errors.As(err, &apiErr) || apiErr.RetryAfter != 10*time.Millisecond || !fetchlayer.IsRetryable(err) {
			t.Errorf("err = %v", err)
		}
		if f.count() != 3 {
			t.Errorf("requests = %d, want 3", f.count())
		}
	})
	t.Run("Retry-After longer than the cap", func(t *testing.T) {
		c, f := newFake(t, nil, reply(503, `{"code":"time_limit","retryable":true}`, "Retry-After", "120"))
		_, err := c.Reddit.Search(context.Background(), &reddit.SearchParams{Query: "go"})
		if fetchlayer.ErrorCode(err) != fetchlayer.CodeTimeLimit || f.count() != 1 {
			t.Errorf("err = %v, requests = %d", err, f.count())
		}
	})
	t.Run("400 is not retried", func(t *testing.T) {
		c, f := newFake(t, nil, reply(400, `{"code":"invalid_input","retryable":false}`))
		_, _ = c.Reddit.Search(context.Background(), &reddit.SearchParams{Query: "go"})
		if f.count() != 1 {
			t.Errorf("requests = %d", f.count())
		}
	})
	t.Run("context cancelled while waiting", func(t *testing.T) {
		c, _ := newFake(t, nil, reply(503, `{"code":"temporarily_unavailable","retryable":true}`, "Retry-After", "0.9"))
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		start := time.Now()
		_, err := c.Reddit.Search(ctx, &reddit.SearchParams{Query: "go"})
		if err == nil || time.Since(start) > 700*time.Millisecond {
			t.Errorf("err = %v after %v", err, time.Since(start))
		}
	})
}

func TestTolerantDecoding(t *testing.T) {
	var calls int
	var mu sync.Mutex
	opt := fetchlayer.WithDecodeErrorHandler(func(platform, path string, err error) {
		mu.Lock()
		calls++
		mu.Unlock()
		if platform != "twitter" || path != "/search" {
			t.Errorf("handler got %s %s", platform, path)
		}
	})
	// itemCount should be a number: it is dropped, everything else is decoded.
	c, _ := newFake(t, []fetchlayer.Option{opt}, reply(200, `{"itemCount":"many","nextCursor":"n","tweets":[{"id":"7"}]}`))
	res, err := c.Twitter.Search(context.Background(), &twitter.SearchParams{Query: fetchlayer.Ptr("x")})
	if err != nil {
		t.Fatal(err)
	}
	if res.GetItemCount() != 0 || res.GetNextCursor() != "n" || res.Tweets[0].GetID() != "7" || calls != 1 {
		t.Errorf("res = %+v, handler calls = %d", res, calls)
	}
	if !strings.Contains(string(res.RawJSON), `"many"`) {
		t.Error("RawJSON should keep the original value")
	}
}

func TestInvalidJSONResponse(t *testing.T) {
	c, _ := newFake(t, nil, reply(200, `<html>`))
	_, err := c.Reddit.Search(context.Background(), &reddit.SearchParams{Query: "go"})
	if fetchlayer.ErrorCode(err) != "invalid_response" {
		t.Errorf("err = %v", err)
	}
}

func TestCallEscapeHatch(t *testing.T) {
	c, f := newFake(t, nil, reply(200, `{"ok":true}`))
	var out map[string]any
	if err := c.Call(context.Background(), "reddit", "POST", "/new-endpoint", map[string]any{"q": 1}, &out); err != nil {
		t.Fatal(err)
	}
	if out["ok"] != true || f.get(0).path != "/reddit/new-endpoint" {
		t.Errorf("out = %v, path = %s", out, f.get(0).path)
	}
}

func TestMediaStream(t *testing.T) {
	c, f := newFake(t, nil, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = io.WriteString(w, "JPEGDATA")
	})
	resp, err := c.Instagram.Media(context.Background(), &instagram.MediaParams{URL: "https://cdn.example/a.jpg"})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	r := f.get(0)
	if string(b) != "JPEGDATA" || r.method != "GET" || r.path != "/instagram/media" || !strings.Contains(r.query, "url=https%3A%2F%2Fcdn.example%2Fa.jpg") {
		t.Errorf("got %q via %s %s?%s", b, r.method, r.path, r.query)
	}
}

func TestMediaError(t *testing.T) {
	c, _ := newFake(t, nil, reply(404, `{"code":"not_found","retryable":false,"error":"gone"}`))
	_, err := c.Instagram.Media(context.Background(), &instagram.MediaParams{URL: "x"})
	if fetchlayer.ErrorCode(err) != fetchlayer.CodeNotFound {
		t.Errorf("err = %v", err)
	}
}
