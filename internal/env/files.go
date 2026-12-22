package env

import (
	"os"
	"path/filepath"
)

// PrepareDataFiles garante que os arquivos existam. Versões antigas gravavam
// no diretório corrente: se só o arquivo antigo existir, ele é movido para que
// nenhum dado se perca na atualização.
func PrepareDataFiles(paths []string) error {
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return err
		}

		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}

		err := os.Rename(filepath.Base(path), path)
		if err == nil {
			continue
		}
		if !os.IsNotExist(err) {
			return err
		}

		if err := os.WriteFile(path, nil, 0600); err != nil {
			return err
		}
	}

	return nil
}
