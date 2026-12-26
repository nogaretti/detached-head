// pack empacota um repo pra versão do navegador.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/nogaretti/detached-head/internal/history"
	"github.com/nogaretti/detached-head/internal/pack"
)

func main() {
	n := flag.Int("eras", 8, "em quantas eras dividir o historico")
	out := flag.String("o", "", "arquivo de saida (padrao: <nome do repo>.pack)")
	name := flag.String("nome", "", "nome que aparece no jogo (padrao: nome da pasta)")
	manifest := flag.String("manifest", "", "atualiza essa lista json de pacotes (pra pagina web)")
	flag.Parse()

	path := "."
	if flag.NArg() > 0 {
		path = flag.Arg(0)
	}
	abs, _ := filepath.Abs(path)
	if *name == "" {
		*name = filepath.Base(abs)
	}
	if *out == "" {
		*out = *name + ".pack"
	}

	repo, err := history.Open(path)
	check(err)
	eras, err := repo.Eras(*n)
	check(err)
	p, err := pack.Make(*name, eras, repo)
	check(err)

	f, err := os.Create(*out)
	check(err)
	check(pack.Write(f, p))
	check(f.Close())

	info, _ := os.Stat(*out)
	fmt.Printf("%s: %d eras, %d arquivos, %d KB\n", *out, len(eras), len(p.Blobs), info.Size()/1024)

	if *manifest != "" {
		check(updateManifest(*manifest, entry{
			Name:  *name,
			Eras:  len(eras),
			Files: len(eras[len(eras)-1].Files),
			First: eras[0].When.Format("2006-01-02"),
			Last:  eras[len(eras)-1].When.Format("2006-01-02"),
			KB:    info.Size() / 1024,
		}))
	}
}

type entry struct {
	Name  string `json:"name"`
	Eras  int    `json:"eras"`
	Files int    `json:"files"`
	First string `json:"first"`
	Last  string `json:"last"`
	KB    int64  `json:"kb"`
}

// troca a entrada do mesmo nome ou adiciona no fim
func updateManifest(path string, e entry) error {
	var list []entry
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &list); err != nil {
			return err
		}
	}
	found := false
	for i := range list {
		if list[i].Name == e.Name {
			list[i], found = e, true
		}
	}
	if !found {
		list = append(list, e)
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
