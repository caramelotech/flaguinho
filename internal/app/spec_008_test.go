package app

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/caramelotech/flaguinho/internal/env"
	"github.com/caramelotech/flaguinho/internal/middlewares"
)

func jsonfileAPI(t *testing.T) api {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := env.PrepareDataFiles(env.FilesPaths); err != nil {
		t.Fatal(err)
	}
	return newAPI(t, NewRepositoryContainer())
}

func (a api) do(as credential, method, path, body string, headers map[string]string) (int, string) {
	a.t.Helper()
	request, err := http.NewRequest(method, a.server.URL+path, strings.NewReader(body))
	if err != nil {
		a.t.Fatal(err)
	}
	as(request)
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := a.server.Client().Do(request)
	if err != nil {
		a.t.Fatal(err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		a.t.Fatal(err)
	}
	return response.StatusCode, string(content)
}

func (a api) sessionCookie() string {
	a.t.Helper()
	a.loginReplacingTempPassword(adminEmail)
	response, content := a.call(anonymous, "POST", "/auth/login", `{"email":"`+adminEmail+`","password":"`+newPassword+`"}`)
	for _, cookie := range response.Cookies() {
		if cookie.Name == middlewares.SessionCookieName {
			return cookie.Value
		}
	}
	a.t.Fatalf("login %s = %d %q, want a session cookie", adminEmail, response.StatusCode, content)
	return ""
}

const legacyFlagID = "7c9e6679-7425-40de-944b-e07fc1f90ae7"

// createCheckoutFlag cria checkout_v2 ligada e devolve o id dela.
func createCheckoutFlag(t *testing.T, a api) string {
	t.Helper()
	status, body := a.do(token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":true}`, nil)
	if status != http.StatusOK {
		t.Fatalf("create checkout_v2 = %d %q, want 200", status, body)
	}
	return decodeFlag(t, body)["id"].(string)
}

// recreateCheckoutFlag apaga e recria checkout_v2 e devolve o id novo.
func recreateCheckoutFlag(t *testing.T, a api) string {
	t.Helper()
	a.expect(http.StatusNoContent, token(serviceToken), "DELETE", "/featureflag/checkout/checkout_v2?force=true", "")
	return createCheckoutFlag(t, a)
}

func writeLegacyCheckoutFlag(t *testing.T) {
	t.Helper()
	content := `{
  "checkout": {
    "checkout_v2": {
      "id": "` + legacyFlagID + `",
      "project": "checkout",
      "flag_name": "checkout_v2",
      "strategy": {"with_strategy": false, "session_id": {}, "percent": 0, "qtd_call": 0},
      "active": true,
      "created_at": "2026-12-27T12:00:00Z"
    }
  }
}`
	if err := os.WriteFile(env.FilePath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func decodeFlag(t *testing.T, content string) map[string]any {
	t.Helper()
	var flag map[string]any
	decode(t, content, &flag)
	return flag
}

func listedCheckoutFlag(t *testing.T, content string) map[string]any {
	t.Helper()
	var flags []map[string]any
	decode(t, content, &flags)
	for _, flag := range flags {
		if flag["flag_name"] == "checkout_v2" {
			return flag
		}
	}
	t.Fatalf("GET /all = %s, want checkout_v2", content)
	return nil
}

func TestSpec008_01_CreateWithoutVersionWritesVersion1(t *testing.T) {
	a := jsonfileAPI(t)
	status, body := a.do(token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":true}`, nil)
	if status != http.StatusOK {
		t.Fatalf("008-01 PATCH = %d %q, want 200", status, body)
	}
	created := decodeFlag(t, body)
	if created["flag_name"] != "checkout_v2" || created["version"] != float64(1) {
		t.Fatalf("008-01 body = %s, want flag_name checkout_v2 and version 1", body)
	}
	got := a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/checkout_v2", "")
	if decodeFlag(t, got)["version"] != float64(1) {
		t.Fatalf("008-01 GET = %s, want version 1", got)
	}
}

func TestSpec008_02_UpdateWithCurrentVersionIncrementsVersion(t *testing.T) {
	a := jsonfileAPI(t)
	id := createCheckoutFlag(t, a)
	status, body := a.do(token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":false,"id":"`+id+`","version":1}`, nil)
	if status != http.StatusOK {
		t.Fatalf("008-02 PATCH = %d %q, want 200", status, body)
	}
	saved := decodeFlag(t, body)
	if saved["active"] != false || saved["version"] != float64(2) {
		t.Fatalf("008-02 body = %s, want active false and version 2", body)
	}
	listed := listedCheckoutFlag(t, a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/all", ""))
	if listed["active"] != false || listed["version"] != float64(2) {
		t.Fatalf("008-02 GET /all = %+v, want active false and version 2", listed)
	}
}

func TestSpec008_03_StaleVersionReturns409WithCurrentRecord(t *testing.T) {
	a := jsonfileAPI(t)
	id := createCheckoutFlag(t, a)
	if status, body := a.do(token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":false,"id":"`+id+`","version":1}`, nil); status != http.StatusOK {
		t.Fatalf("008-03 Ana PATCH = %d %q, want 200", status, body)
	}
	status, body := a.do(token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":true,"id":"`+id+`","version":1}`, nil)
	if status != http.StatusConflict {
		t.Fatalf("008-03 Bruno PATCH = %d %q, want 409", status, body)
	}
	current := decodeFlag(t, body)
	if current["flag_name"] != "checkout_v2" || current["active"] != false || current["version"] != float64(2) {
		t.Fatalf("008-03 body = %s, want current checkout_v2 active false version 2", body)
	}
	listed := listedCheckoutFlag(t, a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/all", ""))
	if listed["active"] != false || listed["version"] != float64(2) {
		t.Fatalf("008-03 GET /all = %+v, want active false and version 2", listed)
	}
}

func TestSpec008_04_ForceWritesDespiteStaleVersion(t *testing.T) {
	a := jsonfileAPI(t)
	id := createCheckoutFlag(t, a)
	if status, body := a.do(token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":true,"id":"`+id+`","version":1}`, nil); status != http.StatusOK {
		t.Fatalf("008-04 setup PATCH = %d %q, want 200", status, body)
	}
	status, body := a.do(token(serviceToken), "PATCH", "/featureflag/checkout?force=true", `{"flag_name":"checkout_v2","active":false,"id":"`+id+`","version":1}`, nil)
	if status != http.StatusOK {
		t.Fatalf("008-04 PATCH = %d %q, want 200", status, body)
	}
	saved := decodeFlag(t, body)
	if saved["active"] != false || saved["version"] != float64(3) {
		t.Fatalf("008-04 body = %s, want active false and version 3", body)
	}
	listed := listedCheckoutFlag(t, a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/all", ""))
	if listed["active"] != false || listed["version"] != float64(3) {
		t.Fatalf("008-04 GET /all = %+v, want active false and version 3", listed)
	}
}

func TestSpec008_05_ListReturnsVersion(t *testing.T) {
	a := jsonfileAPI(t)
	createCheckoutFlag(t, a)
	status, body := a.do(token(serviceToken), "GET", "/featureflag/checkout/all", "", nil)
	if status != http.StatusOK {
		t.Fatalf("008-05 GET /all = %d %q, want 200", status, body)
	}
	listed := listedCheckoutFlag(t, body)
	if listed["version"] != float64(1) {
		t.Fatalf("008-05 item = %+v, want version 1", listed)
	}
}

func TestSpec008_06_GetByKeyReturnsIDAndVersion(t *testing.T) {
	a := jsonfileAPI(t)
	id := createCheckoutFlag(t, a)
	status, body := a.do(token(serviceToken), "GET", "/featureflag/checkout/checkout_v2", "", nil)
	if status != http.StatusOK {
		t.Fatalf("008-06 GET = %d %q, want 200", status, body)
	}
	flag := decodeFlag(t, body)
	if flag["flag_name"] != "checkout_v2" || flag["id"] != id || flag["version"] != float64(1) {
		t.Fatalf("008-06 body = %s, want flag_name checkout_v2, id %s and version 1", body, id)
	}
}

func TestSpec008_07_LegacyDocumentAcceptsVersion1(t *testing.T) {
	a := jsonfileAPI(t)
	writeLegacyCheckoutFlag(t)
	status, body := a.do(token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":false,"id":"`+legacyFlagID+`","version":1}`, nil)
	if status != http.StatusOK {
		t.Fatalf("008-07 PATCH = %d %q, want 200", status, body)
	}
	if decodeFlag(t, body)["version"] != float64(2) {
		t.Fatalf("008-07 body = %s, want version 2", body)
	}
	got := a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/checkout_v2", "")
	if decodeFlag(t, got)["version"] != float64(2) {
		t.Fatalf("008-07 GET = %s, want version 2", got)
	}
}

func TestSpec008_26_DeleteWithCurrentVersionReturns204(t *testing.T) {
	a := jsonfileAPI(t)
	id := createCheckoutFlag(t, a)
	status, body := a.do(token(serviceToken), "DELETE", "/featureflag/checkout/checkout_v2", `{"id":"`+id+`","version":1}`, nil)
	if status != http.StatusNoContent {
		t.Fatalf("008-26 DELETE = %d %q, want 204", status, body)
	}
	a.expect(http.StatusNotFound, token(serviceToken), "GET", "/featureflag/checkout/checkout_v2", "")
}

func TestSpec008_27_DeleteWithStaleVersionReturns409(t *testing.T) {
	a := jsonfileAPI(t)
	id := createCheckoutFlag(t, a)
	if status, body := a.do(token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":false,"id":"`+id+`","version":1}`, nil); status != http.StatusOK {
		t.Fatalf("008-27 Ana PATCH = %d %q, want 200", status, body)
	}
	status, body := a.do(token(serviceToken), "DELETE", "/featureflag/checkout/checkout_v2", `{"id":"`+id+`","version":1}`, nil)
	if status != http.StatusConflict {
		t.Fatalf("008-27 Bruno DELETE = %d %q, want 409", status, body)
	}
	current := decodeFlag(t, body)
	if current["flag_name"] != "checkout_v2" || current["active"] != false || current["version"] != float64(2) {
		t.Fatalf("008-27 body = %s, want current checkout_v2 active false version 2", body)
	}
	listed := listedCheckoutFlag(t, a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/all", ""))
	if listed["active"] != false || listed["version"] != float64(2) {
		t.Fatalf("008-27 GET /all = %+v, want active false and version 2", listed)
	}
}

func TestSpec008_28_DeleteWithoutVersionReturns409(t *testing.T) {
	a := jsonfileAPI(t)
	createCheckoutFlag(t, a)
	status, body := a.do(token(serviceToken), "DELETE", "/featureflag/checkout/checkout_v2", "", nil)
	if status != http.StatusConflict {
		t.Fatalf("008-28 DELETE = %d %q, want 409", status, body)
	}
	current := decodeFlag(t, body)
	if current["flag_name"] != "checkout_v2" || current["active"] != true || current["version"] != float64(1) {
		t.Fatalf("008-28 body = %s, want current checkout_v2 active true version 1", body)
	}
	listed := listedCheckoutFlag(t, a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/all", ""))
	if listed["active"] != true || listed["version"] != float64(1) {
		t.Fatalf("008-28 GET /all = %+v, want active true and version 1", listed)
	}
}

func TestSpec008_29_DeleteWithForceIgnoresVersion(t *testing.T) {
	a := jsonfileAPI(t)
	id := createCheckoutFlag(t, a)
	if status, body := a.do(token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":true,"id":"`+id+`","version":1}`, nil); status != http.StatusOK {
		t.Fatalf("008-29 setup PATCH = %d %q, want 200", status, body)
	}
	status, body := a.do(token(serviceToken), "DELETE", "/featureflag/checkout/checkout_v2?force=true", "", nil)
	if status != http.StatusNoContent {
		t.Fatalf("008-29 DELETE = %d %q, want 204", status, body)
	}
	a.expect(http.StatusNotFound, token(serviceToken), "GET", "/featureflag/checkout/checkout_v2", "")
}

func TestSpec008_30_LegacyDocumentAcceptsDeleteVersion1(t *testing.T) {
	a := jsonfileAPI(t)
	writeLegacyCheckoutFlag(t)
	status, body := a.do(token(serviceToken), "DELETE", "/featureflag/checkout/checkout_v2", `{"id":"`+legacyFlagID+`","version":1}`, nil)
	if status != http.StatusNoContent {
		t.Fatalf("008-30 DELETE = %d %q, want 204", status, body)
	}
	a.expect(http.StatusNotFound, token(serviceToken), "GET", "/featureflag/checkout/checkout_v2", "")
}

func TestSpec008_31_DashboardDeleteSendsVersion(t *testing.T) {
	result := runDashboardScenario(t, "008-31")
	var del dashboardRequest
	for _, req := range result.Requests {
		if req.Method == "DELETE" {
			del = req
			break
		}
	}
	if del.ID == "" || del.Version != 1 || del.Status != http.StatusNoContent {
		t.Fatalf("008-31 DELETE = %+v, want the flag id, version 1 and 204", del)
	}
	if len(result.List) != 0 {
		t.Fatalf("008-31 GET /all = %+v, want checkout_v2 gone", result.List)
	}
}

func TestSpec008_32_DashboardReloadsListAfterDelete409(t *testing.T) {
	result := runDashboardScenario(t, "008-32")
	var conflict dashboardRequest
	reloads := 0
	for _, req := range result.Requests {
		if req.Method == "DELETE" && strings.Contains(req.URL, "/featureflag/checkout/checkout_v2") && req.Status == http.StatusConflict {
			conflict = req
		}
		if req.Method == "GET" && strings.HasSuffix(req.URL, "/featureflag/checkout/all") {
			reloads++
		}
	}
	if conflict.Status != http.StatusConflict {
		t.Fatalf("008-32 DELETE = %+v, want 409", conflict)
	}
	if reloads < 2 {
		t.Fatalf("008-32 GET /all count = %d, want the dashboard to reload the list", reloads)
	}
	if result.StatusText != "Inactive" {
		t.Fatalf("008-32 list status = %q, want Inactive", result.StatusText)
	}
	listed := listedCheckoutFlag(t, mustJSON(t, result.List))
	if listed["active"] != false || listed["version"] != float64(2) {
		t.Fatalf("008-32 GET /all = %+v, want active false and version 2", listed)
	}
}

func TestSpec008_17_PatchWithoutAuthReturns401(t *testing.T) {
	a := jsonfileAPI(t)
	createCheckoutFlag(t, a)
	status, body := a.do(anonymous, "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":false}`, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("008-17 PATCH = %d %q, want 401", status, body)
	}
	listed := listedCheckoutFlag(t, a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/all", ""))
	if listed["active"] != true {
		t.Fatalf("008-17 GET /all = %+v, want previous active true", listed)
	}
}

func TestSpec008_19_LegacyDocumentReadsAsVersion1(t *testing.T) {
	a := jsonfileAPI(t)
	writeLegacyCheckoutFlag(t)
	status, body := a.do(token(serviceToken), "GET", "/featureflag/checkout/checkout_v2", "", nil)
	if status != http.StatusOK {
		t.Fatalf("008-19 GET = %d %q, want 200", status, body)
	}
	flag := decodeFlag(t, body)
	if flag["flag_name"] != "checkout_v2" || flag["version"] != float64(1) {
		t.Fatalf("008-19 body = %s, want flag_name checkout_v2 and version 1", body)
	}
}

func TestSpec008_20_UpdateWithoutVersionReturns409(t *testing.T) {
	a := jsonfileAPI(t)
	id := createCheckoutFlag(t, a)
	status, body := a.do(token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":false,"id":"`+id+`"}`, nil)
	if status != http.StatusConflict {
		t.Fatalf("008-20 PATCH = %d %q, want 409", status, body)
	}
	current := decodeFlag(t, body)
	if current["flag_name"] != "checkout_v2" || current["active"] != true || current["version"] != float64(1) {
		t.Fatalf("008-20 body = %s, want current checkout_v2 active true version 1", body)
	}
	listed := listedCheckoutFlag(t, a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/all", ""))
	if listed["active"] != true || listed["version"] != float64(1) {
		t.Fatalf("008-20 GET /all = %+v, want active true and version 1", listed)
	}
}

func TestSpec008_22_SDKReadReturnsStatusAndVersion(t *testing.T) {
	a := jsonfileAPI(t)
	createCheckoutFlag(t, a)
	status, body := a.do(token(sdkToken), "GET", "/featureflag/checkout/sdk/checkout_v2", "", nil)
	if status != http.StatusOK {
		t.Fatalf("008-22 GET = %d %q, want 200", status, body)
	}
	var payload struct {
		Status  bool `json:"status"`
		Version int  `json:"version"`
	}
	decode(t, body, &payload)
	if !payload.Status || payload.Version != 1 {
		t.Fatalf("008-22 body = %s, want status true and version 1", body)
	}
}

func TestSpec008_23_DashboardEditSendsVersion(t *testing.T) {
	result := runDashboardScenario(t, "008-23")
	var patch dashboardRequest
	for _, req := range result.Requests {
		if req.Method == "PATCH" {
			patch = req
			break
		}
	}
	if patch.ID == "" || patch.Version != 1 || patch.Status != http.StatusOK {
		t.Fatalf("008-23 PATCH = %+v, want the flag id, version 1 and 200", patch)
	}
	listed := listedCheckoutFlag(t, mustJSON(t, result.List))
	if listed["active"] != false || listed["version"] != float64(2) {
		t.Fatalf("008-23 GET /all = %+v, want active false and version 2", listed)
	}
}

func TestSpec008_24_DashboardReloadsListAfter409(t *testing.T) {
	result := runDashboardScenario(t, "008-24")
	var conflict dashboardRequest
	reloads := 0
	for _, req := range result.Requests {
		if req.Method == "PATCH" && strings.Contains(req.URL, "/featureflag/checkout") && req.Status == http.StatusConflict {
			conflict = req
		}
		if req.Method == "GET" && strings.HasSuffix(req.URL, "/featureflag/checkout/all") {
			reloads++
		}
	}
	if conflict.Status != http.StatusConflict {
		t.Fatalf("008-24 PATCH = %+v, want 409", conflict)
	}
	if reloads < 2 {
		t.Fatalf("008-24 GET /all count = %d, want the dashboard to reload the list", reloads)
	}
	if result.StatusText != "Inactive" {
		t.Fatalf("008-24 list status = %q, want Inactive", result.StatusText)
	}
	listed := listedCheckoutFlag(t, mustJSON(t, result.List))
	if listed["active"] != false || listed["version"] != float64(2) {
		t.Fatalf("008-24 GET /all = %+v, want active false and version 2", listed)
	}
	if result.FormSessions != "ana, bia, caio" || !result.FormActive {
		t.Fatalf("008-24 form = %q active %v, want what was typed", result.FormSessions, result.FormActive)
	}
	for _, want := range []string{"changed by someone else", "Inactive, 20% rollout (version 2)", "overwrite"} {
		if !strings.Contains(result.FormError, want) {
			t.Fatalf("008-24 formError = %q, want it to contain %q", result.FormError, want)
		}
	}
	retried := listedCheckoutFlag(t, mustJSON(t, result.RetryList))
	if retried["active"] != true || retried["version"] != float64(3) {
		t.Fatalf("008-24 retry GET /all = %+v, want active true and version 3", retried)
	}
}

func TestSpec008_33_UpdateDeletedFlagReturns404(t *testing.T) {
	a := jsonfileAPI(t)
	id := createCheckoutFlag(t, a)
	a.expect(http.StatusNoContent, token(serviceToken), "DELETE", "/featureflag/checkout/checkout_v2", `{"id":"`+id+`","version":1}`)
	a.expect(http.StatusNotFound, token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":false,"id":"`+id+`","version":1}`)
	a.expect(http.StatusNotFound, token(serviceToken), "GET", "/featureflag/checkout/checkout_v2", "")
}

func TestSpec008_34_UpdateRecreatedFlagReturns409(t *testing.T) {
	a := jsonfileAPI(t)
	oldID := createCheckoutFlag(t, a)
	newID := recreateCheckoutFlag(t, a)
	body := a.expect(http.StatusConflict, token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":false,"id":"`+oldID+`","version":1}`)
	current := decodeFlag(t, body)
	if current["id"] != newID || current["active"] != true || current["version"] != float64(1) {
		t.Fatalf("008-34 body = %s, want the recreated flag %s active true version 1", body, newID)
	}
	listed := listedCheckoutFlag(t, a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/all", ""))
	if listed["id"] != newID || listed["active"] != true {
		t.Fatalf("008-34 GET /all = %+v, want the recreated flag unchanged", listed)
	}
}

func TestSpec008_35_DeleteRecreatedFlagReturns409(t *testing.T) {
	a := jsonfileAPI(t)
	oldID := createCheckoutFlag(t, a)
	newID := recreateCheckoutFlag(t, a)
	body := a.expect(http.StatusConflict, token(serviceToken), "DELETE", "/featureflag/checkout/checkout_v2", `{"id":"`+oldID+`","version":1}`)
	if decodeFlag(t, body)["id"] != newID {
		t.Fatalf("008-35 body = %s, want the recreated flag %s", body, newID)
	}
	a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/checkout_v2", "")
}

func TestSpec008_36_WriteWithoutIDReturns409(t *testing.T) {
	a := jsonfileAPI(t)
	createCheckoutFlag(t, a)
	a.expect(http.StatusConflict, token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":false,"version":1}`)
	a.expect(http.StatusConflict, token(serviceToken), "DELETE", "/featureflag/checkout/checkout_v2", `{"version":1}`)
	listed := listedCheckoutFlag(t, a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/all", ""))
	if listed["active"] != true || listed["version"] != float64(1) {
		t.Fatalf("008-36 GET /all = %+v, want active true and version 1", listed)
	}
}

func TestSpec008_38_DashboardReloadsListWhenFlagWasDeleted(t *testing.T) {
	result := runDashboardScenario(t, "008-38")
	var patch dashboardRequest
	for _, req := range result.Requests {
		if req.Method == "PATCH" {
			patch = req
		}
	}
	if patch.Status != http.StatusNotFound {
		t.Fatalf("008-38 PATCH = %+v, want 404", patch)
	}
	if !strings.Contains(result.FormError, "was deleted by someone else") {
		t.Fatalf("008-38 formError = %q, want the deleted message", result.FormError)
	}
	if len(result.List) != 0 {
		t.Fatalf("008-38 GET /all = %+v, want checkout_v2 to stay deleted", result.List)
	}
}

type dashboardRequest struct {
	Method  string `json:"method"`
	URL     string `json:"url"`
	ID      string `json:"id"`
	Version int    `json:"version"`
	Status  int    `json:"status"`
}

type dashboardResult struct {
	Requests     []dashboardRequest `json:"requests"`
	List         []map[string]any   `json:"list"`
	RetryList    []map[string]any   `json:"retryList"`
	StatusText   string             `json:"statusText"`
	FormError    string             `json:"formError"`
	FormSessions string             `json:"formSessions"`
	FormActive   bool               `json:"formActive"`
}

func runDashboardScenario(t *testing.T, scenario string) dashboardResult {
	t.Helper()
	a := jsonfileAPI(t)
	cookie := a.sessionCookie()
	if status, body := a.do(session(&http.Cookie{Name: middlewares.SessionCookieName, Value: cookie}), "GET", "/dashboard/", "", nil); status != http.StatusOK {
		t.Fatalf("%s GET /dashboard/ = %d %q, want 200", scenario, status, body)
	}
	createCheckoutFlag(t, a)

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	root := filepath.Join(filepath.Dir(file), "..", "dashboard", "static")
	cmd := exec.Command("node", filepath.Join(filepath.Dir(file), "testdata", "spec_008_dashboard.js"))
	cmd.Env = append(os.Environ(),
		"BASE_URL="+a.server.URL,
		"COOKIE=ff_session="+cookie,
		"SERVICE_TOKEN="+serviceToken,
		"SCENARIO="+scenario,
		"APP_JS="+filepath.Join(root, "app.js"),
		"INDEX_HTML="+filepath.Join(root, "index.html"),
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s dashboard script: %v\n%s", scenario, err, output)
	}
	var result dashboardResult
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatalf("%s dashboard output %q: %v", scenario, output, err)
	}
	return result
}

func mustJSON(t *testing.T, value any) string {
	t.Helper()
	content, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}
