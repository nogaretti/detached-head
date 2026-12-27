//go:build !js

package save

import (
	"os"
	"path/filepath"
)

// configDir é variável pros testes não mexerem na memória de verdade
var configDir = os.UserConfigDir

func file() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "detached-head", "memoria.json"), nil
}

func read() ([]byte, error) {
	path, err := file()
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// write grava do lado e troca, pra fechar o jogo no meio não deixar meio arquivo
func write(b []byte) error {
	path, err := file()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "memoria-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // depois do rename não acha mais nada, e tudo bem
	_, err = tmp.Write(b)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
