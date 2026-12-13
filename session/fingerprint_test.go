package session

import (
	"GMMTVForm/tlsconfig"
	"reflect"
	"strings"
	"testing"

	"github.com/wangluozhe/requests/transport"
)

func TestDefaultProfileDropsUnsupportedCurve(t *testing.T) {
	profile := defaultTLSProfile()
	dropUnsupportedCurves(profile)

	if strings.Contains(profile.JA3, unsupportedCurve) {
		t.Errorf("default JA3 still contains curve %s: %s", unsupportedCurve, profile.JA3)
	}
	if !strings.Contains(profile.JA3, ",29-23-24,0") {
		t.Errorf("default JA3 lost the remaining curves: %s", profile.JA3)
	}

	extensions := transport.ToTLSExtensions(profile.Extensions)
	if _, err := extensions.StringToSpec(profile.JA3, profile.UserAgent, false, false); err != nil {
		t.Fatalf("JA3 rejected by chttp: %v", err)
	}
}

func TestDropJA3Curve(t *testing.T) {
	const ja3 = "771,4865,-0-43-11,4588-29-23-24,0"
	if got, want := dropJA3Curve(ja3, "4588"), "771,4865,-0-43-11,29-23-24,0"; got != want {
		t.Errorf("dropJA3Curve() = %q, want %q", got, want)
	}
	if got := dropJA3Curve("invalid", "4588"); got != "invalid" {
		t.Errorf("dropJA3Curve(invalid) = %q, want unchanged", got)
	}
}

func TestDropUnsupportedCurveFromLoadedProfile(t *testing.T) {
	profile := &tlsconfig.Profile{
		JA3: "771,4865,0-43,4588-29-23-24,0",
		Extensions: &transport.Extensions{
			KeyShareCurves: []string{"GREASE", "4588", "X25519", "P256"},
		},
	}
	dropUnsupportedCurves(profile)

	if strings.Contains(profile.JA3, unsupportedCurve) {
		t.Errorf("JA3 still contains %s: %s", unsupportedCurve, profile.JA3)
	}
	want := []string{"GREASE", "X25519", "P256"}
	if !reflect.DeepEqual(profile.Extensions.KeyShareCurves, want) {
		t.Errorf("KeyShareCurves = %v, want %v", profile.Extensions.KeyShareCurves, want)
	}
}
