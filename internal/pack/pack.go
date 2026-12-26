// Package pack empacota as eras de um repo e o conteúdo dos arquivos num arquivo só,
// pra versão do navegador (que não tem como ler o repo do disco).
package pack

import (
	"compress/gzip"
	"encoding/gob"
	"errors"
	"io"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/history"
)

// arquivo maior que isso fica fora do pacote; lá dentro ele vira blocos de linhas
const maxBlob = 48 * 1024

type Pack struct {
	Name  string
	Eras  []history.Era
	Blobs map[string][]byte
}

var ErrMissing = errors.New("arquivo fora do pacote")

func (p *Pack) Blob(hash string) ([]byte, error) {
	b, ok := p.Blobs[hash]
	if !ok {
		return nil, ErrMissing
	}
	return b, nil
}

type BlobSource interface {
	Blob(hash string) ([]byte, error)
}

// Make junta o conteúdo de todos os arquivos que viram sala em alguma era.
func Make(name string, eras []history.Era, src BlobSource) (*Pack, error) {
	p := &Pack{Name: name, Eras: eras, Blobs: map[string][]byte{}}
	for _, e := range eras {
		for _, f := range e.Files {
			if _, done := p.Blobs[f.Hash]; done || dungeon.Ignored(f.Path) {
				continue
			}
			data, err := src.Blob(f.Hash)
			if err != nil || len(data) > maxBlob {
				continue
			}
			p.Blobs[f.Hash] = data
		}
	}
	return p, nil
}

func Write(w io.Writer, p *Pack) error {
	gz := gzip.NewWriter(w)
	if err := gob.NewEncoder(gz).Encode(p); err != nil {
		return err
	}
	return gz.Close()
}

func Read(r io.Reader) (*Pack, error) {
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	var p Pack
	if err := gob.NewDecoder(gz).Decode(&p); err != nil {
		return nil, err
	}
	return &p, nil
}
