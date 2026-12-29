package app

import (
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestSpec009_06_OldLoginRedirects(t *testing.T) {
	api := jsonfileAPI(t)
	client := api.server.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	for _, path := range []string{"/auth/login", "/auth/login/"} {
		request, err := http.NewRequest(http.MethodGet, api.server.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusFound {
			t.Errorf("009-06 GET %s = %d, want 302", path, response.StatusCode)
		}
		if got := response.Header.Get("Location"); got != "/dashboard/login" {
			t.Errorf("009-06 GET %s Location = %q, want /dashboard/login", path, got)
		}
	}
}

func TestSpec009_05_PingStaysUpWithoutDashboard(t *testing.T) {
	// A parte 503 deste cenário está em TestSpec009_05_ServerWithoutDashboardKeepsTheAPI.
	api := jsonfileAPI(t)
	api.expect(http.StatusOK, anonymous, "GET", "/ping", "")
}

func TestSpec009_07_DockerImageServesDashboardAndLogin(t *testing.T) {
	base := os.Getenv("DASHBOARD_TEST_URL")
	if base == "" {
		t.Skip("DASHBOARD_TEST_URL is not set")
	}

	client := &http.Client{}
	page, err := client.Get(base + "/dashboard/login")
	if err != nil {
		t.Fatal(err)
	}
	defer page.Body.Close()
	html, _ := io.ReadAll(page.Body)
	if page.StatusCode != http.StatusOK {
		t.Fatalf("009-07 GET /dashboard/login = %d, want 200", page.StatusCode)
	}
	if got := page.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Fatalf("009-07 Content-Type = %q, want text/html", got)
	}

	script := regexp.MustCompile(`src="([^"]+\.js)"`).FindStringSubmatch(string(html))
	if script == nil {
		t.Fatalf("009-07 HTML has no JavaScript file: %s", html)
	}
	assetURL := script[1]
	if strings.HasPrefix(assetURL, "/") {
		assetURL = base + assetURL
	}
	asset, err := client.Get(assetURL)
	if err != nil {
		t.Fatal(err)
	}
	asset.Body.Close()
	if asset.StatusCode != http.StatusOK {
		t.Fatalf("009-07 GET %s = %d, want 200", assetURL, asset.StatusCode)
	}

	login, err := client.Post(base+"/auth/login", "application/json", strings.NewReader(`{"email":"admin@example.com","password":"admin"}`))
	if err != nil {
		t.Fatal(err)
	}
	login.Body.Close()
	if login.StatusCode != http.StatusNoContent {
		t.Fatalf("009-07 POST /auth/login = %d, want 204", login.StatusCode)
	}
	found := false
	for _, cookie := range login.Cookies() {
		if cookie.Name == "ff_session" && cookie.Value != "" {
			found = true
		}
	}
	if !found {
		t.Fatal("009-07 login did not set the ff_session cookie")
	}
}
