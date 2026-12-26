// mapa imprime em ascii o mapa de uma era. Só pra debug.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/history"
	"github.com/nogaretti/detached-head/internal/world"
)

func main() {
	n := flag.Int("n", 8, "numero de eras")
	idx := flag.Int("era", -1, "qual era mostrar (-1 = HEAD)")
	file := flag.String("arquivo", "", "mostra o interior desse arquivo em vez do mapa da era")
	flag.Parse()

	path := "."
	if flag.NArg() > 0 {
		path = flag.Arg(0)
	}

	repo, err := history.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	eras, err := repo.Eras(*n)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	levels := dungeon.Build(eras)

	i := *idx
	if i < 0 || i >= len(levels) {
		i = len(levels) - 1
	}
	l := levels[i]

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	if *file != "" {
		l = interior(repo, eras[i], *file)
		for _, r := range l.Rooms {
			fmt.Fprintf(out, "  %-30s %d linhas\n", r.Label, r.Lines)
		}
	} else {
		fmt.Fprintf(out, "era %d/%d  %s  %d salas  mapa %dx%d\n",
			i, len(levels)-1, l.Era.Hash[:7], len(l.Rooms), l.Map.W, l.Map.H)
	}
	for y := range l.Map.H {
		for x := range l.Map.W {
			p := world.Pos{X: x, Y: y}
			switch {
			case p == l.Start:
				out.WriteByte('@')
			case l.Map.At(p) == world.StairsDown:
				out.WriteByte('>')
			case l.Map.At(p) == world.StairsUp:
				out.WriteByte('<')
			case l.Map.At(p) == world.Wall:
				out.WriteByte('#')
			case l.Map.At(p) == world.Floor:
				out.WriteByte('.')
			default:
				out.WriteByte(' ')
			}
		}
		out.WriteByte('\n')
	}
}

func interior(repo *history.Repo, era history.Era, path string) dungeon.Level {
	for _, f := range era.Files {
		if f.Path != path {
			continue
		}
		data, err := repo.Blob(f.Hash)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		return dungeon.Interior(f.Path, dungeon.Sections(f.Path, data))
	}
	fmt.Fprintln(os.Stderr, "arquivo nao existe nessa era:", path)
	os.Exit(1)
	return dungeon.Level{}
}
