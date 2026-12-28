package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/caramelotech/flaguinho/internal/env"
	"github.com/caramelotech/flaguinho/internal/middlewares"
	"github.com/caramelotech/flaguinho/internal/mongodb/mongodbtest"
	"github.com/caramelotech/flaguinho/sdk/contenthub"
	"github.com/caramelotech/flaguinho/sdk/featureflag"
	"golang.org/x/crypto/bcrypt"
)

const (
	serviceToken = "service"
	sdkToken     = "sdk"
	adminEmail   = "admin@example.com"
	memberEmail  = "member@example.com"
	tempPassword = "temporary"
	newPassword  = "Str0ng!pass"
)

type api struct {
	t      *testing.T
	server *httptest.Server
}

func onEveryBackend(t *testing.T, test func(*testing.T, api)) {
	t.Run("jsonfile", func(t *testing.T) {
		t.Chdir(t.TempDir())
		if err := env.PrepareDataFiles(env.FilesPaths); err != nil {
			t.Fatal(err)
		}
		test(t, newAPI(t, NewRepositoryContainer()))
	})
	t.Run("mongodb", func(t *testing.T) {
		database := mongodbtest.NewDatabase(t)
		test(t, newAPI(t, NewRepositoryContainerMongodb(database.Client(), database.Name())))
	})
}

func newAPI(t *testing.T, repositories RepositoryContainer) api {
	t.Helper()
	env.Override(env.Environment{SecretKey: "secret", ServiceClientAT: serviceToken, SDKClientAT: sdkToken})

	services := NewServiceContainer(repositories)
	hash, err := bcrypt.GenerateFromPassword([]byte(tempPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := services.UserService.SeedFirstAdmins(t.Context(), map[string]string{adminEmail: string(hash)}); err != nil {
			t.Fatal(err)
		}
	}

	server := httptest.NewServer(NewRouter(services, repositories.Ready))
	t.Cleanup(server.Close)
	return api{t, server}
}

type credential func(*http.Request)

func anonymous(*http.Request) {}

func token(value string) credential {
	return func(r *http.Request) { r.Header.Set("Authorization", value) }
}

func session(cookie *http.Cookie) credential {
	return func(r *http.Request) { r.AddCookie(cookie) }
}

func (a api) call(as credential, method, path, body string) (*http.Response, string) {
	a.t.Helper()
	request, err := http.NewRequest(method, a.server.URL+path, strings.NewReader(body))
	if err != nil {
		a.t.Fatal(err)
	}
	as(request)
	response, err := a.server.Client().Do(request)
	if err != nil {
		a.t.Fatal(err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		a.t.Fatal(err)
	}
	return response, string(content)
}

func (a api) expect(status int, as credential, method, path, body string) string {
	a.t.Helper()
	response, content := a.call(as, method, path, body)
	if response.StatusCode != status {
		a.t.Errorf("%s %s = %d %q, want %d", method, path, response.StatusCode, content, status)
	}
	return content
}

func (a api) login(email, password string) credential {
	a.t.Helper()
	response, content := a.call(anonymous, "POST", "/auth/login", `{"email":"`+email+`","password":"`+password+`"}`)
	for _, cookie := range response.Cookies() {
		if cookie.Name == middlewares.SessionCookieName {
			return session(cookie)
		}
	}
	a.t.Fatalf("login %s = %d %q, want a session cookie", email, response.StatusCode, content)
	return nil
}

func (a api) loginReplacingTempPassword(email string) credential {
	a.t.Helper()
	user := a.login(email, tempPassword)
	a.expect(http.StatusNoContent, user, "PATCH", "/me/password", `{"current_password":"`+tempPassword+`","new_password":"`+newPassword+`"}`)
	return user
}

func TestRouter_FeatureFlagLifecycle(t *testing.T) { onEveryBackend(t, testFeatureFlagLifecycle) }

func testFeatureFlagLifecycle(t *testing.T, a api) {
	service, sdk := token(serviceToken), token(sdkToken)
	const flag = `{"flag_name":"checkout_v2","active":true}`

	a.expect(http.StatusUnauthorized, anonymous, "PATCH", "/featureflag/checkout", flag)
	a.expect(http.StatusUnauthorized, sdk, "PATCH", "/featureflag/checkout", flag)
	a.expect(http.StatusNoContent, service, "PATCH", "/featureflag/checkout", flag)

	for _, path := range []string{"/featureflag/checkout/all", "/v1/featureflag/checkout/all"} {
		if got := a.expect(http.StatusOK, sdk, "GET", path, ""); !strings.Contains(got, "checkout_v2") {
			t.Errorf("GET %s = %q, want checkout_v2", path, got)
		}
	}
	if got := a.expect(http.StatusOK, sdk, "GET", "/featureflag/checkout/sdk/checkout_v2", ""); !strings.Contains(got, `"status":true`) {
		t.Errorf("SDK read = %q, want true", got)
	}
	if got := a.expect(http.StatusOK, service, "GET", "/featureflag/projects", ""); !strings.Contains(got, "checkout") {
		t.Errorf("projects = %q, want checkout", got)
	}

	a.expect(http.StatusNoContent, service, "DELETE", "/featureflag/checkout/checkout_v2", "")
	a.expect(http.StatusNotFound, service, "GET", "/featureflag/checkout/checkout_v2", "")
}

func TestRouter_UserAccess(t *testing.T) { onEveryBackend(t, testUserAccess) }

func testUserAccess(t *testing.T, a api) {
	a.expect(http.StatusUnauthorized, anonymous, "POST", "/auth/login", `{"email":"`+adminEmail+`","password":"wrong"}`)

	a.expect(http.StatusForbidden, a.login(adminEmail, tempPassword), "GET", "/users", "")
	admin := a.loginReplacingTempPassword(adminEmail)

	a.expect(http.StatusBadRequest, admin, "POST", "/users", `{"email":"x@example.com","password":"x","role":"owner"}`)
	a.expect(http.StatusCreated, admin, "POST", "/users", `{"email":"`+memberEmail+`","password":"`+tempPassword+`","projects":["checkout"]}`)
	member := a.loginReplacingTempPassword(memberEmail)

	a.expect(http.StatusOK, member, "GET", "/featureflag/checkout/all", "")
	a.expect(http.StatusForbidden, member, "GET", "/featureflag/billing/all", "")
	a.expect(http.StatusForbidden, member, "GET", "/users", "")
	if got := a.expect(http.StatusOK, member, "GET", "/me", ""); !strings.Contains(got, memberEmail) || strings.Contains(got, "password_hash") {
		t.Errorf("GET /me = %q, want the member without the password hash", got)
	}

	a.expect(http.StatusNoContent, admin, "PATCH", "/users/"+memberEmail, `{"role":"member","projects":["billing"]}`)
	a.expect(http.StatusForbidden, member, "GET", "/featureflag/checkout/all", "")
	a.expect(http.StatusNoContent, admin, "POST", "/users/"+memberEmail+"/require-password-change", "")
	a.expect(http.StatusForbidden, member, "GET", "/featureflag/billing/all", "")

	a.expect(http.StatusConflict, admin, "PATCH", "/users/"+adminEmail, `{"role":"member"}`)
	a.expect(http.StatusConflict, admin, "DELETE", "/users/"+adminEmail, "")
	a.expect(http.StatusNoContent, admin, "DELETE", "/users/"+memberEmail, "")
	if got := a.expect(http.StatusOK, admin, "GET", "/users", ""); strings.Contains(got, memberEmail) {
		t.Errorf("GET /users = %q, want the member removed", got)
	}
	a.expect(http.StatusNoContent, admin, "POST", "/auth/logout", "")
}

func TestRouter_OperationalRoutes(t *testing.T) { onEveryBackend(t, testOperationalRoutes) }

func testOperationalRoutes(t *testing.T, a api) {
	a.expect(http.StatusOK, anonymous, "GET", "/ping", "")
	a.expect(http.StatusOK, anonymous, "GET", "/ready", "")
	a.expect(http.StatusUnauthorized, anonymous, "GET", "/metrics", "")
	a.expect(http.StatusOK, token(serviceToken), "GET", "/metrics", "")
	a.expect(http.StatusOK, anonymous, "GET", "/auth/login/", "")
	a.expect(http.StatusUnauthorized, anonymous, "GET", "/dashboard/", "")
	a.expect(http.StatusOK, a.login(adminEmail, tempPassword), "GET", "/dashboard/", "")

	oversized := `{"flag_name":"` + strings.Repeat("a", maxBodyBytes) + `"}`
	if response, _ := a.call(token(serviceToken), "PATCH", "/featureflag/checkout", oversized); response.StatusCode < 400 || response.StatusCode >= 500 {
		t.Errorf("oversized body = %d, want a client error", response.StatusCode)
	}
}

func TestRouter_ServesSDKs(t *testing.T) { onEveryBackend(t, testServesSDKs) }

func testServesSDKs(t *testing.T, a api) {
	const vipContent = `{"tags":["a",{"b":1}],"title":"Oi"}`
	service := token(serviceToken)
	a.expect(http.StatusNoContent, service, "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":true}`)
	a.expect(http.StatusCreated, service, "PATCH", "/contenthub", `{"key":"banner","active":true,
		"session_strategy":[{"session_id":"vip","response":`+vipContent+`},{"session_id":"default","response":"all"}],
		"balancer_strategy":[{"weight":100,"response":"all"}]}`)

	flags := featureflag.NewFeatureFlagSDK(a.server.URL, "checkout").WithToken(sdkToken).WithEventualConsistency(10 * time.Millisecond)
	contents := contenthub.NewContenthubSDK(a.server.URL).WithToken(sdkToken).WithEventualConsistency(10 * time.Millisecond)
	for _, listen := range []func(context.Context) error{flags.Listen, contents.Listen} {
		go listen(t.Context())
	}

	eventually(t, "flag loaded", func() bool { return flags.GetFeatureFlag("checkout_v2").Val() })
	eventually(t, "content loaded", func() bool { return contents.Content("banner", "vip").String() == vipContent })

	a.expect(http.StatusNoContent, service, "DELETE", "/featureflag/checkout/checkout_v2", "")
	a.expect(http.StatusOK, service, "DELETE", "/contenthub/banner", "")

	eventually(t, "deleted flag gone", func() bool { return !flags.GetFeatureFlag("checkout_v2").WithDefault(false) })
	eventually(t, "deleted content gone", func() bool { _, err := contents.Content("banner").Err(); return err != nil })
}

func TestRouter_SaveFlagKeepsOmittedStrategy(t *testing.T) {
	onEveryBackend(t, testSaveFlagKeepsOmittedStrategy)
}

func testSaveFlagKeepsOmittedStrategy(t *testing.T, a api) {
	service := token(serviceToken)
	savedPercent := func() float64 {
		t.Helper()
		var flag struct {
			Strategy struct{ Percent float64 }
		}
		decode(t, a.expect(http.StatusOK, service, "GET", "/featureflag/checkout/rollout", ""), &flag)
		return flag.Strategy.Percent
	}

	a.expect(http.StatusNoContent, service, "PATCH", "/featureflag/checkout", `{"flag_name":"rollout","active":true,"strategy":{"percent":30}}`)
	a.expect(http.StatusNoContent, service, "PATCH", "/featureflag/checkout", `{"flag_name":"rollout","active":false}`)
	if got := savedPercent(); got != 30 {
		t.Errorf("percent after omitting the strategy = %v, want 30", got)
	}

	a.expect(http.StatusNoContent, service, "PATCH", "/featureflag/checkout", `{"flag_name":"rollout","active":true,"strategy":{}}`)
	if got := savedPercent(); got != 0 {
		t.Errorf("percent after an empty strategy = %v, want 0", got)
	}
}

func TestRouter_RejectsPercentOutOfRange(t *testing.T) {
	onEveryBackend(t, testRejectsPercentOutOfRange)
}

func testRejectsPercentOutOfRange(t *testing.T, a api) {
	for percent, status := range map[string]int{
		"-1": http.StatusBadRequest, "100.1": http.StatusBadRequest,
		"0": http.StatusNoContent, "100": http.StatusNoContent,
	} {
		a.expect(status, token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"rollout","active":true,"strategy":{"percent":`+percent+`}}`)
	}
}

func TestRouter_EmptyListsAreArrays(t *testing.T) { onEveryBackend(t, testEmptyListsAreArrays) }

func testEmptyListsAreArrays(t *testing.T, a api) {
	for _, path := range []string{"/featureflag/checkout/all", "/contenthubs"} {
		if got := strings.TrimSpace(a.expect(http.StatusOK, token(sdkToken), "GET", path, "")); got != "[]" {
			t.Errorf("GET %s = %q, want []", path, got)
		}
	}
}

func TestRouter_SaveContentReplacesExisting(t *testing.T) {
	onEveryBackend(t, testSaveContentReplacesExisting)
}

func testSaveContentReplacesExisting(t *testing.T, a api) {
	type content struct {
		ID, Value, Description string
		Active                 bool
		CreatedAt              time.Time                   `json:"created_at"`
		Sessions               []struct{ Response string } `json:"session_strategy"`
		Balancer               []struct{ Response string } `json:"balancer_strategy"`
	}
	save := func(value string, active string) content {
		t.Helper()
		a.expect(http.StatusCreated, token(serviceToken), "PATCH", "/contenthub", `{"key":"banner","value":"`+value+`","description":"`+value+`","active":`+active+`,
			"session_strategy":[{"session_id":"default","response":"`+value+`"}],
			"balancer_strategy":[{"weight":100,"response":"`+value+`"}]}`)
		var saved content
		decode(t, a.expect(http.StatusOK, token(serviceToken), "GET", "/contenthub/banner", ""), &saved)
		return saved
	}

	created, updated := save("old", "true"), save("new", "false")

	if updated.Value != "new" || updated.Description != "new" || updated.Active ||
		updated.Sessions[0].Response != "new" || updated.Balancer[0].Response != "new" {
		t.Errorf("updated content = %+v, want every field replaced", updated)
	}
	if updated.ID != created.ID || !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Errorf("updated content = %+v, want the id and created_at of %+v", updated, created)
	}
}

func TestRouter_ContentHubAccess(t *testing.T) { onEveryBackend(t, testContentHubAccess) }

func testContentHubAccess(t *testing.T, a api) {
	const banner = `{"key":"banner","active":true,"balancer_strategy":[{"weight":100,"response":"all"}]}`

	pending := a.login(adminEmail, tempPassword)
	a.expect(http.StatusForbidden, pending, "PATCH", "/contenthub", banner)
	a.expect(http.StatusForbidden, pending, "GET", "/contenthubs", "")

	admin := a.loginReplacingTempPassword(adminEmail)
	a.expect(http.StatusCreated, admin, "PATCH", "/contenthub", banner)

	a.expect(http.StatusCreated, admin, "POST", "/users", `{"email":"`+memberEmail+`","password":"`+tempPassword+`"}`)
	member := a.loginReplacingTempPassword(memberEmail)
	for _, path := range []string{"/contenthubs", "/contenthub/banner", "/contenthub/sdk/banner"} {
		a.expect(http.StatusOK, member, "GET", path, "")
	}
	a.expect(http.StatusForbidden, member, "PATCH", "/contenthub", banner)
	a.expect(http.StatusForbidden, member, "DELETE", "/contenthub/banner", "")

	a.expect(http.StatusOK, admin, "DELETE", "/contenthub/banner", "")
}

func decode(t *testing.T, content string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(content), v); err != nil {
		t.Fatalf("decode %q: %v", content, err)
	}
}

func eventually(t *testing.T, what string, condition func() bool) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if condition() {
			return
		}
	}
	t.Errorf("%s: not true after 5s", what)
}
