// pack empacota um repo pra versão do navegador.
package main

import (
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
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
