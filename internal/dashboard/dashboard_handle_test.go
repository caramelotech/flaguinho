package dashboard

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

const indexHTML = "<!doctype html><title>painel</title>"

func builtHandler() *Handler {
	return newHandler(fstest.MapFS{
		"index.html":             {Data: []byte(indexHTML)},
		"assets/index-abc123.js": {Data: []byte("console.log('painel')")},
	})
}

func get(t *testing.T, handler *Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	for pattern, route := range handler.GetRoutes() {
		mux.HandleFunc(pattern, route)
	}
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	return recorder
}

func TestSpec009_01_DashboardOpensWithoutSession(t *testing.T) {
	response := get(t, builtHandler(), "/dashboard/")
	if response.Code != http.StatusOK {
		t.Fatalf("009-01 GET /dashboard/ = %d, want 200", response.Code)
	}
	if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Fatalf("009-01 Content-Type = %q, want text/html", got)
	}
	if body := response.Body.String(); body != indexHTML {
		t.Fatalf("009-01 body = %q, want the index.html", body)
	}
	if got := response.Header().Get("Cache-Control"); got != "no-cache" {
		t.Fatalf("009-01 Cache-Control = %q, want no-cache", got)
	}
}

func TestSpec009_02_ScreenRouteReturnsTheApp(t *testing.T) {
	response := get(t, builtHandler(), "/dashboard/flags/checkout")
	if response.Code != http.StatusOK {
		t.Fatalf("009-02 GET /dashboard/flags/checkout = %d, want 200", response.Code)
	}
	if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Fatalf("009-02 Content-Type = %q, want text/html", got)
	}
	if body := response.Body.String(); body != indexHTML {
		t.Fatalf("009-02 body = %q, want the index.html", body)
	}
}

func TestSpec009_03_HashedAssetHasLongCache(t *testing.T) {
	response := get(t, builtHandler(), "/dashboard/assets/index-abc123.js")
	if response.Code != http.StatusOK {
		t.Fatalf("009-03 GET asset = %d, want 200", response.Code)
	}
	if body := response.Body.String(); body != "console.log('painel')" {
		t.Fatalf("009-03 body = %q, want the file", body)
	}
	if got := response.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Fatalf("009-03 Cache-Control = %q, want the long cache", got)
	}
}

func TestSpec009_04_MissingFileIsNotFound(t *testing.T) {
	for _, path := range []string{"/dashboard/assets/index-old.js", "/dashboard/assets/", "/dashboard/app.js"} {
		response := get(t, builtHandler(), path)
		if response.Code != http.StatusNotFound {
			t.Errorf("009-04 GET %s = %d, want 404", path, response.Code)
		}
		if body := response.Body.String(); body == indexHTML {
			t.Errorf("009-04 GET %s returned the index.html", path)
		}
	}
}

func TestSpec009_05_ServerWithoutDashboardKeepsTheAPI(t *testing.T) {
	response := get(t, newHandler(fstest.MapFS{".gitkeep": {}}), "/dashboard/login")
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("009-05 GET /dashboard/login = %d, want 503", response.Code)
	}
	if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
		t.Fatalf("009-05 Content-Type = %q, want text/plain", got)
	}
	body, _ := io.ReadAll(response.Body)
	if !strings.Contains(string(body), "make web") {
		t.Fatalf("009-05 body = %q, want it to cite make web", body)
	}
}

func TestSpec009_65_FlagNameWithDotReturnsTheApp(t *testing.T) {
	response := get(t, builtHandler(), "/dashboard/flags/checkout/checkout.v2")
	if response.Code != http.StatusOK {
		t.Fatalf("009-65 GET flag with a dot = %d, want 200", response.Code)
	}
	if body := response.Body.String(); body != indexHTML {
		t.Fatalf("009-65 body = %q, want the index.html", body)
	}
}
