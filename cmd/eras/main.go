// eras mostra como um repo é dividido em eras. Só pra debug.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/nogaretti/detached-head/internal/history"
)

func main() {
	n := flag.Int("n", 8, "numero de eras")
	flag.Parse()

	path := "."
	if flag.NArg() > 0 {
		path = flag.Arg(0)
	}

	start := time.Now()
	eras, err := history.LoadEras(path, *n)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}

	for _, e := range eras {
		total := 0
		for _, f := range e.Files {
			total += f.Lines
		}
		msg := e.Message
		if len(msg) > 50 {
			msg = msg[:50] + "…"
		}
		fmt.Printf("era %d  %s  %s  %5d arquivos  %7d linhas  %s\n",
			e.Index, e.Hash[:7], e.When.Format("2006-01-02"), len(e.Files), total, msg)
	}
	fmt.Printf("\ncarregou em %v\n", time.Since(start).Round(time.Millisecond))
}
