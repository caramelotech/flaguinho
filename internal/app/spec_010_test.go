package app

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/caramelotech/flaguinho/internal/env"
	"github.com/caramelotech/flaguinho/internal/mongodb/mongodbtest"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	bannerCreated = `{"key":"banner","value":"novo","description":"texto","active":true,"session_strategy":[{"session_id":"default","response":"novo"}],"balancer_strategy":[{"weight":100,"response":"novo"}]}`
	bannerOld     = `{"key":"banner","value":"antigo","description":"texto","active":true,"session_strategy":[{"session_id":"default","response":"antigo"}],"balancer_strategy":[{"weight":100,"response":"antigo"}]}`
	otherEmail    = "other@example.com"
	freshEmail    = "nova@example.com"
)

type historyBody struct {
	Entries    []historyEntry `json:"entries"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalPages int            `json:"total_pages"`
}

type historyEntry struct {
	Email     string          `json:"email"`
	Action    string          `json:"action"`
	CreatedAt string          `json:"created_at"`
	Before    json.RawMessage `json:"before"`
	After     json.RawMessage `json:"after"`
}

type historyFixture struct {
	api
	database *mongo.Database
}

func onHistoryBackend(t *testing.T, test func(*testing.T, historyFixture)) {
	t.Helper()
	t.Run("jsonfile", func(t *testing.T) {
		t.Chdir(t.TempDir())
		if err := env.PrepareDataFiles(env.FilesPaths); err != nil {
			t.Fatal(err)
		}
		test(t, historyFixture{api: newAPI(t, NewRepositoryContainer())})
	})
	t.Run("mongodb", func(t *testing.T) {
		database := mongodbtest.NewDatabase(t)
		test(t, historyFixture{api: newAPI(t, NewRepositoryContainerMongodb(database.Client(), database.Name())), database: database})
	})
}

func (f historyFixture) seedAudit(t *testing.T, entries ...bson.M) {
	t.Helper()
	if f.database == nil {
		raw, err := json.Marshal(entries)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(env.FilePathAuditLog, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	docs := make([]any, len(entries))
	for i, entry := range entries {
		docs[i] = entry
	}
	if _, err := f.database.Collection("audit_log").InsertMany(context.Background(), docs); err != nil {
		t.Fatal(err)
	}
}

func (f historyFixture) failAuditWrites(t *testing.T) {
	t.Helper()
	if f.database == nil {
		if err := os.Chmod(env.FilePathAuditLog, 0o444); err != nil {
			t.Fatal(err)
		}
		return
	}
	err := f.database.RunCommand(context.Background(), bson.D{
		{Key: "collMod", Value: "audit_log"},
		{Key: "validator", Value: bson.M{"required": bson.A{"campo_que_o_evento_nao_tem"}}},
		{Key: "validationAction", Value: "error"},
	}).Err()
	if err != nil {
		t.Fatal(err)
	}
}

func historyUsers(t *testing.T, a api) (admin, member, other credential) {
	t.Helper()
	admin = a.loginReplacingTempPassword(adminEmail)
	a.expect(http.StatusCreated, admin, "POST", "/users", `{"email":"`+memberEmail+`","password":"`+tempPassword+`","projects":["checkout"]}`)
	a.expect(http.StatusCreated, admin, "POST", "/users", `{"email":"`+otherEmail+`","password":"`+tempPassword+`","projects":["billing"]}`)
	return admin, a.loginReplacingTempPassword(memberEmail), a.loginReplacingTempPassword(otherEmail)
}

func createFlag(t *testing.T, a api, body string) map[string]any {
	t.Helper()
	return decodeFlag(t, a.expect(http.StatusOK, token(serviceToken), "PATCH", "/featureflag/checkout", body))
}

func createBanner(t *testing.T, a api, body string) {
	t.Helper()
	a.expect(http.StatusCreated, token(serviceToken), "PATCH", "/contenthub", body)
}

func readHistory(t *testing.T, a api, as credential, path string) historyBody {
	t.Helper()
	var history historyBody
	decode(t, a.expect(http.StatusOK, as, "GET", path, ""), &history)
	return history
}

func snapshot(t *testing.T, raw json.RawMessage) map[string]any {
	t.Helper()
	if string(raw) == "null" || len(raw) == 0 {
		t.Fatalf("snapshot = %s, want an object", raw)
	}
	var value map[string]any
	decode(t, string(raw), &value)
	return value
}

func requireNull(t *testing.T, tag, field string, raw json.RawMessage) {
	t.Helper()
	if string(raw) != "null" {
		t.Fatalf("%s %s = %s, want null", tag, field, raw)
	}
}

func TestSpec010_01_CreateFlagStoresNullBefore(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		history := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2")
		if len(history.Entries) == 0 {
			t.Fatal("010-01 history is empty")
		}
		entry := history.Entries[0]
		if entry.Email != "service-account" || entry.Action != "created" {
			t.Fatalf("010-01 entry = %+v, want service-account created", entry)
		}
		requireNull(t, "010-01", "before", entry.Before)
		after := snapshot(t, entry.After)
		if after["flag_name"] != "checkout_v2" || after["project"] != "checkout" || after["active"] != true || after["version"] != float64(1) {
			t.Fatalf("010-01 after = %v", after)
		}
	})
}

func TestSpec010_02_UpdateFlagStoresBeforeAndAfter(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		created := createFlag(t, a, `{"flag_name":"checkout_v2","active":true,"strategy":{"percent":10}}`)
		a.expect(http.StatusOK, token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":true,"id":"`+created["id"].(string)+`","version":1,"strategy":{"percent":50}}`)
		entry := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2").Entries[0]
		if entry.Action != "updated" {
			t.Fatalf("010-02 action = %s, want updated", entry.Action)
		}
		before, after := snapshot(t, entry.Before), snapshot(t, entry.After)
		if before["version"] != float64(1) || before["strategy"].(map[string]any)["percent"] != float64(10) {
			t.Fatalf("010-02 before = %v", before)
		}
		if after["version"] != float64(2) || after["strategy"].(map[string]any)["percent"] != float64(50) {
			t.Fatalf("010-02 after = %v", after)
		}
	})
}

func TestSpec010_03_DeleteFlagStoresNullAfter(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		created := createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		a.expect(http.StatusNoContent, token(serviceToken), "DELETE", "/featureflag/checkout/checkout_v2", `{"id":"`+created["id"].(string)+`","version":1}`)
		entry := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2").Entries[0]
		if entry.Action != "deleted" {
			t.Fatalf("010-03 action = %s, want deleted", entry.Action)
		}
		requireNull(t, "010-03", "after", entry.After)
		before := snapshot(t, entry.Before)
		if before["flag_name"] != "checkout_v2" || before["version"] != float64(1) {
			t.Fatalf("010-03 before = %v", before)
		}
	})
}

func TestSpec010_04_CreateContentStoresNullBefore(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		createBanner(t, a, bannerCreated)
		entry := readHistory(t, a, token(serviceToken), "/contenthub/history/banner").Entries[0]
		if entry.Action != "created" {
			t.Fatalf("010-04 action = %s, want created", entry.Action)
		}
		requireNull(t, "010-04", "before", entry.Before)
		after := snapshot(t, entry.After)
		if after["key"] != "banner" || after["value"] != "novo" {
			t.Fatalf("010-04 after = %v", after)
		}
	})
}

func TestSpec010_05_UpdateContentStoresBeforeAndAfter(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		createBanner(t, a, bannerOld)
		createBanner(t, a, bannerCreated)
		entry := readHistory(t, a, token(serviceToken), "/contenthub/history/banner").Entries[0]
		if entry.Action != "updated" {
			t.Fatalf("010-05 action = %s, want updated", entry.Action)
		}
		before, after := snapshot(t, entry.Before), snapshot(t, entry.After)
		if before["value"] != "antigo" || after["value"] != "novo" || before["id"] != after["id"] {
			t.Fatalf("010-05 before = %v after = %v", before, after)
		}
	})
}

func TestSpec010_06_DeleteContentStoresNullAfter(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		createBanner(t, a, bannerCreated)
		a.expect(http.StatusOK, token(serviceToken), "DELETE", "/contenthub/banner", "")
		entry := readHistory(t, a, token(serviceToken), "/contenthub/history/banner").Entries[0]
		if entry.Action != "deleted" {
			t.Fatalf("010-06 action = %s, want deleted", entry.Action)
		}
		requireNull(t, "010-06", "after", entry.After)
		if snapshot(t, entry.Before)["value"] != "novo" {
			t.Fatalf("010-06 before = %s", entry.Before)
		}
	})
}

func TestSpec010_07_FlagHistoryIsNewestFirst(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		created := createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		a.expect(http.StatusOK, token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":false,"id":"`+created["id"].(string)+`","version":1}`)
		entries := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2").Entries
		if len(entries) < 2 || entries[0].Action != "updated" || entries[1].Action != "created" {
			t.Fatalf("010-07 entries = %+v, want updated then created", entries)
		}
	})
}

func TestSpec010_08_ContentHistoryIsNewestFirst(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		createBanner(t, a, bannerOld)
		createBanner(t, a, bannerCreated)
		entries := readHistory(t, a, token(serviceToken), "/contenthub/history/banner").Entries
		if len(entries) < 2 || entries[0].Action != "updated" || entries[1].Action != "created" {
			t.Fatalf("010-08 entries = %+v, want updated then created", entries)
		}
	})
}

func TestSpec010_09_HistoryDefaultsPageAndLimit(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		history := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2")
		if history.Page != 1 || history.Limit != 50 || history.TotalPages != 1 {
			t.Fatalf("010-09 page = %+v, want page 1 limit 50 total_pages 1", history)
		}
	})
}

func TestSpec010_10_HistoryPageAndLimitSliceEntries(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		created := createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		id := created["id"].(string)
		a.expect(http.StatusOK, token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":false,"id":"`+id+`","version":1}`)
		a.expect(http.StatusOK, token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":true,"id":"`+id+`","version":2}`)
		history := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2?page=2&limit=2")
		if len(history.Entries) != 1 || history.Page != 2 || history.Limit != 2 || history.TotalPages != 2 {
			t.Fatalf("010-10 history = %+v, want 1 entry on page 2", history)
		}
	})
}

func TestSpec010_11_HistoryAcceptsLimit200(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		history := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2?limit=200")
		if history.Limit != 200 {
			t.Fatalf("010-11 limit = %d, want 200", history.Limit)
		}
	})
}

func TestSpec010_12_EmptyHistoryHasZeroTotalPages(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		history := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/nunca_criada")
		if len(history.Entries) != 0 || history.Page != 1 || history.Limit != 50 || history.TotalPages != 0 {
			t.Fatalf("010-12 history = %+v, want empty page", history)
		}
	})
}

func TestSpec010_13_PageAboveTotalReturnsEmptyEntries(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		history := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2?page=2&limit=50")
		if len(history.Entries) != 0 || history.Page != 2 || history.Limit != 50 || history.TotalPages != 1 {
			t.Fatalf("010-13 history = %+v, want empty entries", history)
		}
	})
}

func TestSpec010_14_DeletedFlagHistoryRemains(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		created := createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		a.expect(http.StatusNoContent, token(serviceToken), "DELETE", "/featureflag/checkout/checkout_v2", `{"id":"`+created["id"].(string)+`","version":1}`)
		entry := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2").Entries[0]
		if entry.Action != "deleted" {
			t.Fatalf("010-14 action = %s, want deleted", entry.Action)
		}
		a.expect(http.StatusNotFound, token(serviceToken), "GET", "/featureflag/checkout/checkout_v2", "")
	})
}

func TestSpec010_15_RecreatedFlagKeepsBothCycles(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		first := createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		a.expect(http.StatusNoContent, token(serviceToken), "DELETE", "/featureflag/checkout/checkout_v2", `{"id":"`+first["id"].(string)+`","version":1}`)
		second := createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		entries := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2").Entries
		if len(entries) != 3 || entries[0].Action != "created" || entries[1].Action != "deleted" || entries[2].Action != "created" {
			t.Fatalf("010-15 entries = %+v, want created, deleted, created", entries)
		}
		if snapshot(t, entries[0].After)["id"] == snapshot(t, entries[1].Before)["id"] || second["id"] == first["id"] {
			t.Fatal("010-15 recreated flag kept the previous id")
		}
	})
}

func TestSpec010_16_UnknownFlagHistoryIsEmpty(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		history := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/fantasma")
		if len(history.Entries) != 0 || history.TotalPages != 0 {
			t.Fatalf("010-16 history = %+v, want empty", history)
		}
	})
}

func TestSpec010_17_DeletedContentHistoryRemains(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		createBanner(t, a, bannerCreated)
		a.expect(http.StatusOK, token(serviceToken), "DELETE", "/contenthub/banner", "")
		entry := readHistory(t, a, token(serviceToken), "/contenthub/history/banner").Entries[0]
		if entry.Action != "deleted" {
			t.Fatalf("010-17 action = %s, want deleted", entry.Action)
		}
		a.expect(http.StatusNotFound, token(serviceToken), "GET", "/contenthub/banner", "")
	})
}

func TestSpec010_18_RecreatedContentKeepsBothCycles(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		createBanner(t, a, bannerOld)
		a.expect(http.StatusOK, token(serviceToken), "DELETE", "/contenthub/banner", "")
		createBanner(t, a, bannerCreated)
		entries := readHistory(t, a, token(serviceToken), "/contenthub/history/banner").Entries
		if len(entries) != 3 || entries[0].Action != "created" || entries[1].Action != "deleted" || entries[2].Action != "created" {
			t.Fatalf("010-18 entries = %+v, want created, deleted, created", entries)
		}
		if snapshot(t, entries[0].After)["id"] == snapshot(t, entries[1].Before)["id"] {
			t.Fatal("010-18 recreated content kept the previous id")
		}
	})
}

func TestSpec010_19_UnknownContentHistoryIsEmpty(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		history := readHistory(t, a, token(serviceToken), "/contenthub/history/fantasma")
		if len(history.Entries) != 0 || history.TotalPages != 0 {
			t.Fatalf("010-19 history = %+v, want empty", history)
		}
	})
}

func TestSpec010_20_OldAuditEntryReturnsNullSnapshots(t *testing.T) {
	onHistoryBackend(t, func(t *testing.T, f historyFixture) {
		id := uuid.New()
		f.seedAudit(t, bson.M{
			"id": id, "email": "ana@example.com", "action": "updated", "domain": "feature_flag",
			"project": "checkout", "entity_key": "checkout_v2", "created_at": time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC),
		})
		history := readHistory(t, f.api, token(serviceToken), "/featureflag/checkout/history/checkout_v2")
		if len(history.Entries) != 1 {
			t.Fatalf("010-20 entries = %d, want 1", len(history.Entries))
		}
		entry := history.Entries[0]
		if entry.Email != "ana@example.com" || entry.Action != "updated" || entry.CreatedAt == "" {
			t.Fatalf("010-20 entry = %+v", entry)
		}
		requireNull(t, "010-20", "before", entry.Before)
		requireNull(t, "010-20", "after", entry.After)
	})
}

func TestSpec010_21_ServiceTokenReadsFlagHistory(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/history/checkout_v2", "")
	})
}

func TestSpec010_22_AdminReadsFlagHistory(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		admin, _, _ := historyUsers(t, a)
		createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		a.expect(http.StatusOK, admin, "GET", "/featureflag/checkout/history/checkout_v2", "")
	})
}

func TestSpec010_23_MemberReadsReleasedProjectHistory(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		_, member, _ := historyUsers(t, a)
		createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		a.expect(http.StatusOK, member, "GET", "/featureflag/checkout/history/checkout_v2", "")
	})
}

func TestSpec010_24_MemberWithoutProjectGets403(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		_, _, other := historyUsers(t, a)
		body := a.expect(http.StatusForbidden, other, "GET", "/featureflag/checkout/history/checkout_v2", "")
		if body != "no access to this project\n" && body != "no access to this project" {
			t.Fatalf("010-24 body = %q", body)
		}
	})
}

func TestSpec010_25_SDKTokenGets401OnFlagHistory(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		a.expect(http.StatusUnauthorized, token(sdkToken), "GET", "/featureflag/checkout/history/checkout_v2", "")
	})
}

func TestSpec010_26_FlagHistoryWithoutCredentialGets401(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		a.expect(http.StatusUnauthorized, anonymous, "GET", "/featureflag/checkout/history/checkout_v2", "")
	})
}

func TestSpec010_27_PasswordChangeRequiredOnFlagHistory(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		admin := a.loginReplacingTempPassword(adminEmail)
		a.expect(http.StatusCreated, admin, "POST", "/users", `{"email":"`+freshEmail+`","password":"`+tempPassword+`","projects":["checkout"]}`)
		body := a.expect(http.StatusForbidden, a.login(freshEmail, tempPassword), "GET", "/featureflag/checkout/history/checkout_v2", "")
		if body != "password change required\n" && body != "password change required" {
			t.Fatalf("010-27 body = %q", body)
		}
	})
}

func TestSpec010_28_MemberReadsContentHistory(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		_, member, _ := historyUsers(t, a)
		createBanner(t, a, bannerCreated)
		a.expect(http.StatusOK, member, "GET", "/contenthub/history/banner", "")
	})
}

func TestSpec010_29_SDKTokenGets401OnContentHistory(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		a.expect(http.StatusUnauthorized, token(sdkToken), "GET", "/contenthub/history/banner", "")
	})
}

func TestSpec010_30_InvalidProjectGets400(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		body := a.expect(http.StatusBadRequest, token(serviceToken), "GET", "/featureflag/Checkout/history/checkout_v2", "")
		if body != "project is required and must match ^[a-z0-9][a-z0-9-]{0,63}$\n" && body != "project is required and must match ^[a-z0-9][a-z0-9-]{0,63}$" {
			t.Fatalf("010-30 body = %q", body)
		}
	})
}

func TestSpec010_31_LimitOutsideRangeGets400(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		for _, limit := range []string{"0", "201"} {
			body := a.expect(http.StatusBadRequest, token(serviceToken), "GET", "/featureflag/checkout/history/checkout_v2?limit="+limit, "")
			if body != "invalid history query\n" && body != "invalid history query" {
				t.Fatalf("010-31 limit %s body = %q", limit, body)
			}
		}
	})
}

func TestSpec010_32_PageBelowOneGets400(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		for _, page := range []string{"0", "-1"} {
			body := a.expect(http.StatusBadRequest, token(serviceToken), "GET", "/featureflag/checkout/history/checkout_v2?page="+page, "")
			if body != "invalid history query\n" && body != "invalid history query" {
				t.Fatalf("010-32 page %s body = %q", page, body)
			}
		}
	})
}

func TestSpec010_33_NonIntegerQueryGets400(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		for _, query := range []string{"page=abc", "limit=dez"} {
			body := a.expect(http.StatusBadRequest, token(serviceToken), "GET", "/contenthub/history/banner?"+query, "")
			if body != "invalid history query\n" && body != "invalid history query" {
				t.Fatalf("010-33 %s body = %q", query, body)
			}
		}
	})
}

func TestSpec010_34_JSONFileServesHistory(t *testing.T) {
	a := jsonfileAPI(t)
	createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
	createBanner(t, a, bannerCreated)
	flagHistory := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2")
	contentHistory := readHistory(t, a, token(serviceToken), "/contenthub/history/banner")
	if len(flagHistory.Entries) == 0 || flagHistory.Entries[0].Action != "created" {
		t.Fatalf("010-34 flag history = %+v", flagHistory)
	}
	requireNull(t, "010-34", "flag before", flagHistory.Entries[0].Before)
	if len(contentHistory.Entries) == 0 || contentHistory.Entries[0].Action != "created" {
		t.Fatalf("010-34 content history = %+v", contentHistory)
	}
	requireNull(t, "010-34", "content before", contentHistory.Entries[0].Before)
}

func TestSpec010_35_MongoServesHistory(t *testing.T) {
	database := mongodbtest.NewDatabase(t)
	a := newAPI(t, NewRepositoryContainerMongodb(database.Client(), database.Name()))
	createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
	createBanner(t, a, bannerCreated)
	flagHistory := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2")
	contentHistory := readHistory(t, a, token(serviceToken), "/contenthub/history/banner")
	if len(flagHistory.Entries) == 0 || flagHistory.Entries[0].Action != "created" {
		t.Fatalf("010-35 flag history = %+v", flagHistory)
	}
	requireNull(t, "010-35", "flag before", flagHistory.Entries[0].Before)
	if len(contentHistory.Entries) == 0 || contentHistory.Entries[0].Action != "created" {
		t.Fatalf("010-35 content history = %+v", contentHistory)
	}
	requireNull(t, "010-35", "content before", contentHistory.Entries[0].Before)
}

func TestSpec010_36_AuditFailureKeepsFlagWrite(t *testing.T) {
	onHistoryBackend(t, func(t *testing.T, f historyFixture) {
		f.failAuditWrites(t)
		createFlag(t, f.api, `{"flag_name":"checkout_v2","active":true}`)
		if !containsFlag(t, f.api, "checkout_v2") {
			t.Fatal("010-36 flag was not saved")
		}
		history := readHistory(t, f.api, token(serviceToken), "/featureflag/checkout/history/checkout_v2")
		if len(history.Entries) != 0 {
			t.Fatalf("010-36 history = %+v, want empty", history)
		}
	})
}

func TestSpec010_37_AuditFailureKeepsContentWrite(t *testing.T) {
	onHistoryBackend(t, func(t *testing.T, f historyFixture) {
		f.failAuditWrites(t)
		createBanner(t, f.api, bannerCreated)
		got := f.api.expect(http.StatusOK, token(serviceToken), "GET", "/contenthub/banner", "")
		if decodeFlag(t, got)["value"] != "novo" {
			t.Fatalf("010-37 content = %s", got)
		}
		history := readHistory(t, f.api, token(serviceToken), "/contenthub/history/banner")
		if len(history.Entries) != 0 {
			t.Fatalf("010-37 history = %+v, want empty", history)
		}
	})
}

func TestSpec010_38_FlagReadDoesNotAppendHistory(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/checkout_v2", "")
		a.expect(http.StatusOK, token(sdkToken), "GET", "/featureflag/checkout/all", "")
		history := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2")
		if len(history.Entries) != 1 || history.Entries[0].Action != "created" {
			t.Fatalf("010-38 history = %+v, want one created entry", history)
		}
	})
}

func TestSpec010_39_ContentSDKReadDoesNotAppendHistory(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		createBanner(t, a, bannerCreated)
		a.expect(http.StatusOK, token(sdkToken), "GET", "/contenthub/sdk/banner", "")
		history := readHistory(t, a, token(serviceToken), "/contenthub/history/banner")
		if len(history.Entries) != 1 || history.Entries[0].Action != "created" {
			t.Fatalf("010-39 history = %+v, want one created entry", history)
		}
	})
}

func TestSpec010_40_StaleFlagPatchDoesNotAppendHistory(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		created := createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		id := created["id"].(string)
		a.expect(http.StatusOK, token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":false,"id":"`+id+`","version":1}`)
		before := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2")
		a.expect(http.StatusConflict, token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":true,"id":"`+id+`","version":1}`)
		after := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2")
		if len(after.Entries) != len(before.Entries) {
			t.Fatalf("010-40 history grew from %d to %d", len(before.Entries), len(after.Entries))
		}
	})
}

func TestSpec010_47_MemberReadsContentHistoryAndCannotWrite(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		_, member, _ := historyUsers(t, a)
		createBanner(t, a, bannerCreated)
		a.expect(http.StatusOK, member, "GET", "/contenthub/history/banner", "")
		body := a.expect(http.StatusForbidden, member, "PATCH", "/contenthub", bannerCreated)
		if body != "admin role required\n" && body != "admin role required" {
			t.Fatalf("010-47 body = %q", body)
		}
	})
}

func TestSpec010_48_SameTimestampBreaksTieByID(t *testing.T) {
	onHistoryBackend(t, func(t *testing.T, f historyFixture) {
		when := time.Date(2026, 12, 29, 19, 0, 0, 0, time.UTC)
		low := uuid.MustParse("00000000-0000-0000-0000-000000000001")
		high := uuid.MustParse("ffffffff-ffff-ffff-ffff-ffffffffffff")
		f.seedAudit(t,
			bson.M{"id": low, "email": "ana@example.com", "action": "created", "domain": "feature_flag", "project": "checkout", "entity_key": "checkout_v2", "created_at": when},
			bson.M{"id": high, "email": "ana@example.com", "action": "updated", "domain": "feature_flag", "project": "checkout", "entity_key": "checkout_v2", "created_at": when},
		)
		entries := readHistory(t, f.api, token(serviceToken), "/featureflag/checkout/history/checkout_v2").Entries
		if len(entries) != 2 || entries[0].Action != "updated" || entries[1].Action != "created" {
			t.Fatalf("010-48 entries = %+v, want updated then created", entries)
		}
	})
}

func TestSpec010_49_HistoryEntryOmitsInternalFields(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		var payload struct {
			Entries []map[string]any `json:"entries"`
		}
		decode(t, a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/history/checkout_v2", ""), &payload)
		if len(payload.Entries) == 0 {
			t.Fatal("010-49 history is empty")
		}
		entry := payload.Entries[0]
		for _, field := range []string{"email", "action", "created_at", "before", "after"} {
			if _, ok := entry[field]; !ok {
				t.Fatalf("010-49 missing %s in %v", field, entry)
			}
		}
		for _, field := range []string{"id", "domain", "project", "entity_key"} {
			if _, ok := entry[field]; ok {
				t.Fatalf("010-49 entry has %s", field)
			}
		}
	})
}

func TestSpec010_50_LimitOneSplitsNewestAndPrevious(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		created := createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		a.expect(http.StatusOK, token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":false,"id":"`+created["id"].(string)+`","version":1}`)
		first := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2?limit=1&page=1")
		if len(first.Entries) != 1 || first.Entries[0].Action != "updated" || first.TotalPages != 2 {
			t.Fatalf("010-50 page 1 = %+v", first)
		}
		second := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2?limit=1&page=2")
		if len(second.Entries) != 1 || second.Entries[0].Action != "created" {
			t.Fatalf("010-50 page 2 = %+v", second)
		}
	})
}

func TestSpec010_51_ContentHistoryWithoutCredentialGets401(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		a.expect(http.StatusUnauthorized, anonymous, "GET", "/contenthub/history/banner", "")
	})
}

func TestSpec010_52_PasswordChangeRequiredOnContentHistory(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		admin := a.loginReplacingTempPassword(adminEmail)
		a.expect(http.StatusCreated, admin, "POST", "/users", `{"email":"`+freshEmail+`","password":"`+tempPassword+`"}`)
		body := a.expect(http.StatusForbidden, a.login(freshEmail, tempPassword), "GET", "/contenthub/history/banner", "")
		if body != "password change required\n" && body != "password change required" {
			t.Fatalf("010-52 body = %q", body)
		}
	})
}

func TestSpec010_53_ServiceTokenReadsContentHistory(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		createBanner(t, a, bannerCreated)
		a.expect(http.StatusOK, token(serviceToken), "GET", "/contenthub/history/banner", "")
	})
}

func TestSpec010_54_StaleFlagDeleteDoesNotAppendHistory(t *testing.T) {
	onEveryBackend(t, func(t *testing.T, a api) {
		created := createFlag(t, a, `{"flag_name":"checkout_v2","active":true}`)
		id := created["id"].(string)
		a.expect(http.StatusOK, token(serviceToken), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_v2","active":false,"id":"`+id+`","version":1}`)
		before := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2")
		a.expect(http.StatusConflict, token(serviceToken), "DELETE", "/featureflag/checkout/checkout_v2", `{"id":"`+id+`","version":1}`)
		after := readHistory(t, a, token(serviceToken), "/featureflag/checkout/history/checkout_v2")
		if len(after.Entries) != len(before.Entries) {
			t.Fatalf("010-54 history grew from %d to %d", len(before.Entries), len(after.Entries))
		}
		for _, entry := range after.Entries {
			if entry.Action == "deleted" {
				t.Fatal("010-54 stale delete wrote a deleted entry")
			}
		}
	})
}

func containsFlag(t *testing.T, a api, name string) bool {
	t.Helper()
	var flags []map[string]any
	decode(t, a.expect(http.StatusOK, token(serviceToken), "GET", "/featureflag/checkout/all", ""), &flags)
	for _, flag := range flags {
		if flag["flag_name"] == name {
			return true
		}
	}
	return false
}
