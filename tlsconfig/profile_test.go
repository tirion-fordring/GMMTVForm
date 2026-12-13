package tlsconfig

import (
	"reflect"
	"testing"

	http "github.com/wangluozhe/chttp"
	"github.com/wangluozhe/requests/url"
)

const sampleReport = `{
  "http_version": "h2",
  "user_agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/156.0.0.0 Safari/537.36",
  "tls": {
    "ja3": "771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,0-23-65281-10-11-35-16-5-13-18-51-45-43-27-17513-21-41,29-23-24,0",
    "extensions": [
      {"name": "TLS_GREASE (0x0a0a)", "data": ""},
      {"name": "signature_algorithms (13)", "signature_algorithms": ["ecdsa_secp256r1_sha256", "rsa_pss_rsae_sha256", "rsa_pkcs1_sha256"]},
      {"name": "compress_certificate (27)", "algorithms": ["brotli (2)"]},
      {"name": "record_size_limit (28)", "data": "4001"},
      {"name": "delegated_credentials (34)", "signature_hash_algorithms": ["ecdsa_secp256r1_sha256", "rsa_pss_rsae_sha256"]},
      {"name": "psk_key_exchange_modes (45)", "PSK_Key_Exchange_Mode": "PskModeDHE (1)"},
      {"name": "key_share (51)", "shared_keys": [
        {"X25519 (29)": "aa"},
        {"P-256 (23)": "bb"},
        {"4588 (4588)": "cc"},
        {"TLS_GREASE (0x0a0a)": "dd"}
      ]},
      {"name": "supported_versions (43)", "versions": ["TLS 1.3", "TLS 1.2", "GREASE (0x0a0a)"]}
    ]
  },
  "http2": {
    "sent_frames": [
      {"frame_type": "SETTINGS", "settings": ["HEADER_TABLE_SIZE=65536", "ENABLE_PUSH=0", "INITIAL_WINDOW_SIZE=6291456", "MAX_FRAME_SIZE=16384"], "flags": []},
      {"frame_type": "SETTINGS", "settings": [], "flags": ["ACK"]},
      {"frame_type": "WINDOW_UPDATE", "increment": 15663105},
      {"frame_type": "HEADERS", "stream_id": 1, "headers": [":method: POST", ":authority: register.gmm-tv.com", ":scheme: https", ":path: /api/events/form-submit", "user-agent: Mozilla/5.0", "accept: */*", "content-type: application/json"], "priority": {"weight": 256, "depends_on": 0, "exclusive": true}},
      {"frame_type": "PRIORITY", "stream_id": 3, "priority": {"weight": 201, "depends_on": 0, "exclusive": false}}
    ]
  }
}`

func TestParseH2Report(t *testing.T) {
	profile, err := Parse([]byte(sampleReport))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if profile.ForceHTTP1 {
		t.Error("ForceHTTP1 = true, want false for http_version h2")
	}
	if profile.JA3 == "" {
		t.Error("JA3 is empty")
	}
	if profile.UserAgent == "" {
		t.Error("UserAgent is empty")
	}

	wantHeaderOrder := []string{"user-agent", "accept", "content-type"}
	if !reflect.DeepEqual(profile.HeadersOrder, wantHeaderOrder) {
		t.Errorf("HeadersOrder = %v, want %v", profile.HeadersOrder, wantHeaderOrder)
	}
	wantPseudoOrder := []string{":method", ":authority", ":scheme", ":path"}
	if !reflect.DeepEqual(profile.PseudoHeaderOrder, wantPseudoOrder) {
		t.Errorf("PseudoHeaderOrder = %v, want %v", profile.PseudoHeaderOrder, wantPseudoOrder)
	}

	ext := profile.Extensions
	if ext == nil {
		t.Fatal("Extensions is nil")
	}
	if want := []string{"ecdsa_secp256r1_sha256", "rsa_pss_rsae_sha256", "rsa_pkcs1_sha256"}; !reflect.DeepEqual(ext.SupportedSignatureAlgorithms, want) {
		t.Errorf("SupportedSignatureAlgorithms = %v, want %v", ext.SupportedSignatureAlgorithms, want)
	}
	if want := []string{"brotli"}; !reflect.DeepEqual(ext.CertCompressionAlgo, want) {
		t.Errorf("CertCompressionAlgo = %v, want %v", ext.CertCompressionAlgo, want)
	}
	if ext.RecordSizeLimit != 4001 {
		t.Errorf("RecordSizeLimit = %d, want 4001", ext.RecordSizeLimit)
	}
	if want := []string{"ecdsa_secp256r1_sha256", "rsa_pss_rsae_sha256"}; !reflect.DeepEqual(ext.DelegatedCredentials, want) {
		t.Errorf("DelegatedCredentials = %v, want %v", ext.DelegatedCredentials, want)
	}
	if want := []string{"1.3", "1.2", "GREASE"}; !reflect.DeepEqual(ext.SupportedVersions, want) {
		t.Errorf("SupportedVersions = %v, want %v", ext.SupportedVersions, want)
	}
	if want := []string{"PskModeDHE"}; !reflect.DeepEqual(ext.PSKKeyExchangeModes, want) {
		t.Errorf("PSKKeyExchangeModes = %v, want %v", ext.PSKKeyExchangeModes, want)
	}
	if want := []string{"X25519", "P256", "4588", "GREASE"}; !reflect.DeepEqual(ext.KeyShareCurves, want) {
		t.Errorf("KeyShareCurves = %v, want %v", ext.KeyShareCurves, want)
	}
	if ext.NotUsedGREASE {
		t.Error("NotUsedGREASE = true, want false when GREASE is the first extension")
	}
	if ext.SignatureAlgorithmsCert != nil {
		t.Errorf("SignatureAlgorithmsCert = %v, want nil (not implemented by to_tls_config)", ext.SignatureAlgorithmsCert)
	}

	h2 := profile.HTTP2Settings
	if h2 == nil {
		t.Fatal("HTTP2Settings is nil")
	}
	wantSettings := map[string]int{
		"HEADER_TABLE_SIZE":   65536,
		"ENABLE_PUSH":         0,
		"INITIAL_WINDOW_SIZE": 6291456,
		"MAX_FRAME_SIZE":      16384,
	}
	if !reflect.DeepEqual(h2.Settings, wantSettings) {
		t.Errorf("Settings = %v, want %v", h2.Settings, wantSettings)
	}
	wantOrder := []string{"HEADER_TABLE_SIZE", "ENABLE_PUSH", "INITIAL_WINDOW_SIZE", "MAX_FRAME_SIZE"}
	if !reflect.DeepEqual(h2.SettingsOrder, wantOrder) {
		t.Errorf("SettingsOrder = %v, want %v", h2.SettingsOrder, wantOrder)
	}
	if !h2.SettingsAck {
		t.Error("SettingsAck = false, want true")
	}
	if h2.ConnectionFlow != 15663105 {
		t.Errorf("ConnectionFlow = %d, want 15663105", h2.ConnectionFlow)
	}
	if h2.HeadersID != 1 {
		t.Errorf("HeadersID = %d, want 1", h2.HeadersID)
	}
	wantPriority := map[string]any{"weight": 256, "streamDep": 0, "exclusive": true}
	if !reflect.DeepEqual(h2.HeaderPriority, wantPriority) {
		t.Errorf("HeaderPriority = %v, want %v", h2.HeaderPriority, wantPriority)
	}
	if len(h2.PriorityFrames) != 1 {
		t.Fatalf("PriorityFrames length = %d, want 1", len(h2.PriorityFrames))
	}
	if h2.PriorityFrames[0]["streamID"] != 3 {
		t.Errorf("PriorityFrames[0].streamID = %v, want 3", h2.PriorityFrames[0]["streamID"])
	}
}

func TestApplyToRequest(t *testing.T) {
	profile, err := Parse([]byte(sampleReport))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	req := url.NewRequest()
	headers := profile.Headers()
	profile.ApplyToRequest(req, headers)

	if req.Ja3 != profile.JA3 {
		t.Errorf("req.Ja3 = %q, want %q", req.Ja3, profile.JA3)
	}
	if req.ForceHTTP1 == nil || *req.ForceHTTP1 {
		t.Errorf("req.ForceHTTP1 = %v, want false", req.ForceHTTP1)
	}
	if req.TLSExtensions == nil {
		t.Error("req.TLSExtensions is nil")
	}
	if req.HTTP2Settings == nil {
		t.Error("req.HTTP2Settings is nil")
	}
	if want := profile.HeadersOrder; !reflect.DeepEqual((*headers)[http.HeaderOrderKey], want) {
		t.Errorf("HeaderOrderKey = %v, want %v", (*headers)[http.HeaderOrderKey], want)
	}
	if want := profile.PseudoHeaderOrder; !reflect.DeepEqual((*headers)[http.PHeaderOrderKey], want) {
		t.Errorf("PHeaderOrderKey = %v, want %v", (*headers)[http.PHeaderOrderKey], want)
	}
	if got := (*headers)["User-Agent"]; len(got) != 1 || got[0] != profile.UserAgent {
		t.Errorf("User-Agent = %v, want %q", got, profile.UserAgent)
	}
}

func TestParseForceHTTP1(t *testing.T) {
	const body = `{
	  "http_version": "http1.1",
	  "user_agent": "UA",
	  "tls": {
	    "ja3": "771,4865,0",
	    "extensions": [
	      {"name": "signature_algorithms (13)", "signature_algorithms": ["ecdsa_secp256r1_sha256"]}
	    ]
	  },
	  "http2": {"sent_frames": []}
	}`

	profile, err := Parse([]byte(body))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if !profile.ForceHTTP1 {
		t.Error("ForceHTTP1 = false, want true")
	}
	if profile.HTTP2Settings != nil {
		t.Error("HTTP2Settings should stay nil when force_http1 is true")
	}
	if profile.Extensions.NotUsedGREASE != true {
		t.Error("NotUsedGREASE = false, want true when the first extension is not GREASE")
	}
}

func TestParseNumericExclusive(t *testing.T) {
	const body = `{
	  "http_version": "h2",
	  "user_agent": "UA",
	  "tls": {"ja3": "771,4865,0,29,0", "extensions": []},
	  "http2": {"sent_frames": [
	    {"frame_type": "HEADERS", "stream_id": 1, "headers": [],
	     "priority": {"weight": 256, "depends_on": 0, "exclusive": 1}}
	  ]}
	}`

	profile, err := Parse([]byte(body))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if got := profile.HTTP2Settings.HeaderPriority["exclusive"]; got != true {
		t.Errorf("exclusive = %v, want true", got)
	}
}

func TestParseErrors(t *testing.T) {
	if _, err := Parse([]byte("not json")); err == nil {
		t.Error("Parse() error = nil, want invalid JSON error")
	}
	if _, err := Parse([]byte(`{"tls": {}}`)); err == nil {
		t.Error("Parse() error = nil, want missing ja3 error")
	}
}
