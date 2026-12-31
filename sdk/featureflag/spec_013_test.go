package featureflag

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSpec013_36_SDKReadsFlagWithProjectSecret(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/featureflag/checkout/all" || r.Header.Get("Authorization") != "sdk-checkout" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"flag_name":"checkout_v2","active":true}]`))
	}))
	t.Cleanup(server.Close)

	sdk := NewFeatureFlagSDK(server.URL, "checkout").WithToken("sdk-checkout")
	if err := sdk.refreshFlags(context.Background()); err != nil {
		t.Fatalf("013-36 refresh: %v", err)
	}
	got, err := sdk.GetFeatureFlag("checkout_v2").Err()
	if err != nil || !got {
		t.Fatalf("013-36 cache checkout_v2 = (%v, %v), want true", got, err)
	}
}
