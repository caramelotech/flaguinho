package contenthub

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSpec013_37_ContentHubSDKReadsWithProjectSecret(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/contenthubs" || r.Header.Get("Authorization") != "sdk-checkout" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"key":"banner","balancer_strategy":[{"weight":100,"response":"on"}]}]`))
	}))
	t.Cleanup(server.Close)

	sdk := NewContenthubSDK(server.URL).WithToken("sdk-checkout")
	if err := sdk.refreshContents(context.Background()); err != nil {
		t.Fatalf("013-37 refresh: %v", err)
	}
	value, err := sdk.Content("banner").Err()
	if err != nil || string(value) != `"on"` {
		t.Fatalf("013-37 cache banner = (%s, %v), want \"on\"", value, err)
	}
}
