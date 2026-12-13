package session

import (
	"sort"
	"strings"

	azuretls "github.com/Noooste/azuretls-client"
)

// newHTTPSession creates a session with the Chrome TLS/HTTP2 fingerprint.
func newHTTPSession() *azuretls.Session {
	session := azuretls.NewSession()
	session.Browser = azuretls.Chrome
	session.GetClientHelloSpec = azuretls.GetLastChromeVersion
	return session
}

// setAuthToken keeps a Bearer token on the session: an empty token clears the
// Authorization header, any other value is sent as "Bearer <token>".
func setAuthToken(session *azuretls.Session, token string) {
	headers := make(azuretls.OrderedHeaders, 0, len(session.OrderedHeaders)+1)
	for _, header := range session.OrderedHeaders {
		if len(header) > 0 && strings.EqualFold(header[0], "authorization") {
			continue
		}
		headers = append(headers, header)
	}
	if token != "" {
		headers = append(headers, []string{"authorization", "Bearer " + token})
	}
	session.OrderedHeaders = headers
}

// requestHeaders converts the header map loaded from JSON into ordered headers
// and merges the session-level Authorization token so it is sent with every
// request.
func requestHeaders(headers map[string]string, session *azuretls.Session) azuretls.OrderedHeaders {
	values := make(map[string]string, len(headers)+1)
	for name, value := range headers {
		values[name] = value
	}
	if session != nil {
		if token := session.OrderedHeaders.Get("authorization"); token != "" {
			values["authorization"] = token
		}
	}
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)

	ordered := make(azuretls.OrderedHeaders, 0, len(names))
	for _, name := range names {
		ordered = append(ordered, []string{name, values[name]})
	}
	return ordered
}

func isSuccess(resp *azuretls.Response) bool {
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}
