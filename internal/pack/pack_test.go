package pack

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/nogaretti/detached-head/internal/history"
)

type fake map[string]string

func (f fake) Blob(h string) ([]byte, error) {
	if s, ok := f[h]; ok {
		return []byte(s), nil
	}
	return nil, errors.New("nao tem")
}

func TestIdaEVolta(t *testing.T) {
	eras := []history.Era{
		{Hash: "aaa", When: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Message: "inicio", Files: []history.File{
			{Path: "main.go", Lines: 1, Hash: "1"},
			{Path: "logo.png", Lines: 0, Hash: "2"},
			{Path: "grande.go", Lines: 9000, Hash: "3"},
		}},
	}
	src := fake{"1": "package main\n", "2": "PNG", "3": strings.Repeat("x\n", maxBlob)}

	p, err := Make("teste", eras, src)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := p.Blobs["2"]; ok {
		t.Error("imagem nao entra no pacote")
	}
	if _, ok := p.Blobs["3"]; ok {
		t.Error("arquivo grande demais nao entra no pacote")
	}

	var buf bytes.Buffer
	if err := Write(&buf, p); err != nil {
		t.Fatal(err)
	}
	back, err := Read(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if back.Name != "teste" || back.Eras[0].Message != "inicio" || !back.Eras[0].When.Equal(eras[0].When) {
		t.Errorf("voltou diferente: %+v", back.Eras[0])
	}
	if data, err := back.Blob("1"); err != nil || string(data) != "package main\n" {
		t.Errorf("blob = %q, %v", data, err)
	}
	if _, err := back.Blob("3"); !errors.Is(err, ErrMissing) {
		t.Error("blob que ficou de fora devia dar ErrMissing")
	}
}
