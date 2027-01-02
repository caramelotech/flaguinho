package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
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
	sdkToken     = "sdk-checkout"
	adminEmail   = "admin@example.com"
	memberEmail  = "member@example.com"
	tempPassword = "temporary"
	newPassword  = "Str0ng!pass"
)

type adminSession struct {
	once sync.Once
	cred credential
}

type api struct {
	t            *testing.T
	server       *httptest.Server
	adminSession *adminSession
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
	env.Override(env.Environment{
		SecretKey:         "secret",
		ProjectSDKSecrets: map[string]string{"checkout": sdkToken},
	})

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
	return api{t, server, &adminSession{}}
}

// admin entra como o owner semeado e troca a senha temporária uma vez por servidor.
func (a api) admin() credential {
	a.t.Helper()
	if a.adminSession == nil {
		a.t.Fatal("admin session cache missing")
	}
	a.adminSession.once.Do(func() {
		a.adminSession.cred = a.loginReplacingTempPassword(adminEmail)
	})
	return a.adminSession.cred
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
	service, sdk := a.admin(), token(sdkToken)
	const flag = `{"flag_name":"checkout_v2","active":true}`

	a.expect(http.StatusUnauthorized, anonymous, "PATCH", "/featureflag/checkout", flag)
	a.expect(http.StatusUnauthorized, sdk, "PATCH", "/featureflag/checkout", flag)
	id := flagID(t, a.expect(http.StatusOK, service, "PATCH", "/featureflag/checkout", flag))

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

	a.expect(http.StatusNoContent, service, "DELETE", "/featureflag/checkout/checkout_v2", `{"id":"`+id+`","version":1}`)
	a.expect(http.StatusNotFound, service, "GET", "/featureflag/checkout/checkout_v2", "")
}

func TestRouter_UserAccess(t *testing.T) { onEveryBackend(t, testUserAccess) }

func testUserAccess(t *testing.T, a api) {
	a.expect(http.StatusUnauthorized, anonymous, "POST", "/auth/login", `{"email":"`+adminEmail+`","password":"wrong"}`)

	a.expect(http.StatusForbidden, a.login(adminEmail, tempPassword), "GET", "/users", "")
	admin := a.loginReplacingTempPassword(adminEmail)

	a.expect(http.StatusBadRequest, admin, "POST", "/users", `{"email":"x@example.com","password":"x","owner":false,"grants":[{"project":"checkout","role":"reader"}]}`)
	a.expect(http.StatusCreated, admin, "POST", "/users", `{"email":"`+memberEmail+`","password":"`+tempPassword+`","owner":false,"grants":[{"project":"checkout","role":"writer"}]}`)
	member := a.loginReplacingTempPassword(memberEmail)

	a.expect(http.StatusOK, member, "GET", "/featureflag/checkout/all", "")
	a.expect(http.StatusForbidden, member, "GET", "/featureflag/billing/all", "")
	a.expect(http.StatusForbidden, member, "GET", "/users", "")
	if got := a.expect(http.StatusOK, member, "GET", "/me", ""); !strings.Contains(got, memberEmail) || strings.Contains(got, "password_hash") {
		t.Errorf("GET /me = %q, want the member without the password hash", got)
	}

	a.expect(http.StatusNoContent, admin, "PATCH", "/users/"+memberEmail, `{"owner":false,"grants":[{"project":"billing","role":"writer"}]}`)
	a.expect(http.StatusForbidden, member, "GET", "/featureflag/checkout/all", "")
	a.expect(http.StatusNoContent, admin, "POST", "/users/"+memberEmail+"/require-password-change", "")
	a.expect(http.StatusForbidden, member, "GET", "/featureflag/billing/all", "")

	a.expect(http.StatusConflict, admin, "PATCH", "/users/"+adminEmail, `{"owner":false,"grants":[]}`)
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
	a.expect(http.StatusOK, a.login(adminEmail, tempPassword), "GET", "/metrics", "")

	oversized := `{"flag_name":"` + strings.Repeat("a", maxBodyBytes) + `"}`
	if response, _ := a.call(a.admin(), "PATCH", "/featureflag/checkout", oversized); response.StatusCode < 400 || response.StatusCode >= 500 {
		t.Errorf("oversized body = %d, want a client error", response.StatusCode)
	}
}

func TestRouter_ServesSDKs(t *testing.T) { onEveryBackend(t, testServesSDKs) }

func testServesSDKs(t *testing.T, a api) {
	const vipContent = `{"tags":["a",{"b":1}],"title":"Oi"}`
	owner := a.admin()
	service := owner
	id := flagID(t, a.expect(http.StatusOK, service, "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":true}`))
	a.expect(http.StatusCreated, owner, "PATCH", "/contenthub", `{"key":"banner","active":true,
		"session_strategy":[{"session_id":"vip","response":`+vipContent+`},{"session_id":"default","response":"all"}],
		"balancer_strategy":[{"weight":100,"response":"all"}]}`)

	flags := featureflag.NewFeatureFlagSDK(a.server.URL, "checkout").WithToken(sdkToken).WithEventualConsistency(10 * time.Millisecond)
	contents := contenthub.NewContenthubSDK(a.server.URL).WithToken(sdkToken).WithEventualConsistency(10 * time.Millisecond)
	for _, listen := range []func(context.Context) error{flags.Listen, contents.Listen} {
		go listen(t.Context())
	}

	eventually(t, "flag loaded", func() bool { return flags.GetFeatureFlag("checkout_v2").Val() })
	eventually(t, "content loaded", func() bool { return contents.Content("banner", "vip").String() == vipContent })

	a.expect(http.StatusNoContent, service, "DELETE", "/featureflag/checkout/checkout_v2", `{"id":"`+id+`","version":1}`)
	a.expect(http.StatusOK, owner, "DELETE", "/contenthub/banner", "")

	eventually(t, "deleted flag gone", func() bool { return !flags.GetFeatureFlag("checkout_v2").WithDefault(false) })
	eventually(t, "deleted content gone", func() bool { _, err := contents.Content("banner").Err(); return err != nil })
}

func TestRouter_StaleFlagUpdateConflictsOnEveryBackend(t *testing.T) {
	onEveryBackend(t, testStaleFlagUpdateConflicts)
}

func testStaleFlagUpdateConflicts(t *testing.T, a api) {
	service := a.admin()
	id := flagID(t, a.expect(http.StatusOK, service, "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":true}`))
	a.expect(http.StatusOK, service, "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":false,"id":"`+id+`","version":1}`)
	body := a.expect(http.StatusConflict, service, "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":true,"id":"`+id+`","version":1}`)
	var current struct {
		Active  bool `json:"active"`
		Version int  `json:"version"`
	}
	decode(t, body, &current)
	if current.Active || current.Version != 2 {
		t.Errorf("stale PATCH body = %s, want active false version 2", body)
	}
}

func flagID(t *testing.T, content string) string {
	t.Helper()
	var flag struct {
		ID string `json:"id"`
	}
	decode(t, content, &flag)
	return flag.ID
}

func TestRouter_DeletedFlagRejectsOldEditOnEveryBackend(t *testing.T) {
	onEveryBackend(t, testDeletedFlagRejectsOldEdit)
}

func testDeletedFlagRejectsOldEdit(t *testing.T, a api) {
	const create = `{"flag_name":"checkout_v2","active":true}`
	service := a.admin()
	id := flagID(t, a.expect(http.StatusOK, service, "PATCH", "/featureflag/checkout", create))
	oldEdit := `{"flag_name":"checkout_v2","active":false,"id":"` + id + `","version":1}`
	oldDelete := `{"id":"` + id + `","version":1}`
	a.expect(http.StatusNoContent, service, "DELETE", "/featureflag/checkout/checkout_v2", oldDelete)

	a.expect(http.StatusNotFound, service, "PATCH", "/featureflag/checkout", oldEdit)
	a.expect(http.StatusNotFound, service, "GET", "/featureflag/checkout/checkout_v2", "")

	newID := flagID(t, a.expect(http.StatusOK, service, "PATCH", "/featureflag/checkout", create))
	for _, conflict := range []string{
		a.expect(http.StatusConflict, service, "PATCH", "/featureflag/checkout", oldEdit),
		a.expect(http.StatusConflict, service, "DELETE", "/featureflag/checkout/checkout_v2", oldDelete),
	} {
		if got := flagID(t, conflict); got != newID {
			t.Errorf("409 id = %s, want the recreated flag %s", got, newID)
		}
	}
	a.expect(http.StatusBadRequest, service, "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","id":"not-a-uuid","version":1}`)
}

func TestRouter_ConcurrentFlagUpdates(t *testing.T) {
	onEveryBackend(t, testConcurrentFlagUpdates)
}

func testConcurrentFlagUpdates(t *testing.T, a api) {
	service := a.admin()
	id := flagID(t, a.expect(http.StatusOK, service, "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":true}`))

	payloads := []string{
		`{"flag_name":"checkout_v2","active":false,"id":"` + id + `","version":1}`,
		`{"flag_name":"checkout_v2","active":true,"id":"` + id + `","version":1}`,
	}
	statuses := make([]int, len(payloads))
	bodies := make([]string, len(payloads))
	errs := make([]error, len(payloads))
	var wg sync.WaitGroup
	for i, payload := range payloads {
		wg.Add(1)
		go func(i int, payload string) {
			defer wg.Done()
			request, err := http.NewRequest(http.MethodPatch, a.server.URL+"/featureflag/checkout", strings.NewReader(payload))
			if err != nil {
				errs[i] = err
				return
			}
			service(request)
			request.Header.Set("Content-Type", "application/json")
			response, err := a.server.Client().Do(request)
			if err != nil {
				errs[i] = err
				return
			}
			defer response.Body.Close()
			content, err := io.ReadAll(response.Body)
			if err != nil {
				errs[i] = err
				return
			}
			statuses[i] = response.StatusCode
			bodies[i] = string(content)
		}(i, payload)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}

	ok, conflict := 0, 0
	var conflictBody string
	for i, status := range statuses {
		switch status {
		case http.StatusOK:
			ok++
		case http.StatusConflict:
			conflict++
			conflictBody = bodies[i]
		default:
			t.Errorf("concurrent update status = %d %q, want 200 or 409", status, bodies[i])
		}
	}
	if ok != 1 || conflict != 1 {
		t.Errorf("concurrent updates ok=%d conflict=%d, want 1 and 1", ok, conflict)
	}

	var current struct {
		Active  bool `json:"active"`
		Version int  `json:"version"`
	}
	decode(t, conflictBody, &current)
	if current.Version != 2 {
		t.Errorf("concurrent update 409 body = %s, want version 2", conflictBody)
	}

	listed := a.expect(http.StatusOK, service, "GET", "/featureflag/checkout/all", "")
	var flags []struct {
		FlagName string `json:"flag_name"`
		Active   bool   `json:"active"`
		Version  int    `json:"version"`
	}
	decode(t, listed, &flags)
	if len(flags) != 1 || flags[0].FlagName != "checkout_v2" || flags[0].Version != 2 {
		t.Errorf("GET /all = %s, want checkout_v2 version 2", listed)
	}
	if flags[0].Active != current.Active {
		t.Errorf("GET /all active = %v, want the 409 current active %v", flags[0].Active, current.Active)
	}
}

func TestRouter_ConcurrentFlagDeletes(t *testing.T) {
	onEveryBackend(t, testConcurrentFlagDeletes)
}

func testConcurrentFlagDeletes(t *testing.T, a api) {
	service := a.admin()
	id := flagID(t, a.expect(http.StatusOK, service, "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":true}`))

	statuses := make([]int, 2)
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			request, err := http.NewRequest(http.MethodDelete, a.server.URL+"/featureflag/checkout/checkout_v2", strings.NewReader(`{"id":"`+id+`","version":1}`))
			if err != nil {
				errs[i] = err
				return
			}
			service(request)
			request.Header.Set("Content-Type", "application/json")
			response, err := a.server.Client().Do(request)
			if err != nil {
				errs[i] = err
				return
			}
			response.Body.Close()
			statuses[i] = response.StatusCode
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}

	noContent, missing := 0, 0
	for _, status := range statuses {
		switch status {
		case http.StatusNoContent:
			noContent++
		case http.StatusNotFound:
			missing++
		default:
			t.Errorf("concurrent delete status = %d, want 204 or 404", status)
		}
	}
	if strings.HasSuffix(t.Name(), "/mongodb") {
		if noContent != 1 || missing != 1 {
			t.Errorf("concurrent deletes 204=%d 404=%d, want one 204 and one 404", noContent, missing)
		}
	} else if noContent < 1 || noContent+missing != len(statuses) {
		t.Errorf("concurrent deletes 204=%d 404=%d, want at least one 204 and the rest 204 or 404", noContent, missing)
	}
	a.expect(http.StatusNotFound, service, "GET", "/featureflag/checkout/checkout_v2", "")
}

func TestRouter_ConcurrentFlagCreates(t *testing.T) {
	onEveryBackend(t, testConcurrentFlagCreates)
}

func testConcurrentFlagCreates(t *testing.T, a api) {
	service := a.admin()
	statuses := make([]int, 2)
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			request, err := http.NewRequest(http.MethodPatch, a.server.URL+"/featureflag/checkout", strings.NewReader(`{"flag_name":"checkout_v2","active":true}`))
			if err != nil {
				errs[i] = err
				return
			}
			service(request)
			response, err := a.server.Client().Do(request)
			if err != nil {
				errs[i] = err
				return
			}
			response.Body.Close()
			statuses[i] = response.StatusCode
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}

	ok, conflict := 0, 0
	for _, status := range statuses {
		switch status {
		case http.StatusOK:
			ok++
		case http.StatusConflict:
			conflict++
		default:
			t.Errorf("concurrent create status = %d, want 200 or 409", status)
		}
	}
	if ok != 1 || conflict != 1 {
		t.Errorf("concurrent creates ok=%d conflict=%d, want 1 and 1", ok, conflict)
	}

	listed := a.expect(http.StatusOK, service, "GET", "/featureflag/checkout/all", "")
	var flags []struct {
		FlagName string `json:"flag_name"`
		Version  int    `json:"version"`
	}
	decode(t, listed, &flags)
	if len(flags) != 1 || flags[0].FlagName != "checkout_v2" || flags[0].Version != 1 {
		t.Errorf("GET /all = %s, want a single checkout_v2 version 1", listed)
	}
}

func TestRouter_SaveFlagKeepsOmittedStrategy(t *testing.T) {
	onEveryBackend(t, testSaveFlagKeepsOmittedStrategy)
}

func testSaveFlagKeepsOmittedStrategy(t *testing.T, a api) {
	service := a.admin()
	savedPercent := func() float64 {
		t.Helper()
		var flag struct {
			Strategy struct{ Percent float64 }
		}
		decode(t, a.expect(http.StatusOK, service, "GET", "/featureflag/checkout/rollout", ""), &flag)
		return flag.Strategy.Percent
	}

	a.expect(http.StatusOK, service, "PATCH", "/featureflag/checkout", `{"flag_name":"rollout","active":true,"strategy":{"percent":30}}`)
	a.expect(http.StatusOK, service, "PATCH", "/featureflag/checkout?force=true", `{"flag_name":"rollout","active":false}`)
	if got := savedPercent(); got != 30 {
		t.Errorf("percent after omitting the strategy = %v, want 30", got)
	}

	a.expect(http.StatusOK, service, "PATCH", "/featureflag/checkout?force=true", `{"flag_name":"rollout","active":true,"strategy":{}}`)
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
		"0": http.StatusOK, "100": http.StatusOK,
	} {
		a.expect(status, a.admin(), "PATCH", "/featureflag/checkout?force=true", `{"flag_name":"rollout","active":true,"strategy":{"percent":`+percent+`}}`)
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
	owner := a.loginReplacingTempPassword(adminEmail)
	save := func(value string, active string) content {
		t.Helper()
		a.expect(http.StatusCreated, owner, "PATCH", "/contenthub", `{"key":"banner","value":"`+value+`","description":"`+value+`","active":`+active+`,
			"session_strategy":[{"session_id":"default","response":"`+value+`"}],
			"balancer_strategy":[{"weight":100,"response":"`+value+`"}]}`)
		var saved content
		decode(t, a.expect(http.StatusOK, owner, "GET", "/contenthub/banner", ""), &saved)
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

	a.expect(http.StatusCreated, admin, "POST", "/users", `{"email":"`+memberEmail+`","password":"`+tempPassword+`","owner":false,"grants":[]}`)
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
