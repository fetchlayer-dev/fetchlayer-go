package fetchlayer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Version is this SDK's version, sent in the User-Agent header.
const Version = "0.1.0"

// DefaultBaseURL is the FetchLayer REST API.
const DefaultBaseURL = "https://api.fetchlayer.dev"

// EnvAPIKey is the environment variable NewClient reads the API key from.
const EnvAPIKey = "FETCHLAYER_API_KEY"

type config struct {
	apiKey        string
	baseURL       string
	httpClient    *http.Client
	userAgent     string
	maxRetries    int
	maxRetryWait  time.Duration
	timeoutMs     int
	deadlineAware bool
	onDecodeError func(platform, path string, err error)
}

// Option configures a Client.
type Option func(*config)

// WithAPIKey sets the API key. By default NewClient reads FETCHLAYER_API_KEY.
// Get a key at https://fetchlayer.dev/signin.
func WithAPIKey(key string) Option { return func(c *config) { c.apiKey = key } }

// WithBaseURL sets the API's base URL (default https://api.fetchlayer.dev).
func WithBaseURL(u string) Option {
	return func(c *config) { c.baseURL = strings.TrimRight(u, "/") }
}

// WithHTTPClient sets the HTTP client. The default has no overall timeout:
// use a context deadline, which the SDK also forwards to the API as timeoutMs.
func WithHTTPClient(hc *http.Client) Option { return func(c *config) { c.httpClient = hc } }

// WithUserAgent prepends a product token (e.g. "my-agent/1.2") to the User-Agent.
func WithUserAgent(ua string) Option { return func(c *config) { c.userAgent = ua } }

// WithMaxRetries sets how many times a request answered 429 or 503 with an
// error the API marks retryable is retried (default 3; 0 disables retries).
func WithMaxRetries(n int) Option {
	return func(c *config) {
		if n >= 0 {
			c.maxRetries = n
		}
	}
}

// WithMaxRetryWait caps the wait before one retry, including a Retry-After the
// API asks for (default 60s). A longer Retry-After ends the retries and returns the error.
func WithMaxRetryWait(d time.Duration) Option { return func(c *config) { c.maxRetryWait = d } }

// WithTimeoutMs sends timeoutMs with every request that does not set its own:
// the API then answers within that many milliseconds (1000–120000), with what
// it has or a retryable 503, instead of taking the time it needs.
func WithTimeoutMs(ms int) Option { return func(c *config) { c.timeoutMs = ms } }

// WithDeadlineTimeout controls whether a context deadline is forwarded as
// timeoutMs when a request sets none (default true), so the API can answer
// before your deadline instead of being cut off mid-request.
func WithDeadlineTimeout(on bool) Option { return func(c *config) { c.deadlineAware = on } }

// WithDecodeErrorHandler is called when a response field has a different JSON
// type than this SDK expects. The field gets its zero value and the call still
// succeeds; the original value stays in the response's RawJSON.
func WithDecodeErrorHandler(f func(platform, path string, err error)) Option {
	return func(c *config) { c.onDecodeError = f }
}

// NewClient returns a Client. With no options it reads the API key from the
// FETCHLAYER_API_KEY environment variable and calls https://api.fetchlayer.dev.
func NewClient(opts ...Option) *Client {
	cfg := config{
		apiKey:        os.Getenv(EnvAPIKey),
		baseURL:       DefaultBaseURL,
		httpClient:    &http.Client{},
		maxRetries:    3,
		maxRetryWait:  60 * time.Second,
		deadlineAware: true,
	}
	for _, o := range opts {
		o(&cfg)
	}
	c := &Client{cfg: cfg}
	c.initServices()
	return c
}

func (c *Client) userAgent() string {
	ua := "fetchlayer-go/" + Version
	if c.cfg.userAgent != "" {
		ua = c.cfg.userAgent + " " + ua
	}
	return ua
}

// Call sends a request to any FetchLayer endpoint and decodes the JSON
// response into out. The platform methods use it; call it directly for an
// endpoint this version does not cover yet:
//
//	var out map[string]any
//	err := client.Call(ctx, "reddit", "POST", "/search", map[string]any{"query": "golang"}, &out)
//
// body is encoded as JSON (nil sends no body). It retries 429 and 503 answers
// marked retryable, waiting as long as Retry-After asks, and returns an *Error
// for any other non-2xx answer.
func (c *Client) Call(ctx context.Context, platform, method, path string, body, out any) error {
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return fmt.Errorf("fetchlayer: encode request: %w", err)
		}
		payload = c.withTimeoutMs(ctx, platform, payload)
	}
	u := c.cfg.baseURL + "/" + platform + path
	resp, err := c.do(ctx, method, u, payload, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("fetchlayer: read response: %w", err)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		var te *json.UnmarshalTypeError
		if !errors.As(err, &te) {
			return &Error{StatusCode: resp.StatusCode, Code: "invalid_response", Message: "response is not valid JSON: " + err.Error(),
				RequestID: resp.Header.Get("X-Request-Id"), Body: data}
		}
		// Tolerant decoding: encoding/json has filled every other field.
		if c.cfg.onDecodeError != nil {
			c.cfg.onDecodeError(platform, path, err)
		}
	}
	setRawJSON(out, data)
	return nil
}

// Stream sends a GET request (used by the media endpoints) and returns the
// response for the caller to read and close. Non-2xx answers become an *Error.
func (c *Client) Stream(ctx context.Context, platform, path string, query url.Values, header http.Header) (*http.Response, error) {
	u := c.cfg.baseURL + "/" + platform + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	return c.do(ctx, http.MethodGet, u, nil, header)
}

// withTimeoutMs adds timeoutMs to a JSON object body that has none, from the
// client default or the context deadline, kept within the platform's range
// (some platforms refuse values outside it rather than clamping).
func (c *Client) withTimeoutMs(ctx context.Context, platform string, payload []byte) []byte {
	ms := c.cfg.timeoutMs
	if c.cfg.deadlineAware {
		if dl, ok := ctx.Deadline(); ok {
			left := int(time.Until(dl) / time.Millisecond)
			if ms == 0 || left < ms {
				ms = left
			}
		}
	}
	if ms <= 0 || len(payload) == 0 || payload[0] != '{' {
		return payload
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(payload, &m) != nil {
		return payload
	}
	if _, set := m["timeoutMs"]; set {
		return payload
	}
	hi := 120000
	if v, ok := timeoutMaxMs[platform]; ok {
		hi = v
	}
	ms = min(max(ms, 1000), hi)
	m["timeoutMs"] = json.RawMessage(strconv.Itoa(ms))
	if out, err := json.Marshal(m); err == nil {
		return out
	}
	return payload
}

func setRawJSON(out any, data []byte) {
	v := reflect.ValueOf(out)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return
	}
	f := v.Elem().FieldByName("RawJSON")
	if f.IsValid() && f.CanSet() && f.Type() == reflect.TypeOf(json.RawMessage(nil)) {
		f.SetBytes(data)
	}
}

func (c *Client) do(ctx context.Context, method, u string, payload []byte, header http.Header) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		var body io.Reader
		if payload != nil {
			body = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, u, body)
		if err != nil {
			return nil, fmt.Errorf("fetchlayer: %w", err)
		}
		for k, vs := range header {
			req.Header[k] = vs
		}
		if c.cfg.apiKey != "" {
			req.Header.Set("Authorization", "Bearer "+c.cfg.apiKey)
		}
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", c.userAgent())

		resp, err := c.cfg.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("fetchlayer: %s %s: %w", method, redactURL(u), err)
		}
		if resp.StatusCode < 300 {
			return resp, nil
		}
		apiErr := readError(resp)
		if attempt >= c.cfg.maxRetries || !apiErr.shouldRetry() {
			return nil, apiErr
		}
		wait := apiErr.RetryAfter
		if wait <= 0 {
			wait = backoff(attempt)
		}
		if wait > c.cfg.maxRetryWait {
			return nil, apiErr
		}
		if dl, ok := ctx.Deadline(); ok && time.Until(dl) < wait {
			return nil, apiErr
		}
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return nil, apiErr
		case <-t.C:
		}
	}
}

// backoff is the wait before retry n+1 when no Retry-After was given:
// 0.5s, 1s, 2s… with ±20% jitter, at most 8s.
func backoff(n int) time.Duration {
	d := 500 * time.Millisecond << min(n, 4)
	j := 0.8 + 0.4*rand.Float64()
	return time.Duration(float64(d) * j)
}

// redactURL keeps query values (which may hold user data) out of error text.
func redactURL(u string) string {
	if i := strings.IndexByte(u, '?'); i >= 0 {
		return u[:i]
	}
	return u
}
