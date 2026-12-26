//go:build !js

package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/nogaretti/detached-head/internal/history"
	"github.com/nogaretti/detached-head/internal/pack"
)

func main() {
	n := flag.Int("eras", 8, "em quantas eras dividir o historico")
	packFile := flag.String("pack", "", "joga um arquivo .pack em vez de ler o repo")
	flag.Usage = func() {
		fmt.Println("uso: detached-head [flags] [caminho do repo]")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *packFile != "" {
		f, err := os.Open(*packFile)
		if err != nil {
			log.Fatal(err)
		}
		p, err := pack.Read(f)
		f.Close()
		if err != nil {
			log.Fatal(err)
		}
		if err := play(p.Name, p.Eras, p); err != nil {
			log.Fatal(err)
		}
		return
	}

	path := "."
	if flag.NArg() > 0 {
		path = flag.Arg(0)
	}
	fmt.Println("lendo o historico de", path, "...")
	repo, err := history.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	eras, err := repo.Eras(*n)
	if err != nil {
		log.Fatal(err)
	}
	abs, _ := filepath.Abs(path)
	if err := play(filepath.Base(abs), eras, repo); err != nil {
		log.Fatal(err)
	}
}
