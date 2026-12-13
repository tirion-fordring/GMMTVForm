package session

import "testing"

const exampleCFToken = "CrNNeSn9aqBNAxBhfgiK72xhK1pJJAhJ07Zq4X8tahOzs3O_KkxsGklz_6U0KsmEF3RiXTldm4hWhg9M6gNw-qz8sYqZt7WsBQLOrgYMC3bNU0q1VWyIJjX9FS7OMuOSnO6dUO1CynYYX53L252A0gjffkXet8gKN-vDpw"

func TestParseCFChallenge(t *testing.T) {
	html := `window._cf_chl_opt = {
		cUPMDTk:"/event?__cf_chl_tk=` + exampleCFToken + `",
		md: 'MD-VALUE',
		mdrd: 'MDRD-VALUE',
	};`

	token, md, mdrd, ok := parseCFChallenge(html)
	if !ok {
		t.Fatal("parseCFChallenge returned ok=false")
	}
	if token != exampleCFToken {
		t.Errorf("token = %q", token)
	}
	if md != "MD-VALUE" || mdrd != "MDRD-VALUE" {
		t.Errorf("md=%q mdrd=%q", md, mdrd)
	}
}

func TestCFChallengeKeys(t *testing.T) {
	if got, want := sha256Hex("md/"+exampleCFToken), "6e4e50cfb01f839112fef4ec217bf0eb150648b040038a557f45b5fe2cd1cc3c"; got != want {
		t.Errorf("md key = %s, want %s", got, want)
	}
	if got, want := sha256Hex("mdrd/"+exampleCFToken), "b863556fe15c9011be751d75de40b162ef58ff24a8729e61da9f8b3edb18615a"; got != want {
		t.Errorf("mdrd key = %s, want %s", got, want)
	}
}

func TestParseCFChallengeMissingFields(t *testing.T) {
	if _, _, _, ok := parseCFChallenge("<html>no challenge here</html>"); ok {
		t.Error("parseCFChallenge returned ok=true for a page without _cf_chl_opt")
	}
}
