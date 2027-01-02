package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/caramelotech/flaguinho/internal/env"
	"github.com/caramelotech/flaguinho/internal/flagmetrics"
	"golang.org/x/crypto/bcrypt"
)

func TestSpec013(t *testing.T) {
	t.Run("013-01", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013User(t, a, owner, "bia@example.com", `{"project":"checkout","role":"writer"}`)
			body := a.expect(http.StatusOK, a.loginReplacingTempPassword("bia@example.com"), "GET", "/me", "")
			if !strings.Contains(body, `"owner":false`) || !strings.Contains(body, `"project":"checkout"`) || !strings.Contains(body, `"role":"writer"`) || strings.Contains(body, `"role":"member"`) || strings.Contains(body, `"projects"`) {
				t.Fatalf("013-01 GET /me = %s", body)
			}
		})
	})

	t.Run("013-02", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			a.expect(http.StatusCreated, owner, "POST", "/users", `{"email":"caio@example.com","password":"temporary","owner":false,"grants":[{"project":"checkout","role":"viewer"}]}`)
			a.expect(http.StatusCreated, owner, "POST", "/users", `{"email":"dora@example.com","password":"temporary","owner":false,"grants":[{"project":"checkout","role":"writer"}]}`)
			body := a.expect(http.StatusOK, owner, "GET", "/users", "")
			if !spec013Listed(body, "caio@example.com", "checkout", "viewer") || !spec013Listed(body, "dora@example.com", "checkout", "writer") {
				t.Fatalf("013-02 GET /users = %s", body)
			}
		})
	})

	t.Run("013-03", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013User(t, a, owner, "eva@example.com", `{"project":"checkout","role":"admin"}`)
			admin := a.loginReplacingTempPassword("eva@example.com")
			a.expect(http.StatusCreated, admin, "POST", "/users", `{"email":"fabio@example.com","password":"temporary","owner":false,"grants":[{"project":"checkout","role":"writer"}]}`)
			body := a.expect(http.StatusOK, owner, "GET", "/users", "")
			if !spec013Listed(body, "fabio@example.com", "checkout", "writer") {
				t.Fatalf("013-03 GET /users = %s", body)
			}
		})
	})

	t.Run("013-04", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013User(t, a, owner, "eva@example.com", `{"project":"checkout","role":"admin"}`)
			body := a.expect(http.StatusForbidden, a.loginReplacingTempPassword("eva@example.com"), "POST", "/users", `{"email":"gabi@example.com","password":"temporary","owner":false,"grants":[{"project":"checkout","role":"admin"}]}`)
			if strings.TrimSpace(body) != "no permission for this action" {
				t.Fatalf("013-04 body = %q", body)
			}
			listed := a.expect(http.StatusOK, owner, "GET", "/users", "")
			if strings.Contains(listed, "gabi@example.com") {
				t.Fatalf("013-04 gabi was created: %s", listed)
			}
		})
	})

	t.Run("013-05", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013User(t, a, owner, "bia@example.com", `{"project":"checkout","role":"writer"}`)
			body := a.expect(http.StatusForbidden, a.loginReplacingTempPassword("bia@example.com"), "GET", "/users", "")
			if strings.TrimSpace(body) != "no permission for this action" {
				t.Fatalf("013-05 body = %q", body)
			}
		})
	})

	t.Run("013-06", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013User(t, a, owner, "eva@example.com", `{"project":"checkout","role":"admin"}`)
			spec013User(t, a, owner, "bia@example.com", `{"project":"checkout","role":"writer"}`)
			spec013Flag(t, a, owner, "billing", "billing_v1", true, 0)
			spec013User(t, a, owner, "hugo@example.com", `{"project":"billing","role":"writer"}`)
			body := a.expect(http.StatusOK, a.loginReplacingTempPassword("eva@example.com"), "GET", "/users", "")
			if !strings.Contains(body, "bia@example.com") || strings.Contains(body, "hugo@example.com") || strings.Contains(body, adminEmail) {
				t.Fatalf("013-06 GET /users = %s", body)
			}
		})
	})

	t.Run("013-07", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013User(t, a, owner, "eva@example.com", `{"project":"checkout","role":"admin"}`)
			a.expect(http.StatusCreated, owner, "POST", "/users", `{"email":"bia@example.com","password":"temporary","owner":false,"grants":[{"project":"checkout","role":"writer"},{"project":"billing","role":"viewer"}]}`)
			a.expect(http.StatusNoContent, a.loginReplacingTempPassword("eva@example.com"), "PATCH", "/users/bia@example.com", `{"owner":false,"grants":[{"project":"billing","role":"viewer"}]}`)
			body := a.expect(http.StatusOK, owner, "GET", "/users", "")
			if !strings.Contains(body, "bia@example.com") || !spec013Listed(body, "bia@example.com", "billing", "viewer") || spec013Listed(body, "bia@example.com", "checkout", "writer") {
				t.Fatalf("013-07 GET /users = %s", body)
			}
		})
	})

	t.Run("013-08", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013User(t, a, owner, "bia@example.com", `{"project":"checkout","role":"writer"}`)
			a.expect(http.StatusNoContent, owner, "DELETE", "/users/bia@example.com", "")
			body := a.expect(http.StatusOK, owner, "GET", "/users", "")
			if strings.Contains(body, "bia@example.com") {
				t.Fatalf("013-08 GET /users = %s", body)
			}
		})
	})

	t.Run("013-09", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			body := a.expect(http.StatusConflict, owner, "DELETE", "/users/"+adminEmail, "")
			if !strings.Contains(body, "cannot remove the last remaining owner") {
				t.Fatalf("013-09 body = %q", body)
			}
			me := a.expect(http.StatusOK, owner, "GET", "/me", "")
			if !strings.Contains(me, `"owner":true`) {
				t.Fatalf("013-09 GET /me = %s", me)
			}
		})
	})

	t.Run("013-10", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013User(t, a, owner, "iris@example.com", `{"project":"checkout","role":"viewer"}`)
			body := a.expect(http.StatusOK, a.loginReplacingTempPassword("iris@example.com"), "GET", "/featureflag/checkout/all", "")
			if !strings.Contains(body, "checkout_v2") {
				t.Fatalf("013-10 = %s", body)
			}
		})
	})

	t.Run("013-11", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013User(t, a, owner, "iris@example.com", `{"project":"checkout","role":"viewer"}`)
			body := a.expect(http.StatusForbidden, a.loginReplacingTempPassword("iris@example.com"), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_novo","active":true}`)
			if strings.TrimSpace(body) != "no permission for this action" {
				t.Fatalf("013-11 body = %q", body)
			}
			listed := a.expect(http.StatusOK, owner, "GET", "/featureflag/checkout/all", "")
			if strings.Contains(listed, "checkout_novo") {
				t.Fatalf("013-11 checkout_novo exists: %s", listed)
			}
		})
	})

	t.Run("013-12", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013Flag(t, a, owner, "billing", "billing_v1", true, 0)
			spec013User(t, a, owner, "iris@example.com", `{"project":"checkout","role":"viewer"}`)
			body := a.expect(http.StatusForbidden, a.loginReplacingTempPassword("iris@example.com"), "GET", "/featureflag/billing/all", "")
			if strings.TrimSpace(body) != "no access to this project" {
				t.Fatalf("013-12 body = %q", body)
			}
		})
	})

	t.Run("013-13", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013User(t, a, owner, "bia@example.com", `{"project":"checkout","role":"writer"}`)
			body := a.expect(http.StatusOK, a.loginReplacingTempPassword("bia@example.com"), "PATCH", "/featureflag/checkout", `{"flag_name":"checkout_novo","active":true,"strategy":{"percent":20}}`)
			if !strings.Contains(body, `"version":1`) || !strings.Contains(body, `"percent":20`) {
				t.Fatalf("013-13 = %s", body)
			}
		})
	})

	t.Run("013-14", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013Flag(t, a, owner, "checkout", "checkout_toggle", true, 40)
			id, version := spec013FlagVersion(t, a, owner, "checkout", "checkout_toggle")
			a.expect(http.StatusOK, owner, "PATCH", "/featureflag/checkout", `{"id":"`+id+`","flag_name":"checkout_toggle","active":false,"version":`+version+`}`)
			spec013User(t, a, owner, "bia@example.com", `{"project":"checkout","role":"writer"}`)
			id, version = spec013FlagVersion(t, a, owner, "checkout", "checkout_toggle")
			body := a.expect(http.StatusOK, a.loginReplacingTempPassword("bia@example.com"), "PATCH", "/featureflag/checkout", `{"id":"`+id+`","flag_name":"checkout_toggle","active":true,"version":`+version+`}`)
			if !strings.Contains(body, `"active":true`) || !strings.Contains(body, `"version":3`) || !strings.Contains(body, `"percent":40`) {
				t.Fatalf("013-14 = %s", body)
			}
		})
	})

	t.Run("013-15", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013Flag(t, a, owner, "checkout", "checkout_strategy", true, 40)
			spec013User(t, a, owner, "bia@example.com", `{"project":"checkout","role":"writer"}`)
			id, version := spec013FlagVersion(t, a, owner, "checkout", "checkout_strategy")
			body := a.expect(http.StatusForbidden, a.loginReplacingTempPassword("bia@example.com"), "PATCH", "/featureflag/checkout", `{"id":"`+id+`","flag_name":"checkout_strategy","active":true,"version":`+version+`,"strategy":{"percent":80}}`)
			if strings.TrimSpace(body) != "no permission for this action" {
				t.Fatalf("013-15 body = %q", body)
			}
			listed := spec013FlagJSON(t, a, owner, "checkout", "checkout_strategy")
			if !strings.Contains(listed, `"active":true`) || !strings.Contains(listed, `"version":1`) || !strings.Contains(listed, `"percent":40`) {
				t.Fatalf("013-15 flag changed: %s", listed)
			}
		})
	})

	t.Run("013-16", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013User(t, a, owner, "bia@example.com", `{"project":"checkout","role":"writer"}`)
			id, version := spec013FlagVersion(t, a, owner, "checkout", "checkout_v2")
			body := a.expect(http.StatusForbidden, a.loginReplacingTempPassword("bia@example.com"), "DELETE", "/featureflag/checkout/checkout_v2", `{"id":"`+id+`","version":`+version+`}`)
			if strings.TrimSpace(body) != "no permission for this action" {
				t.Fatalf("013-16 body = %q", body)
			}
			listed := a.expect(http.StatusOK, owner, "GET", "/featureflag/checkout/all", "")
			if !strings.Contains(listed, "checkout_v2") {
				t.Fatalf("013-16 checkout_v2 missing: %s", listed)
			}
		})
	})

	t.Run("013-17", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013User(t, a, owner, "eva@example.com", `{"project":"checkout","role":"admin"}`)
			admin := a.loginReplacingTempPassword("eva@example.com")
			id, version := spec013FlagVersion(t, a, owner, "checkout", "checkout_v2")
			body := a.expect(http.StatusOK, admin, "PATCH", "/featureflag/checkout", `{"id":"`+id+`","flag_name":"checkout_v2","active":true,"version":`+version+`,"strategy":{"percent":60}}`)
			if !strings.Contains(body, `"percent":60`) || !strings.Contains(body, `"version":2`) {
				t.Fatalf("013-17 patch = %s", body)
			}
			id, version = spec013FlagVersion(t, a, owner, "checkout", "checkout_v2")
			a.expect(http.StatusNoContent, admin, "DELETE", "/featureflag/checkout/checkout_v2", `{"id":"`+id+`","version":`+version+`}`)
			listed := a.expect(http.StatusOK, owner, "GET", "/featureflag/checkout/all", "")
			if strings.Contains(listed, "checkout_v2") {
				t.Fatalf("013-17 checkout_v2 still exists: %s", listed)
			}
		})
	})

	t.Run("013-18", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013Flag(t, a, owner, "billing", "billing_v1", true, 0)
			id, version := spec013FlagVersion(t, a, owner, "billing", "billing_v1")
			body := a.expect(http.StatusOK, owner, "PATCH", "/featureflag/billing", `{"id":"`+id+`","flag_name":"billing_v1","active":false,"version":`+version+`}`)
			if !strings.Contains(body, `"active":false`) || !strings.Contains(body, `"version":2`) {
				t.Fatalf("013-18 = %s", body)
			}
		})
	})

	t.Run("013-19", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013User(t, a, owner, "bia@example.com", `{"project":"checkout","role":"writer"}`)
			writer := a.loginReplacingTempPassword("bia@example.com")
			a.expect(http.StatusOK, writer, "PATCH", "/featureflag/loyalty", `{"flag_name":"loyalty_v1","active":true}`)
			listed := a.expect(http.StatusOK, owner, "GET", "/featureflag/loyalty/all", "")
			if !strings.Contains(listed, "loyalty_v1") {
				t.Fatalf("013-19 loyalty_v1 missing: %s", listed)
			}
			body := a.expect(http.StatusOK, writer, "GET", "/me", "")
			if !strings.Contains(body, `"project":"loyalty"`) || !strings.Contains(body, `"role":"admin"`) {
				t.Fatalf("013-19 GET /me = %s", body)
			}
		})
	})

	t.Run("013-20", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013User(t, a, owner, "iris@example.com", `{"project":"checkout","role":"viewer"}`)
			body := a.expect(http.StatusForbidden, a.loginReplacingTempPassword("iris@example.com"), "PATCH", "/featureflag/loyalty", `{"flag_name":"loyalty_v1","active":true}`)
			if strings.TrimSpace(body) != "no permission for this action" {
				t.Fatalf("013-20 body = %q", body)
			}
			response, listed := a.call(owner, "GET", "/featureflag/loyalty/all", "")
			if response.StatusCode == http.StatusOK && strings.Contains(listed, "loyalty_v1") {
				t.Fatalf("013-20 loyalty_v1 exists: %s", listed)
			}
		})
	})

	t.Run("013-21", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			spec013Ready(t, a)
			body := a.expect(http.StatusOK, token("sdk-checkout"), "GET", "/featureflag/checkout/all", "")
			if !strings.Contains(body, "checkout_v2") {
				t.Fatalf("013-21 = %s", body)
			}
		})
	})

	t.Run("013-22", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013Flag(t, a, owner, "billing", "billing_v1", true, 0)
			body := a.expect(http.StatusUnauthorized, token("sdk-checkout"), "GET", "/featureflag/billing/all", "")
			if strings.Contains(body, "billing_v1") {
				t.Fatalf("013-22 body = %s", body)
			}
		})
	})

	t.Run("013-23", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			spec013Ready(t, a)
			a.expect(http.StatusUnauthorized, token("sdk"), "GET", "/featureflag/checkout/all", "")
		})
	})

	t.Run("013-24", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			id, version := spec013FlagVersion(t, a, owner, "checkout", "checkout_v2")
			a.expect(http.StatusUnauthorized, token("sdk-checkout"), "PATCH", "/featureflag/checkout", `{"id":"`+id+`","flag_name":"checkout_v2","active":false,"version":`+version+`}`)
			listed := spec013FlagJSON(t, a, owner, "checkout", "checkout_v2")
			if !strings.Contains(listed, `"active":true`) || !strings.Contains(listed, `"version":1`) {
				t.Fatalf("013-24 checkout_v2 changed: %s", listed)
			}
		})
	})

	t.Run("013-25", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013Flag(t, a, owner, "billing", "billing_v1", true, 0)
			id, version := spec013FlagVersion(t, a, owner, "billing", "billing_v1")
			a.expect(http.StatusUnauthorized, token("sdk-checkout"), "PATCH", "/featureflag/billing", `{"id":"`+id+`","flag_name":"billing_v1","active":false,"version":`+version+`}`)
			listed := spec013FlagJSON(t, a, owner, "billing", "billing_v1")
			if !strings.Contains(listed, `"active":true`) || !strings.Contains(listed, `"version":1`) {
				t.Fatalf("013-25 billing_v1 changed: %s", listed)
			}
		})
	})

	t.Run("013-26", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			a.expect(http.StatusCreated, owner, "PATCH", "/contenthub", spec013Content("banner"))
			body := a.expect(http.StatusOK, token("sdk-checkout"), "GET", "/contenthubs", "")
			if !strings.Contains(body, "banner") {
				t.Fatalf("013-26 = %s", body)
			}
		})
	})

	t.Run("013-27", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			a.expect(http.StatusUnauthorized, token("sdk-checkout"), "PATCH", "/contenthub", spec013Content("banner"))
			response, body := a.call(owner, "GET", "/contenthub/banner", "")
			if response.StatusCode == http.StatusOK && strings.Contains(body, "banner") {
				t.Fatalf("013-27 banner was saved: %s", body)
			}
		})
	})

	t.Run("013-28", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			a.expect(http.StatusCreated, owner, "PATCH", "/contenthub", spec013Content("banner"))
			body := a.expect(http.StatusOK, owner, "GET", "/contenthub/banner", "")
			if !strings.Contains(body, "banner") {
				t.Fatalf("013-28 = %s", body)
			}
		})
	})

	t.Run("013-29", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			spec013User(t, a, owner, "eva@example.com", `{"project":"checkout","role":"admin"}`)
			body := a.expect(http.StatusForbidden, a.loginReplacingTempPassword("eva@example.com"), "PATCH", "/contenthub", spec013Content("banner"))
			if strings.TrimSpace(body) != "no permission for this action" {
				t.Fatalf("013-29 body = %q", body)
			}
			response, saved := a.call(owner, "GET", "/contenthub/banner", "")
			if response.StatusCode == http.StatusOK && strings.Contains(saved, "banner") {
				t.Fatalf("013-29 banner was saved: %s", saved)
			}
		})
	})

	t.Run("013-41", func(t *testing.T) {
		onEveryBackend(t, func(t *testing.T, a api) {
			owner := spec013Ready(t, a)
			a.expect(http.StatusBadRequest, owner, "POST", "/users", `{"email":"joao@example.com","password":"temporary","owner":false,"grants":[{"project":"checkout","role":"reader"}]}`)
			listed := a.expect(http.StatusOK, owner, "GET", "/users", "")
			if strings.Contains(listed, "joao@example.com") {
				t.Fatalf("013-41 joao was created: %s", listed)
			}
		})
	})

	t.Run("013-42", func(t *testing.T) {
		t.Chdir(t.TempDir())
		if err := env.PrepareDataFiles(env.FilesPaths); err != nil {
			t.Fatal(err)
		}
		repositories := NewRepositoryContainer()
		repositories.MetricsStore = spec013Metrics{}
		env.Override(env.Environment{
			SecretKey:         "secret",
			ProjectSDKSecrets: map[string]string{"checkout": "sdk-checkout"},
		})
		services := NewServiceContainer(repositories)
		hash, err := bcrypt.GenerateFromPassword([]byte(tempPassword), bcrypt.MinCost)
		if err != nil {
			t.Fatal(err)
		}
		if err := services.UserService.SeedFirstAdmins(t.Context(), map[string]string{adminEmail: string(hash)}); err != nil {
			t.Fatal(err)
		}
		server := httptest.NewServer(NewRouter(services, repositories.Ready))
		t.Cleanup(server.Close)
		a := api{t, server, &adminSession{}}
		owner := spec013Ready(t, a)
		spec013User(t, a, owner, "iris@example.com", `{"project":"checkout","role":"viewer"}`)
		a.expect(http.StatusOK, a.loginReplacingTempPassword("iris@example.com"), "GET", "/featureflag/checkout/metrics/checkout_v2", "")
	})

	t.Run("013-43", func(t *testing.T) {
		t.Chdir(t.TempDir())
		if err := env.PrepareDataFiles(env.FilesPaths); err != nil {
			t.Fatal(err)
		}
		repositories := NewRepositoryContainer()
		repositories.MetricsStore = spec013Metrics{}
		env.Override(env.Environment{
			SecretKey:         "secret",
			ProjectSDKSecrets: map[string]string{"checkout": "sdk-checkout"},
		})
		services := NewServiceContainer(repositories)
		hash, err := bcrypt.GenerateFromPassword([]byte(tempPassword), bcrypt.MinCost)
		if err != nil {
			t.Fatal(err)
		}
		if err := services.UserService.SeedFirstAdmins(t.Context(), map[string]string{adminEmail: string(hash)}); err != nil {
			t.Fatal(err)
		}
		server := httptest.NewServer(NewRouter(services, repositories.Ready))
		t.Cleanup(server.Close)
		a := api{t, server, &adminSession{}}
		spec013Ready(t, a)
		sdk := token("sdk-checkout")
		a.expect(http.StatusOK, sdk, "GET", "/featureflag/checkout/metrics/status", "")
		event := `{"events":[{"eventId":"550e8400-e29b-41d4-a716-446655440000","flagName":"checkout_v2","type":"read","eventAt":"` + time.Now().UTC().Format("2006-01-02T15:04:05.000Z") + `","value":true}]}`
		a.expect(http.StatusAccepted, sdk, "POST", "/featureflag/checkout/metrics", event)
		a.expect(http.StatusUnauthorized, sdk, "GET", "/featureflag/checkout/metrics/checkout_v2", "")
	})
}

type spec013Metrics struct{}

func (spec013Metrics) Merge(context.Context, string, []flagmetrics.Event) (flagmetrics.MergeResult, error) {
	return flagmetrics.MergeResult{}, nil
}
func (spec013Metrics) Histogram(context.Context, string, string, time.Time, time.Time, time.Duration) ([]flagmetrics.Bucket, error) {
	return nil, nil
}
func (spec013Metrics) Ready(context.Context) error { return nil }

func spec013Content(key string) string {
	return `{"key":"` + key + `","value":"on","description":"on","active":true,"session_strategy":[{"session_id":"default","response":"on"}],"balancer_strategy":[{"weight":100,"response":"on"}]}`
}

func spec013Ready(t *testing.T, a api) credential {
	t.Helper()
	owner := a.loginReplacingTempPassword(adminEmail)
	spec013Flag(t, a, owner, "checkout", "checkout_v2", true, 0)
	return owner
}

func spec013User(t *testing.T, a api, owner credential, email, grant string) {
	t.Helper()
	a.expect(http.StatusCreated, owner, "POST", "/users", `{"email":"`+email+`","password":"temporary","owner":false,"grants":[`+grant+`]}`)
}

func spec013Flag(t *testing.T, a api, owner credential, project, name string, active bool, percent int) {
	t.Helper()
	body := `{"flag_name":"` + name + `","active":` + strconv.FormatBool(active) + `}`
	if percent > 0 {
		body = `{"flag_name":"` + name + `","active":` + strconv.FormatBool(active) + `,"strategy":{"percent":` + strconv.Itoa(percent) + `}}`
	}
	a.expect(http.StatusOK, owner, "PATCH", "/featureflag/"+project, body)
}

func spec013FlagVersion(t *testing.T, a api, owner credential, project, name string) (string, string) {
	t.Helper()
	flag := spec013FlagJSON(t, a, owner, project, name)
	var parsed struct {
		ID      string `json:"id"`
		Version int    `json:"version"`
	}
	if err := json.Unmarshal([]byte(flag), &parsed); err != nil {
		t.Fatal(err)
	}
	return parsed.ID, strconv.Itoa(parsed.Version)
}

func spec013FlagJSON(t *testing.T, a api, owner credential, project, name string) string {
	t.Helper()
	body := a.expect(http.StatusOK, owner, "GET", "/featureflag/"+project+"/all", "")
	var flags []json.RawMessage
	if err := json.Unmarshal([]byte(body), &flags); err != nil {
		t.Fatal(err)
	}
	for _, flag := range flags {
		var named struct {
			FlagName string `json:"flag_name"`
		}
		if err := json.Unmarshal(flag, &named); err != nil {
			t.Fatal(err)
		}
		if named.FlagName == name {
			return string(flag)
		}
	}
	t.Fatalf("flag %s missing in %s", name, body)
	return ""
}

func spec013Listed(body, email, project, role string) bool {
	var users []struct {
		Email  string `json:"email"`
		Grants []struct {
			Project string `json:"project"`
			Role    string `json:"role"`
		} `json:"grants"`
	}
	if err := json.Unmarshal([]byte(body), &users); err != nil {
		return false
	}
	for _, user := range users {
		if user.Email != email {
			continue
		}
		for _, grant := range user.Grants {
			if grant.Project == project && grant.Role == role {
				return true
			}
		}
	}
	return false
}
