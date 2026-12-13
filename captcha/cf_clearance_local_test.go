package captcha

import (
	"context"
	"encoding/json"
	"os"
	"os/signal"
	"syscall"
	"testing"
)

func TestFetchLocal(t *testing.T) {
	ctx, _ := signal.NotifyContext(
		context.Background(),
		os.Interrupt,    // Ctrl+C
		syscall.SIGTERM, // 普通 kill
	)
	local, err := FetchLocal(ctx, "https://register.gmm-tv.com/event", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	marshal, err := json.Marshal(local.Cookies)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(string(marshal))
}
