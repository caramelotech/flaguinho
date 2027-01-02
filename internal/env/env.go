package env

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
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
	SecretKey            string            `env:"SECRET_KEY" env-required:"true"`
	ProjectSDKSecretsRaw string            `env:"PROJECT_SDK_SECRETS" env-required:"true"`
	ProjectSDKSecrets    map[string]string `env:"-"`
	Port                 string            `env:"PORT" env-default:"3000"`
	RepositoryType       string            `env:"REPOSITORY_TYPE" env-default:"jsonfile"`
	MongoDBURI           string            `env:"MONGODB_URI"`
	MongoDBName          string            `env:"MONGODB_NAME"`
	MongoDbIdxTimeout    time.Duration     `env:"MONGODB_IDX_TIMEOUT" env-default:"2s"`
	AdminUsers           map[string]string `env:"ADMIN_USERS"`
	MetricsStore         string            `env:"METRICS_STORE" env-default:"off"`
	MetricsMongoDBName   string            `env:"METRICS_MONGODB_NAME"`
}

var (
	once sync.Once
	env  *Environment
)

func Init() {
	once.Do(func() {
		env = &Environment{}
		if err := cleanenv.ReadEnv(env); err != nil {
			log.Fatalf("Failed to load environment variables: %v", envNameError(err))
		}
		if env.RepositoryType != RepositoryJSONFile && env.RepositoryType != RepositoryMongoDB {
			log.Fatalf("Invalid REPOSITORY_TYPE %q: use %q or %q", env.RepositoryType, RepositoryJSONFile, RepositoryMongoDB)
		}
		sdk, err := ParseProjectSecrets("PROJECT_SDK_SECRETS", env.ProjectSDKSecretsRaw)
		if err != nil {
			log.Fatal(err)
		}
		env.ProjectSDKSecrets = sdk
	})
}

// envNameError troca o nome do campo Go pelo nome da variável de ambiente.
func envNameError(err error) error {
	msg := err.Error()
	msg = strings.ReplaceAll(msg, "ProjectSDKSecretsRaw", "PROJECT_SDK_SECRETS")
	msg = strings.ReplaceAll(msg, "SecretKey", "SECRET_KEY")
	return errors.New(msg)
}

// ParseProjectSecrets lê o JSON project → segredo. {} é válido.
// Segredo vazio, valor que não é texto, ou JSON que não é objeto impedem a subida.
func ParseProjectSecrets(name, raw string) (map[string]string, error) {
	var decoded map[string]string
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		return nil, fmt.Errorf("%s: invalid JSON", name)
	}
	if decoded == nil {
		return nil, fmt.Errorf("%s: invalid JSON", name)
	}
	for project, secret := range decoded {
		if project == "" || secret == "" {
			return nil, fmt.Errorf("%s: empty project or secret", name)
		}
	}
	return decoded, nil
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
