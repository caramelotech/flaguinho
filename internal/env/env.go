package env

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

const (
	RepositoryJSONFile  = "jsonfile"
	RepositoryMongoDB   = "mongodb"
	MetricsStoreOff     = "off"
	MetricsStoreMongoDB = "mongodb"
)

type Environment struct {
	SecretKey          string            `env:"SECRET_KEY" env-required:"true"`
	ServiceClientAT    string            `env:"SERVICE_CLIENT_AT" env-required:"true"`
	SDKClientAT        string            `env:"SDK_CLIENT_AT" env-required:"true"`
	Port               string            `env:"PORT" env-default:"3000"`
	RepositoryType     string            `env:"REPOSITORY_TYPE" env-default:"jsonfile"`
	MongoDBURI         string            `env:"MONGODB_URI"`
	MongoDBName        string            `env:"MONGODB_NAME"`
	MongoDbIdxTimeout  time.Duration     `env:"MONGODB_IDX_TIMEOUT" env-default:"2s"`
	AdminUsers         map[string]string `env:"ADMIN_USERS"`
	MetricsStore       string            `env:"METRICS_STORE" env-default:"off"`
	MetricsMongoDBName string            `env:"METRICS_MONGODB_NAME"`
}

var (
	once sync.Once
	env  *Environment
)

func Init() {
	once.Do(func() {
		env = &Environment{}
		if err := cleanenv.ReadEnv(env); err != nil {
			log.Fatalf("Failed to load environment variables: %v", err)
		}
		if env.RepositoryType != RepositoryJSONFile && env.RepositoryType != RepositoryMongoDB {
			log.Fatalf("Invalid REPOSITORY_TYPE %q: use %q or %q", env.RepositoryType, RepositoryJSONFile, RepositoryMongoDB)
		}
	})
}

func Get() *Environment {
	return env
}

func (e Environment) MetricsMongo() (uri, name string, enabled bool, err error) {
	switch e.MetricsStore {
	case "", MetricsStoreOff:
		return "", "", false, nil
	case MetricsStoreMongoDB:
		uri = e.MongoDBURI
		name = e.MetricsMongoDBName
		if name == "" {
			name = e.MongoDBName
		}
		if uri == "" {
			return "", "", false, fmt.Errorf("METRICS_STORE=mongodb requires MONGODB_URI")
		}
		if name == "" {
			return "", "", false, fmt.Errorf("METRICS_STORE=mongodb requires METRICS_MONGODB_NAME or MONGODB_NAME")
		}
		return uri, name, true, nil
	default:
		return "", "", false, fmt.Errorf("Invalid METRICS_STORE %q: use %q or %q", e.MetricsStore, MetricsStoreOff, MetricsStoreMongoDB)
	}
}

func Override(environment Environment) {
	env = &environment
}
