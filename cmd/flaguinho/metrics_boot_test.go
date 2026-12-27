package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/caramelotech/flaguinho/internal/flagmetrics"
	"github.com/caramelotech/flaguinho/internal/health"
	"github.com/caramelotech/flaguinho/internal/mongodb"
	"go.mongodb.org/mongo-driver/bson"
)

func TestSpec004BootHelper(t *testing.T) {
	if os.Getenv("FLAGUINHO_SPEC004_BOOT") != "1" {
		return
	}
	main()
}

func TestMetricsBoot(t *testing.T) {
	t.Run("004-01 empty store starts and ready is 200", func(t *testing.T) {
		assertBootReady(t, map[string]string{
			"METRICS_STORE":   "",
			"REPOSITORY_TYPE": "jsonfile",
		})
	})

	t.Run("004-02 off starts", func(t *testing.T) {
		assertBootReady(t, map[string]string{
			"METRICS_STORE":   "off",
			"REPOSITORY_TYPE": "jsonfile",
		})
	})

	t.Run("004-03 invalid store exits", func(t *testing.T) {
		assertBootExit(t, map[string]string{"METRICS_STORE": "questdb"}, "Invalid METRICS_STORE")
	})

	t.Run("004-04 mongodb without URI exits", func(t *testing.T) {
		assertBootExit(t, map[string]string{
			"METRICS_STORE": "mongodb",
			"MONGODB_URI":   "",
			"MONGODB_NAME":  "featureflag",
		}, "MONGODB_URI")
	})

	t.Run("004-05 mongodb without database name exits", func(t *testing.T) {
		assertBootExit(t, map[string]string{
			"METRICS_STORE":        "mongodb",
			"MONGODB_URI":          "mongodb://localhost:27017",
			"METRICS_MONGODB_NAME": "",
			"MONGODB_NAME":         "",
		}, "METRICS_MONGODB_NAME or MONGODB_NAME")
	})

	t.Run("004-06 mongodb boot creates collection and indexes", func(t *testing.T) {
		uri := mongoURI(t)
		name := "metrics00406"
		assertBootReady(t, map[string]string{
			"REPOSITORY_TYPE": "mongodb",
			"METRICS_STORE":   "mongodb",
			"MONGODB_URI":     uri,
			"MONGODB_NAME":    name,
		})
		assertMetricsIndexes(t, uri, name)
	})

	t.Run("004-07 jsonfile with metrics and URI starts", func(t *testing.T) {
		uri := mongoURI(t)
		name := "metrics00407"
		assertBootReady(t, map[string]string{
			"REPOSITORY_TYPE": "jsonfile",
			"METRICS_STORE":   "mongodb",
			"MONGODB_URI":     uri,
			"MONGODB_NAME":    name,
		})
		assertMetricsCollection(t, uri, name)
	})

	t.Run("004-09 ready with metrics off and jsonfile", func(t *testing.T) {
		rec := httptest.NewRecorder()
		health.NewHandler(func(context.Context) error { return nil }).Ready(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "ready" {
			t.Fatalf("ready = (%d, %q), want 200 ready", rec.Code, rec.Body.String())
		}
	})
}

func TestMetricsReadyWhenMongoIsDown(t *testing.T) {
	uri := mongoURI(t)
	ctx := context.Background()
	client, err := mongodb.Connect(ctx, uri)
	if err != nil {
		t.Fatal(err)
	}
	store, err := flagmetrics.NewMongoDBStore(client.Database("metrics00408"))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Disconnect(ctx); err != nil {
		t.Fatal(err)
	}

	ready := readyWithMetrics(func(context.Context) error { return nil }, store)
	rec := httptest.NewRecorder()
	health.NewHandler(ready).Ready(rec, httptest.NewRequest(http.MethodGet, "/ready", nil))
	if rec.Code != http.StatusServiceUnavailable || strings.TrimSpace(rec.Body.String()) != "not ready" {
		t.Fatalf("004-08 ready = (%d, %q), want 503 not ready", rec.Code, rec.Body.String())
	}
}

func assertBootReady(t *testing.T, extra map[string]string) {
	t.Helper()
	addr := freeAddress(t)
	_, port, _ := strings.Cut(addr, ":")
	cmd := bootCommand(t, port, extra)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()

	var body string
	var status int
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get("http://" + addr + "/ready")
		if err == nil {
			status = resp.StatusCode
			raw, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			body = strings.TrimSpace(string(raw))
			if status == http.StatusOK {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("boot ready = (%d, %q), want 200 ready", status, body)
}

func assertBootExit(t *testing.T, extra map[string]string, want string) {
	t.Helper()
	cmd := bootCommand(t, "0", extra)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("boot succeeded, want exit; output=%s", out)
	}
	if !strings.Contains(string(out), want) {
		t.Fatalf("boot output = %s, want %q", out, want)
	}
}

func bootCommand(t *testing.T, port string, extra map[string]string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestSpec004BootHelper$")
	cmd.Dir = t.TempDir()
	cmd.Env = []string{
		"FLAGUINHO_SPEC004_BOOT=1",
		"SECRET_KEY=secret",
		"SERVICE_CLIENT_AT=service",
		"SDK_CLIENT_AT=sdk",
		"PORT=" + port,
		"REPOSITORY_TYPE=jsonfile",
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + os.Getenv("HOME"),
	}
	for key, value := range extra {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	return cmd
}

func mongoURI(t *testing.T) string {
	t.Helper()
	uri := os.Getenv("MONGODB_TEST_URI")
	if uri == "" {
		t.Skip("MONGODB_TEST_URI is not set")
	}
	return uri
}

func assertMetricsCollection(t *testing.T, uri, name string) {
	t.Helper()
	client, err := mongodb.Connect(context.Background(), uri)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(context.Background())
	defer client.Database(name).Drop(context.Background())

	names, err := client.Database(name).ListCollectionNames(context.Background(), bson.M{"name": "flag_read_metrics"})
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 {
		t.Fatalf("collections = %v, want flag_read_metrics", names)
	}
}

func assertMetricsIndexes(t *testing.T, uri, name string) {
	t.Helper()
	client, err := mongodb.Connect(context.Background(), uri)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(context.Background())
	defer client.Database(name).Drop(context.Background())

	names, err := client.Database(name).ListCollectionNames(context.Background(), bson.M{"name": "flag_read_metrics"})
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 {
		t.Fatalf("collections = %v, want flag_read_metrics", names)
	}

	cursor, err := client.Database(name).Collection("flag_read_metrics").Indexes().List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var indexes []bson.M
	if err := cursor.All(context.Background(), &indexes); err != nil {
		t.Fatal(err)
	}

	var unique, query, ttl bool
	for _, index := range indexes {
		keys := indexKeys(index["key"])
		_, hasProject := keys["project"]
		_, hasEvent := keys["event_id"]
		_, hasFlag := keys["flag_name"]
		_, hasEventAt := keys["event_at"]
		if hasProject && hasEvent && index["unique"] == true {
			unique = true
		}
		if hasProject && hasFlag && hasEventAt && index["unique"] != true {
			query = true
		}
		if hasEventAt && !hasProject && expireSeconds(index["expireAfterSeconds"]) == 2592000 {
			ttl = true
		}
	}
	if !unique || !query || !ttl {
		t.Fatalf("indexes = %#v, want unique, query and TTL indexes", indexes)
	}
}

func indexKeys(raw any) map[string]bool {
	keys := map[string]bool{}
	switch value := raw.(type) {
	case bson.M:
		for key := range value {
			keys[key] = true
		}
	case bson.D:
		for _, item := range value {
			keys[item.Key] = true
		}
	}
	return keys
}

func expireSeconds(raw any) int64 {
	switch value := raw.(type) {
	case int32:
		return int64(value)
	case int64:
		return value
	case float64:
		return int64(value)
	default:
		return 0
	}
}
