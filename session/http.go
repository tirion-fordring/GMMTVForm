package session

import (
	"context"
	"sort"
	"strings"
	"time"

	chttp "github.com/wangluozhe/chttp"
	"github.com/wangluozhe/requests"
	"github.com/wangluozhe/requests/models"
	"github.com/wangluozhe/requests/url"
)

// newHTTPSession creates a plain requests session. TLS/HTTP2 fingerprints are
// configured elsewhere, not here.
func newHTTPSession() *requests.Session {
	session := requests.NewSession()
	// Drop the library's default headers; the request templates provide the
	// real browser headers.
	session.Headers = &chttp.Header{}
	return session
}

// setAuthToken keeps a Bearer token on the session: an empty token clears the
// Authorization header, any other value is sent as "Bearer <token>".
func setAuthToken(session *requests.Session, token string) {
	if session.Headers == nil {
		session.Headers = &chttp.Header{}
	}
	if token == "" {
		session.Headers.Del("authorization")
		return
	}
	session.Headers.Set("authorization", "Bearer "+token)
}

// requestHeaders converts the header map loaded from JSON into ordered headers
// and merges the session-level Authorization token so it is sent with every
// request.
func requestHeaders(headers map[string]string, session *requests.Session) *chttp.Header {
	values := make(map[string]string, len(headers)+1)
	for name, value := range headers {
		values[strings.ToLower(name)] = value
	}
	if session != nil && session.Headers != nil {
		// The scrapling step installs the browser's UA on the session; keep it
		// consistent with the TLS fingerprint instead of the template value.
		if ua := session.Headers.Get("User-Agent"); ua != "" {
			values["user-agent"] = ua
		}
		if token := session.Headers.Get("authorization"); token != "" {
			values["authorization"] = token
		}
	}
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}

	order := orderHeaderNames(names, session)
	ordered := &chttp.Header{}
	for _, name := range order {
		ordered.Set(name, values[name])
	}
	(*ordered)[chttp.HeaderOrderKey] = order
	return ordered
}

// orderHeaderNames follows the order captured in the TLS profile, then appends
// any extra request headers in sorted order.
func orderHeaderNames(names []string, session *requests.Session) []string {
	lower := make(map[string]struct{}, len(names))
	for _, name := range names {
		lower[strings.ToLower(name)] = struct{}{}
	}

	order := make([]string, 0, len(names))
	used := make(map[string]struct{}, len(names))
	if session != nil && session.Headers != nil {
		for _, name := range (*session.Headers)[chttp.HeaderOrderKey] {
			key := strings.ToLower(name)
			if _, ok := lower[key]; !ok {
				continue
			}
			if _, ok := used[key]; ok {
				continue
			}
			order = append(order, key)
			used[key] = struct{}{}
		}
	}

	rest := make([]string, 0, len(names)-len(order))
	for _, name := range names {
		key := strings.ToLower(name)
		if _, ok := used[key]; ok {
			continue
		}
		rest = append(rest, key)
	}
	sort.Strings(rest)
	return append(order, rest...)
}

func isSuccess(resp *models.Response) bool {
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

func truncateBody(body []byte) string {
	const limit = 500
	if len(body) > limit {
		return string(body[:limit]) + "..."
	}
	return string(body)
}

// doRequest runs a request while preserving the callers' context semantics.
// The library has no context support, so the deadline is mapped to the request
// timeout and the caller returns as soon as ctx is cancelled.
func doRequest(ctx context.Context, session *requests.Session, method, rawURL string, req *url.Request) (*models.Response, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req == nil {
		req = url.NewRequest()
	}
	if req.Timeout == 0 {
		if deadline, ok := ctx.Deadline(); ok {
			if remaining := time.Until(deadline); remaining > 0 {
				req.Timeout = remaining
			}
		}
	}

	type outcome struct {
		resp *models.Response
		err  error
	}
	done := make(chan outcome, 1)
	go func() {
		resp, err := session.Request(method, rawURL, req)
		done <- outcome{resp: resp, err: err}
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case result := <-done:
		return result.resp, result.err
	}
}
