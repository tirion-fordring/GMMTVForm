// Package tlsconfig converts a browser TLS/HTTP2 fingerprint report (the JSON
// produced by tools such as tls.peet.ws) into configuration for
// github.com/wangluozhe/requests.
//
// It is a Go port of requests_go's Python tls_config.to_tls_config().
package tlsconfig

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	http "github.com/wangluozhe/chttp"
	"github.com/wangluozhe/requests"
	"github.com/wangluozhe/requests/transport"
	"github.com/wangluozhe/requests/url"
)

// Profile holds the parts of requests_go's TLSConfig that can be derived from
// a fingerprint report. Fields map one-to-one onto the Python implementation.
type Profile struct {
	JA3               string
	HeadersOrder      []string
	PseudoHeaderOrder []string
	ForceHTTP1        bool
	UserAgent         string
	Extensions        *transport.Extensions
	HTTP2Settings     *transport.H2Settings
}

// report is the subset of the tls.peet.ws /api/all report used by
// to_tls_config().
type report struct {
	HTTPVersion string `json:"http_version"`
	UserAgent   string `json:"user_agent"`
	TLS         struct {
		JA3        string      `json:"ja3"`
		Extensions []extension `json:"extensions"`
	} `json:"tls"`
	HTTP2 struct {
		SentFrames []sentFrame `json:"sent_frames"`
	} `json:"http2"`
}

type extension struct {
	Name                    string           `json:"name"`
	Data                    json.RawMessage  `json:"data"`
	SignatureAlgorithms     []string         `json:"signature_algorithms"`
	SignatureHashAlgorithms []string         `json:"signature_hash_algorithms"`
	Algorithms              []string         `json:"algorithms"`
	Versions                []string         `json:"versions"`
	PSKKeyExchangeMode      string           `json:"PSK_Key_Exchange_Mode"`
	SharedKeys              []map[string]any `json:"shared_keys"`
}

type sentFrame struct {
	FrameType string         `json:"frame_type"`
	Headers   []string       `json:"headers"`
	Settings  []string       `json:"settings"`
	Flags     []string       `json:"flags"`
	Increment int            `json:"increment"`
	StreamID  int            `json:"stream_id"`
	Priority  *framePriority `json:"priority"`
}

type framePriority struct {
	Weight    int      `json:"weight"`
	DependsOn int      `json:"depends_on"`
	Exclusive flexBool `json:"exclusive"`
}

// flexBool accepts both JSON booleans and the 0/1 numbers emitted by some
// fingerprint reports.
type flexBool bool

func (b *flexBool) UnmarshalJSON(data []byte) error {
	switch strings.TrimSpace(string(data)) {
	case "true":
		*b = true
		return nil
	case "false", "null":
		*b = false
		return nil
	}
	var number json.Number
	if err := json.Unmarshal(data, &number); err != nil {
		return fmt.Errorf("exclusive: 期望 bool 或数字，实际 %s", data)
	}
	value, err := number.Float64()
	if err != nil {
		return fmt.Errorf("exclusive: %w", err)
	}
	*b = value != 0
	return nil
}

// LoadFile reads and converts a fingerprint report from path.
func LoadFile(path string) (*Profile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取 TLS 配置文件失败: %w", err)
	}
	return Parse(data)
}

// Parse converts fingerprint report JSON into a Profile.
func Parse(data []byte) (*Profile, error) {
	var rep report
	if err := json.Unmarshal(data, &rep); err != nil {
		return nil, fmt.Errorf("解析 TLS 配置失败: %w", err)
	}
	if rep.TLS.JA3 == "" {
		return nil, fmt.Errorf("TLS 配置缺少 tls.ja3")
	}

	h2Settings, h2Order := rep.h2Settings()
	profile := &Profile{
		JA3:               rep.TLS.JA3,
		HeadersOrder:      rep.headerOrder(),
		PseudoHeaderOrder: rep.pseudoHeaderOrder(),
		ForceHTTP1:        rep.HTTPVersion != "h2",
		UserAgent:         rep.UserAgent,
		Extensions: &transport.Extensions{
			SupportedSignatureAlgorithms: rep.supportedSignatureAlgorithms(),
			CertCompressionAlgo:          rep.certCompressionAlgo(),
			RecordSizeLimit:              rep.recordSizeLimit(),
			DelegatedCredentials:         rep.delegatedCredentialsAlgorithms(),
			SupportedVersions:            rep.supportedVersions(),
			PSKKeyExchangeModes:          rep.pskKeyExchangeModes(),
			// signature_algorithms_cert is not implemented by to_tls_config().
			KeyShareCurves: rep.keyShareCurves(),
			NotUsedGREASE:  rep.notUsedGrease(),
		},
	}

	if !profile.ForceHTTP1 {
		profile.HTTP2Settings = &transport.H2Settings{
			Settings:       h2Settings,
			SettingsAck:    rep.h2SettingsAck(),
			SettingsOrder:  h2Order,
			ConnectionFlow: rep.connectionFlow(),
			HeadersID:      rep.headersID(),
			HeaderPriority: rep.headerPriority(),
			PriorityFrames: rep.priorityFrames(),
		}
	}
	return profile, nil
}

// ApplyToRequest writes the profile onto a wangluozhe/requests request. The
// caller owns the header map and should assign it to req.Headers (or pass an
// existing *http.Header) so the order keys survive.
func (p *Profile) ApplyToRequest(req *url.Request, headers *http.Header) {
	if p == nil || req == nil {
		return
	}
	req.Ja3 = p.JA3
	req.ForceHTTP1 = url.Bool(p.ForceHTTP1)
	req.TLSExtensions = transport.ToTLSExtensions(p.Extensions)
	if !p.ForceHTTP1 && p.HTTP2Settings != nil {
		req.HTTP2Settings = transport.ToHTTP2Settings(p.HTTP2Settings)
	}
	if headers != nil {
		p.applyHeaders(headers)
	}
}

// ApplyToSession writes the profile onto a requests.Session so every request
// made by that session uses the fingerprint.
func (p *Profile) ApplyToSession(session *requests.Session) {
	if p == nil || session == nil {
		return
	}
	session.Ja3 = p.JA3
	session.ForceHTTP1 = p.ForceHTTP1
	session.TLSExtensions = transport.ToTLSExtensions(p.Extensions)
	if !p.ForceHTTP1 && p.HTTP2Settings != nil {
		session.HTTP2Settings = transport.ToHTTP2Settings(p.HTTP2Settings)
	}
	if session.Headers == nil {
		session.Headers = &http.Header{}
	}
	p.applyHeaders(session.Headers)
}

// Headers returns a header map prefilled with the captured header order and
// User-Agent. Add the actual request headers to the returned map.
func (p *Profile) Headers() *http.Header {
	headers := &http.Header{}
	if p != nil {
		p.applyHeaders(headers)
	}
	return headers
}

func (p *Profile) applyHeaders(headers *http.Header) {
	if p.HeadersOrder != nil {
		(*headers)[http.HeaderOrderKey] = append([]string(nil), p.HeadersOrder...)
	}
	if p.PseudoHeaderOrder != nil {
		(*headers)[http.PHeaderOrderKey] = append([]string(nil), p.PseudoHeaderOrder...)
	}
	if p.UserAgent != "" {
		(*headers)["User-Agent"] = []string{p.UserAgent}
	}
}

// ---- tls extension extraction (mirrors convert_config.py) ----

func (r *report) supportedSignatureAlgorithms() []string {
	var out []string
	for _, ext := range r.TLS.Extensions {
		if len(ext.SignatureAlgorithms) > 0 {
			out = append(out, ext.SignatureAlgorithms...)
		}
	}
	return out
}

func (r *report) certCompressionAlgo() []string {
	var out []string
	for _, ext := range r.TLS.Extensions {
		if !strings.Contains(ext.Name, "compress_certificate") {
			continue
		}
		for _, algorithm := range ext.Algorithms {
			out = append(out, strings.TrimSpace(strings.SplitN(algorithm, "(", 2)[0]))
		}
	}
	return out
}

func (r *report) recordSizeLimit() int {
	limit := 0
	for _, ext := range r.TLS.Extensions {
		if !strings.Contains(ext.Name, "record_size_limit") {
			continue
		}
		if value, ok := parseRecordSizeLimit(ext.Data); ok {
			limit = value
		}
	}
	return limit
}

func (r *report) delegatedCredentialsAlgorithms() []string {
	var out []string
	for _, ext := range r.TLS.Extensions {
		if len(ext.SignatureHashAlgorithms) > 0 {
			out = append(out, ext.SignatureHashAlgorithms...)
		}
	}
	return out
}

func (r *report) supportedVersions() []string {
	var out []string
	for _, ext := range r.TLS.Extensions {
		if !strings.Contains(ext.Name, "supported_versions") {
			continue
		}
		for _, version := range ext.Versions {
			key := version
			if strings.Contains(key, "TLS_") {
				key = strings.SplitN(key, "TLS_", 2)[1]
			} else if strings.Contains(key, "TLS ") {
				key = strings.SplitN(key, "TLS ", 2)[1]
			}
			key = strings.SplitN(key, "(", 2)[0]
			out = append(out, strings.TrimSpace(key))
		}
	}
	return out
}

func (r *report) pskKeyExchangeModes() []string {
	var out []string
	for _, ext := range r.TLS.Extensions {
		if !strings.Contains(ext.Name, "psk_key_exchange_modes") {
			continue
		}
		if out == nil {
			out = []string{}
		}
		mode := ext.PSKKeyExchangeMode
		if mode == "" {
			continue
		}
		if strings.HasSuffix(mode, "(0)") {
			out = append(out, "PskModePlain")
		} else {
			out = append(out, "PskModeDHE")
		}
	}
	return out
}

func (r *report) keyShareCurves() []string {
	var out []string
	for _, ext := range r.TLS.Extensions {
		if !strings.Contains(ext.Name, "key_share") {
			continue
		}
		for _, sharedKey := range ext.SharedKeys {
			original := firstKey(sharedKey)
			if original == "" {
				continue
			}
			key := original
			if parts := strings.SplitN(key, "TLS_", 2); len(parts) == 2 {
				key = parts[1]
			}
			key = strings.TrimSpace(strings.SplitN(key, "(", 2)[0])
			key = strings.ReplaceAll(key, "-", "")
			if key == "GREASE" || key == "P256" || key == "P384" || key == "P521" || key == "X25519" {
				out = append(out, key)
				continue
			}
			// Fall back to the numeric curve id in the trailing "(...)".
			parts := strings.Split(original, "(")
			last := strings.TrimRight(parts[len(parts)-1], ")")
			fields := strings.Fields(last)
			if len(fields) == 0 {
				continue
			}
			last = fields[len(fields)-1]
			if strings.Contains(last, "0x") {
				value, err := strconv.ParseInt(strings.TrimPrefix(strings.TrimPrefix(last, "0x"), "0X"), 16, 64)
				if err != nil {
					continue
				}
				out = append(out, strconv.FormatInt(value, 10))
			} else {
				out = append(out, last)
			}
		}
	}
	return out
}

func (r *report) notUsedGrease() bool {
	if len(r.TLS.Extensions) == 0 {
		return false
	}
	return !strings.Contains(r.TLS.Extensions[0].Name, "TLS_GREASE")
}

// ---- HTTP/2 extraction (mirrors convert_config.py) ----

func (r *report) headersFrame() []string {
	for _, frame := range r.HTTP2.SentFrames {
		if frame.FrameType == "HEADERS" {
			return frame.Headers
		}
	}
	return nil
}

func (r *report) headerOrder() []string {
	order := []string{}
	seen := make(map[string]struct{})
	for _, header := range r.headersFrame() {
		if strings.HasPrefix(header, ":") {
			continue
		}
		key, _, ok := strings.Cut(header, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		order = append(order, key)
	}
	return order
}

func (r *report) pseudoHeaderOrder() []string {
	order := []string{}
	seen := make(map[string]struct{})
	for _, header := range r.headersFrame() {
		if !strings.HasPrefix(header, ":") {
			continue
		}
		key, _, ok := strings.Cut(header[1:], ":")
		if !ok {
			continue
		}
		key = ":" + strings.TrimSpace(key)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		order = append(order, key)
	}
	return order
}

// h2Settings returns the settings map plus the captured insertion order, since
// Python dicts preserve order and Go maps do not.
func (r *report) h2Settings() (map[string]int, []string) {
	for _, frame := range r.HTTP2.SentFrames {
		if frame.FrameType != "SETTINGS" {
			continue
		}
		settings := make(map[string]int, len(frame.Settings))
		order := make([]string, 0, len(frame.Settings))
		for _, setting := range frame.Settings {
			key, value, ok := strings.Cut(setting, "=")
			if !ok {
				continue
			}
			key = strings.TrimSpace(key)
			parsed, err := strconv.Atoi(strings.TrimSpace(value))
			if err != nil {
				continue
			}
			if _, exists := settings[key]; !exists {
				order = append(order, key)
			}
			settings[key] = parsed
		}
		if len(settings) == 0 {
			return nil, nil
		}
		return settings, order
	}
	return nil, nil
}

func (r *report) h2SettingsAck() bool {
	for _, frame := range r.HTTP2.SentFrames {
		if frame.FrameType != "SETTINGS" {
			continue
		}
		for _, flag := range frame.Flags {
			if strings.Contains(strings.ToUpper(flag), "ACK") {
				return true
			}
		}
	}
	return false
}

func (r *report) connectionFlow() int {
	for _, frame := range r.HTTP2.SentFrames {
		if frame.FrameType == "WINDOW_UPDATE" {
			return frame.Increment
		}
	}
	return 0
}

func (r *report) headersID() int {
	for _, frame := range r.HTTP2.SentFrames {
		if frame.FrameType == "HEADERS" {
			return frame.StreamID
		}
	}
	return 1
}

func (r *report) headerPriority() map[string]any {
	for _, frame := range r.HTTP2.SentFrames {
		if frame.FrameType != "HEADERS" || frame.Priority == nil {
			continue
		}
		return map[string]any{
			"weight":    frame.Priority.Weight,
			"streamDep": frame.Priority.DependsOn,
			"exclusive": bool(frame.Priority.Exclusive),
		}
	}
	return nil
}

func (r *report) priorityFrames() []map[string]any {
	var frames []map[string]any
	for _, frame := range r.HTTP2.SentFrames {
		if frame.FrameType != "PRIORITY" || frame.Priority == nil {
			continue
		}
		frames = append(frames, map[string]any{
			"streamID": frame.StreamID,
			"priorityParam": map[string]any{
				"weight":    frame.Priority.Weight,
				"streamDep": frame.Priority.DependsOn,
				"exclusive": bool(frame.Priority.Exclusive),
			},
		})
	}
	return frames
}

// ---- helpers ----

func parseRecordSizeLimit(raw json.RawMessage) (int, bool) {
	value := strings.TrimSpace(rawString(raw))
	if value == "" {
		return 0, false
	}
	if isDecimal(value) {
		parsed, err := strconv.Atoi(value)
		return parsed, err == nil
	}
	value = strings.TrimPrefix(strings.TrimPrefix(value, "0x"), "0X")
	parsed, err := strconv.ParseInt(value, 16, 64)
	return int(parsed), err == nil
}

func rawString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	var n json.Number
	if err := json.Unmarshal(raw, &n); err == nil {
		return n.String()
	}
	return ""
}

func isDecimal(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func firstKey(m map[string]any) string {
	for key := range m {
		return key
	}
	return ""
}
