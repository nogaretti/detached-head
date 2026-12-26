//go:build !js

package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// cria um repo temporario onde cada passo é um commit
func fakeRepo(t *testing.T, steps []map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	repo, err := git.PlainInit(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	wt, _ := repo.Worktree()

	when := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, files := range steps {
		for path, content := range files {
			full := filepath.Join(dir, path)
			if content == "" {
				wt.Remove(path)
				continue
			}
			os.MkdirAll(filepath.Dir(full), 0o755)
			if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
			wt.Add(path)
		}
		sig := &object.Signature{Name: "teste", Email: "t@t", When: when.AddDate(0, 0, i)}
		if _, err := wt.Commit("passo\ncorpo ignorado", &git.CommitOptions{Author: sig, AllowEmptyCommits: true}); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLoadEras(t *testing.T) {
	steps := []map[string]string{
		{"main.go": "package main\n"},
		{"README.md": "oi\n"},
		{"lib/a.go": "1\n2\n3"},
		{"velho.txt": "x\n"},
		{"velho.txt": ""}, // deletado
		{"main.go": "package main\n\nfunc main() {}\n"},
	}
	eras, err := LoadEras(fakeRepo(t, steps), 3)
	if err != nil {
		t.Fatal(err)
	}

	if len(eras) != 3 {
		t.Fatalf("esperava 3 eras, veio %d", len(eras))
	}
	if eras[0].Message != "passo" {
		t.Errorf("mensagem = %q, devia ser so a primeira linha", eras[0].Message)
	}
	if !eras[0].When.Before(eras[2].When) {
		t.Error("era 0 tinha que ser a mais antiga")
	}

	if got := len(eras[0].Files); got != 1 {
		t.Errorf("primeiro commit tem 1 arquivo, veio %d", got)
	}

	last := map[string]int{}
	for _, f := range eras[2].Files {
		last[f.Path] = f.Lines
	}
	if _, ok := last["velho.txt"]; ok {
		t.Error("velho.txt foi deletado, nao devia estar na ultima era")
	}
	if last["main.go"] != 3 || last["lib/a.go"] != 3 {
		t.Errorf("linhas erradas: %v", last)
	}
}

func TestBlob(t *testing.T) {
	dir := fakeRepo(t, []map[string]string{{"main.go": "package main\n"}})
	r, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	eras, _ := r.Eras(2)
	data, err := r.Blob(eras[0].Files[0].Hash)
	if err != nil || string(data) != "package main\n" {
		t.Errorf("blob = %q, %v", data, err)
	}
}

func TestPoucosCommits(t *testing.T) {
	eras, err := LoadEras(fakeRepo(t, []map[string]string{{"a": "1\n"}, {"b": "2\n"}}), 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(eras) != 2 {
		t.Errorf("com 2 commits so da pra ter 2 eras, veio %d", len(eras))
	}
}
