package session

import (
	"testing"

	chttp "github.com/wangluozhe/chttp"
	"github.com/wangluozhe/requests/transport"
)

func TestApplyFingerprint(t *testing.T) {
	session := newHTTPSession()
	applyFingerprint(session, defaultTLSProfile())

	if session.Ja3 != defaultJA3 {
		t.Errorf("Ja3 = %q, want default fingerprint", session.Ja3)
	}
	if session.HTTP2Settings == nil {
		t.Error("HTTP2Settings is nil")
	}
	if got := (*session.Headers)[chttp.PHeaderOrderKey]; len(got) == 0 {
		t.Error("pseudo header order is not set")
	}
	if got := session.Headers.Get("User-Agent"); got == "" {
		t.Error("User-Agent is empty after applying the fingerprint")
	}
}

func TestDefaultFingerprintParses(t *testing.T) {
	profile := defaultTLSProfile()
	extensions := transport.ToTLSExtensions(profile.Extensions)
	if _, err := extensions.StringToSpec(profile.JA3, profile.UserAgent, false, false); err != nil {
		t.Fatalf("default JA3 rejected by chttp: %v", err)
	}
}

func TestNewHTTPSession(t *testing.T) {
	session := newHTTPSession()
	if session == nil {
		t.Fatal("newHTTPSession returned nil")
	}
	if session.Headers == nil {
		t.Fatal("session headers are nil")
	}
	if got := session.Headers.Get("User-Agent"); got != "" {
		t.Errorf("User-Agent = %q, want empty (fingerprint is configured elsewhere)", got)
	}
}

func TestRequestHeadersUseCanonicalKeys(t *testing.T) {
	session := newHTTPSession()
	setAuthToken(session, "token-1")

	headers := requestHeaders(map[string]string{
		"user-agent": "UA",
		"accept":     "*/*",
	}, session)

	// Request and session headers must share canonical keys, otherwise the
	// library's merge would emit duplicate headers with different casing.
	if got := headers.Get("User-Agent"); got != "UA" {
		t.Errorf("User-Agent = %q, want UA", got)
	}
	if got := headers.Get("Authorization"); got != "Bearer token-1" {
		t.Errorf("Authorization = %q, want Bearer token-1", got)
	}
	if _, ok := (*headers)["user-agent"]; ok {
		t.Error("request headers contain a non-canonical user-agent key")
	}
	wantOrder := []string{"accept", "authorization", "user-agent"}
	gotOrder := (*headers)[chttp.HeaderOrderKey]
	if len(gotOrder) != len(wantOrder) {
		t.Fatalf("HeaderOrderKey = %v, want %v", gotOrder, wantOrder)
	}
	for i := range wantOrder {
		if gotOrder[i] != wantOrder[i] {
			t.Errorf("HeaderOrderKey = %v, want %v", gotOrder, wantOrder)
			break
		}
	}
}

func TestRequestHeadersUseCapturedOrder(t *testing.T) {
	session := newHTTPSession()
	(*session.Headers)[chttp.HeaderOrderKey] = []string{"user-agent", "accept", "sec-ch-ua"}

	headers := requestHeaders(map[string]string{
		"accept":        "*/*",
		"user-agent":    "UA",
		"authorization": "Bearer token",
		"priority":      "u=0",
	}, session)

	want := []string{"user-agent", "accept", "authorization", "priority"}
	got := (*headers)[chttp.HeaderOrderKey]
	if len(got) != len(want) {
		t.Fatalf("HeaderOrderKey = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("HeaderOrderKey = %v, want %v", got, want)
			break
		}
	}
}

func TestSetAuthTokenClearsHeader(t *testing.T) {
	session := newHTTPSession()
	setAuthToken(session, "token-1")
	setAuthToken(session, "")
	if got := session.Headers.Get("authorization"); got != "" {
		t.Errorf("authorization = %q, want empty", got)
	}
}
