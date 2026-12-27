package env

import (
	"strings"
	"testing"
)

func TestMetricsMongo(t *testing.T) {
	t.Run("004-01 empty store disables metrics", func(t *testing.T) {
		_, _, enabled, err := Environment{MetricsStore: ""}.MetricsMongo()
		if err != nil || enabled {
			t.Fatalf("MetricsMongo() = enabled %v, err %v, want disabled", enabled, err)
		}
	})

	t.Run("004-02 off disables metrics", func(t *testing.T) {
		_, _, enabled, err := Environment{MetricsStore: MetricsStoreOff}.MetricsMongo()
		if err != nil || enabled {
			t.Fatalf("MetricsMongo() = enabled %v, err %v, want disabled", enabled, err)
		}
	})

	t.Run("004-03 invalid store", func(t *testing.T) {
		_, _, _, err := Environment{MetricsStore: "questdb"}.MetricsMongo()
		if err == nil || !strings.Contains(err.Error(), "Invalid METRICS_STORE") {
			t.Fatalf("MetricsMongo() error = %v, want invalid METRICS_STORE", err)
		}
	})

	t.Run("004-04 mongodb without URI", func(t *testing.T) {
		_, _, _, err := Environment{MetricsStore: MetricsStoreMongoDB, MongoDBName: "featureflag"}.MetricsMongo()
		if err == nil || !strings.Contains(err.Error(), "MONGODB_URI") {
			t.Fatalf("MetricsMongo() error = %v, want missing MONGODB_URI", err)
		}
	})

	t.Run("004-05 mongodb without database name", func(t *testing.T) {
		_, _, _, err := Environment{
			MetricsStore: MetricsStoreMongoDB,
			MongoDBURI:   "mongodb://localhost:27017",
		}.MetricsMongo()
		if err == nil || !strings.Contains(err.Error(), "METRICS_MONGODB_NAME or MONGODB_NAME") {
			t.Fatalf("MetricsMongo() error = %v, want missing database name", err)
		}
	})
}
