package dungeon

import (
	"fmt"
	"strings"
	"testing"
)

func names(s []Section) string {
	var out []string
	for _, x := range s {
		out = append(out, x.Name)
	}
	return strings.Join(out, ",")
}

func TestSectionsGo(t *testing.T) {
	src := `package run

import (
	"fmt"
	"os"
)

type Run struct {
	Era int
}

func New() *Run {
	return &Run{}
}

func (r *Run) Travel(dir int) bool {
	if dir < 0 {
		return false
	}
	return true
}
`
	s := Sections("run.go", []byte(src))
	if got := names(s); got != "topo,Run,New,Travel" {
		t.Errorf("secoes = %s", got)
	}
	total := 0
	for _, x := range s {
		total += x.Lines
	}
	if total != 21 {
		t.Errorf("as secoes tem que cobrir o arquivo todo: %d linhas", total)
	}
	if s[3].Lines != 6 {
		t.Errorf("Travel tem 6 linhas, veio %d", s[3].Lines)
	}
}

func TestSectionsOutrasLinguagens(t *testing.T) {
	tests := []struct {
		file, src, want string
	}{
		{"a.py", "import os\n\nclass Foo:\n    def bar(self):\n        pass\n\ndef main():\n    pass\n", "Foo,main"},
		{"a.md", "# Titulo\ntexto\n## Instalar\nfaz assim\n", "Titulo,Instalar"},
		{"a.js", "export function init() {}\nconst run = () => {}\nexport default class App {}\n", "init,run,App"},
		{"a.c", "#include <stdio.h>\n\nint soma(int a, int b) {\n  if (a) return 1;\n  return a+b;\n}\n", "soma"},
		{"a.sh", "#!/bin/sh\nlimpa() {\n  rm x\n}\n", "limpa"},
	}
	for _, tt := range tests {
		if got := names(Sections(tt.file, []byte(tt.src))); got != tt.want {
			t.Errorf("%s: secoes = %s, esperava %s", tt.file, got, tt.want)
		}
	}
}

func TestSectionsSemRegra(t *testing.T) {
	src := strings.Repeat("linha\n", 100)
	s := Sections("dados.txt", []byte(src))
	if len(s) != 3 || s[0].Name != "linhas 1-40" || s[2].Lines != 20 {
		t.Errorf("devia dividir em blocos de 40: %+v", s)
	}
}

func TestSectionsJuntaQuandoTemMuitas(t *testing.T) {
	var b strings.Builder
	for i := range 50 {
		fmt.Fprintf(&b, "func f%d() {\n}\n", i)
	}
	s := Sections("x.go", []byte(b.String()))
	if len(s) > maxSections {
		t.Errorf("%d secoes, maximo é %d", len(s), maxSections)
	}
	if !strings.Contains(s[0].Name, "…") {
		t.Errorf("secoes juntadas deviam ter o nome do intervalo: %q", s[0].Name)
	}
}
