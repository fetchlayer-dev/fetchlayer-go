package fetchlayer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Stable error codes the API returns in Error.Code. A platform may add its
// own and more may be added: treat an unknown code by Error.Retryable.
const (
	CodeInvalidInput           = "invalid_input"
	CodeUnauthorized           = "unauthorized"
	CodeInsufficientCredits    = "insufficient_credits"
	CodeForbidden              = "forbidden"
	CodeNotFound               = "not_found"
	CodeExpired                = "expired"
	CodeQuotaExceeded          = "quota_exceeded"
	CodeSpendCapReached        = "spend_cap_reached"
	CodeCancelled              = "cancelled"
	CodeTimeLimit              = "time_limit"
	CodeTemporarilyUnavailable = "temporarily_unavailable"
	CodePostsUnavailable       = "posts_unavailable"
	CodeAccountRestricted      = "account_restricted"
	CodeSearchLimited          = "search_limited"
	CodeAccountsUnavailable    = "accounts_unavailable"
	CodeSearchUnavailable      = "search_unavailable"
	CodeResultsNotReady        = "results_not_ready"
	CodeFollowUpNotSent        = "follow_up_not_sent"
	CodeStoreUnreachable       = "store_unreachable"
	CodeUpstreamError          = "upstream_error"
	CodeTargetBlocked          = "target_blocked"
	CodeTargetError            = "target_error"
	CodeInternalError          = "internal_error"
	CodeToolError              = "tool_error"
)

// Error is a non-2xx answer from the FetchLayer API. Get it with errors.As:
//
//	var apiErr *fetchlayer.Error
//	if errors.As(err, &apiErr) && apiErr.Code == fetchlayer.CodeNotFound { … }
//
// Branch on Code and Retryable rather than on Message.
type Error struct {
	// StatusCode is the HTTP status.
	StatusCode int
	// Code is the stable error kind, e.g. invalid_input or quota_exceeded (see the Code constants).
	Code string
	// Message says what went wrong; for a 400, what to change.
	Message string
	// Retryable reports whether asking again can succeed.
	Retryable bool
	// RetryAfter is the wait the API asked for (Retry-After header), or 0.
	RetryAfter time.Duration
	// RequestID identifies the request (X-Request-Id); quote it when reporting a problem.
	RequestID string
	// Missing lists the missing parameters on an invalid_input error.
	Missing []string
	// Body is the raw response body.
	Body []byte

	retryableSet bool
}

func (e *Error) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "fetchlayer: %d", e.StatusCode)
	if e.Code != "" {
		b.WriteString(" " + e.Code)
	}
	if e.Message != "" {
		b.WriteString(": " + e.Message)
	}
	if e.RequestID != "" {
		b.WriteString(" (request " + e.RequestID + ")")
	}
	return b.String()
}

// shouldRetry: 429 and 503 are retried unless the API says they are not retryable.
func (e *Error) shouldRetry() bool {
	if e.StatusCode != http.StatusTooManyRequests && e.StatusCode != http.StatusServiceUnavailable {
		return false
	}
	if e.retryableSet {
		return e.Retryable
	}
	return true
}

// IsRetryable reports whether err is an API error that may succeed if asked again.
func IsRetryable(err error) bool {
	var e *Error
	return errors.As(err, &e) && (e.Retryable || (!e.retryableSet && e.shouldRetry()))
}

// ErrorCode returns the API error code of err, or "" when err is not an *Error.
func ErrorCode(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func readError(resp *http.Response) *Error {
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	e := &Error{StatusCode: resp.StatusCode, Body: data, RequestID: resp.Header.Get("X-Request-Id"),
		RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After"))}
	var body struct {
		Error     any      `json:"error"`
		Message   string   `json:"message"`
		Code      string   `json:"code"`
		Retryable *bool    `json:"retryable"`
		RequestID string   `json:"requestId"`
		Missing   []string `json:"missing"`
	}
	if json.Unmarshal(data, &body) == nil {
		switch v := body.Error.(type) {
		case string:
			e.Message = v
		case map[string]any:
			if m, ok := v["message"].(string); ok {
				e.Message = m
			}
		}
		if e.Message == "" {
			e.Message = body.Message
		}
		e.Code = body.Code
		if body.Retryable != nil {
			e.Retryable, e.retryableSet = *body.Retryable, true
		}
		if body.RequestID != "" {
			e.RequestID = body.RequestID
		}
		e.Missing = body.Missing
	}
	if e.Message == "" {
		e.Message = strings.TrimSpace(http.StatusText(resp.StatusCode))
	}
	return e
}

func parseRetryAfter(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if s, err := strconv.ParseFloat(v, 64); err == nil && s >= 0 {
		return time.Duration(s * float64(time.Second))
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}
