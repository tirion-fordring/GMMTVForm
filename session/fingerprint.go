package session

import (
	"GMMTVForm/common"
	"GMMTVForm/tlsconfig"
	"fmt"
	"log"
	"strings"

	"github.com/wangluozhe/requests"
	"github.com/wangluozhe/requests/transport"
)

// unsupportedCurve is X25519MLKEM768. chttp's utls (v1.8.3) cannot answer a
// HelloRetryRequest for this group, so advertising it in supported_groups
// while sending an X25519 key_share makes the handshake fail with
// "tls: CurvePreferences includes unsupported curve".
const unsupportedCurve = "4588"

// defaultJA3 is the Chrome fingerprint used before the migration. JA3 is not
// library specific, so it is kept as the fallback when tls_config.json is
// missing. X25519MLKEM768 (4588) is removed, see unsupportedCurve.
const defaultJA3 = "771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,23-43-0-11-51-45-18-27-65281-13-35-65037-5-16-17613-10,29-23-24,0"

func defaultTLSProfile() *tlsconfig.Profile {
	return &tlsconfig.Profile{
		JA3:               defaultJA3,
		PseudoHeaderOrder: []string{":method", ":authority", ":scheme", ":path"},
		UserAgent:         common.UserAgent,
		HTTP2Settings: &transport.H2Settings{
			Settings: map[string]int{
				"HEADER_TABLE_SIZE":    65536,
				"ENABLE_PUSH":          0,
				"INITIAL_WINDOW_SIZE":  6291456,
				"MAX_HEADER_LIST_SIZE": 262144,
			},
			SettingsOrder: []string{
				"HEADER_TABLE_SIZE",
				"ENABLE_PUSH",
				"INITIAL_WINDOW_SIZE",
				"MAX_HEADER_LIST_SIZE",
			},
			ConnectionFlow: 15663105,
			HeadersID:      1,
		},
	}
}

// loadTLSProfile loads the captured fingerprint once for all users.
func loadTLSProfile() *tlsconfig.Profile {
	profile, err := tlsconfig.LoadFile(common.TLSConfigPath)
	if err != nil {
		log.Printf("加载 TLS 指纹配置 %s 失败，使用内置 Chrome 指纹: %v", common.TLSConfigPath, err)
		profile = defaultTLSProfile()
	} else {
		log.Printf("已加载 TLS 指纹配置: %s", common.TLSConfigPath)
	}
	dropUnsupportedCurves(profile)
	return profile
}

// dropUnsupportedCurves removes groups the current utls cannot use. The
// captured Chrome reports advertise X25519MLKEM768, but chttp/utls v1.8.3
// cannot answer a HelloRetryRequest for it.
func dropUnsupportedCurves(profile *tlsconfig.Profile) {
	if profile == nil {
		return
	}
	profile.JA3 = dropJA3Curve(profile.JA3, unsupportedCurve)
	if profile.Extensions != nil {
		profile.Extensions.KeyShareCurves = dropValue(profile.Extensions.KeyShareCurves, unsupportedCurve)
	}
}

func dropJA3Curve(ja3, curve string) string {
	fields := strings.Split(ja3, ",")
	if len(fields) != 5 {
		return ja3
	}
	curves := strings.Split(fields[3], "-")
	kept := curves[:0]
	for _, c := range curves {
		if c != curve {
			kept = append(kept, c)
		}
	}
	fields[3] = strings.Join(kept, "-")
	return strings.Join(fields, ",")
}

func dropValue(values []string, target string) []string {
	if values == nil {
		return nil
	}
	kept := values[:0]
	for _, value := range values {
		if value != target {
			kept = append(kept, value)
		}
	}
	return kept
}

// applyFingerprint configures the session's TLS/HTTP2 fingerprint. The new
// library uses tls.HelloGolang when Ja3 is empty, which Cloudflare rejects.
func applyFingerprint(session *requests.Session, profile *tlsconfig.Profile) {
	if session == nil {
		return
	}
	if profile == nil {
		profile = defaultTLSProfile()
		dropUnsupportedCurves(profile)
	}
	profile.ApplyToSession(session)
}

// ApplyTLSJSON applies a tls.peet.ws report captured by the scrapling browser
// to an existing session, so later business requests use that fingerprint.
func ApplyTLSJSON(session *requests.Session, data []byte) error {
	if session == nil || len(data) == 0 || string(data) == "null" {
		return nil
	}
	profile, err := tlsconfig.Parse(data)
	if err != nil {
		return fmt.Errorf("解析 scrapling TLS 报告失败: %w", err)
	}
	dropUnsupportedCurves(profile)
	profile.ApplyToSession(session)
	return nil
}
