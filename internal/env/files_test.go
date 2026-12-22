package env

import (
	"os"
	"testing"
)

func TestPrepareDataFiles(t *testing.T) {
	t.Chdir(t.TempDir())

	if err := os.WriteFile("users.json", []byte("legacy"), 0600); err != nil {
		t.Fatal(err)
	}

	paths := []string{"data/users.json", "data/audit_log.json"}
	// A segunda execução não pode sobrescrever o que já foi migrado.
	for range 2 {
		if err := PrepareDataFiles(paths); err != nil {
			t.Fatal(err)
		}
	}

	for path, want := range map[string]string{"data/users.json": "legacy", "data/audit_log.json": ""} {
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
}
