//go:build !js

package save

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func useDir(t *testing.T, dir string, err error) {
	t.Helper()
	old := configDir
	configDir = func() (string, error) { return dir, err }
	t.Cleanup(func() { configDir = old })
}

func TestLembraEntrePartidas(t *testing.T) {
	dir := t.TempDir()
	useDir(t, dir, nil)
	d := Load()
	d.Trained = true
	d.Finish("abc", EndReset)
	d.Finish("abc", EndReset)
	d.Finish("abc", EndClean)
	d.Finish("outro", EndReset)
	if err := d.Store(); err != nil {
		t.Fatal(err)
	}
	got := Load()
	if !got.Trained || got.Repos["abc"] != (Repo{Loops: 2, Last: EndClean}) || got.Repos["outro"].Loops != 1 {
		t.Errorf("voltou diferente: %+v", got)
	}
	if fs, _ := os.ReadDir(filepath.Join(dir, "detached-head")); len(fs) != 1 {
		t.Errorf("sobrou arquivo temporário: %v", fs)
	}
}

func TestMemoriaEstragadaViraPrimeiraNoite(t *testing.T) {
	for _, s := range []string{"", "{", "null", `[]`, `{"repos":{"a":{"loops":-9}}}`, `{"trained":"x"}`} {
		d := decode([]byte(s))
		if d.Trained || d.Repos == nil || d.Repos["a"].Loops != 0 {
			t.Errorf("%q virou %+v", s, d)
		}
		d.Finish("a", EndReset) // não pode dar panic
	}
}

func TestSemOndeGravarSoDevolveErro(t *testing.T) {
	useDir(t, "", errors.New("sem HOME"))
	d := Load()
	if d.Repos == nil || d.Store() == nil {
		t.Error("devia começar em branco e avisar que não gravou")
	}
}
