package captcha

import (
	"context"
	"testing"
)

func TestSolveTurnstile(t *testing.T) {
	ctx := context.Background()
	pageUrl := "https://register.gmm-tv.com/event/jasper-temptation-concert/form?consent=1&round=9"
	siteKey := "0x4AAAAAAFSGOd9TrJvhIiyb"
	turnstile, err := SolveTurnstile(ctx, siteKey, pageUrl)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(turnstile)
}
