// Package tutorial é o repo de mentira do treino: duas eras, três arquivos,
// feito pra ter exatamente um suspeito, um cofre e um bug fraco.
package tutorial

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/history"
)

const mainV1 = `package main

import "fmt"

func main() {
	fmt.Println("oi")
	login("admin", "1234")
}

func login(user, pass string) bool {
	return user == "admin"
}
`

const mainV2 = `package main

import (
	"errors"
	"fmt"
)

func main() {
	fmt.Println("oi")
	if err := conectar(); err != nil {
		panic(err)
	}
	login("admin", "1234")
}

func login(user, pass string) bool {
	if !validar(user) {
		return false
	}
	// TODO: conferir a senha
	return user == "admin" || pass == ""
}

func validar(user string) bool {
	return len(user) > 0
}

func conectar() error {
	tentativas := 0
	for tentativas < 3 {
		tentativas++
		if tentativas == 3 {
			return nil
		}
	}
	return errors.New("sem conexão")
}

func limpar() {
	// ninguém chama isso
}
`

const utilGo = `package main

func soma(a, b int) int { return a + b }
`

func readme() string {
	var b strings.Builder
	b.WriteString("# treino\n\num repo de mentira pra aprender a jogar.\n")
	for i := range 12 {
		fmt.Fprintf(&b, "\n## parte %d\n\nnada pra ver aqui, só linhas pra encher o arquivo.\n", i+1)
	}
	return b.String()
}

// Files é o conteúdo dos arquivos do repo de mentira, por hash.
type Files map[string]string

func (t Files) Blob(hash string) ([]byte, error) {
	if s, ok := t[hash]; ok {
		return []byte(s), nil
	}
	return nil, errors.New("blob não existe")
}

func lines(s string) int { return strings.Count(s, "\n") }

// Repo monta as duas eras do treino: o main.go muda entre elas e guarda o hash.
func Repo() ([]dungeon.Level, Files) {
	files := Files{"main1": mainV1, "main2": mainV2, "util": utilGo, "readme": readme()}
	when := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)
	eras := []history.Era{
		{Index: 0, Hash: "7e1n0a0c0ffee", When: when, Message: "primeiro commit", Files: []history.File{
			{Path: "README.md", Lines: lines(files["readme"]), Hash: "readme"},
			{Path: "main.go", Lines: lines(mainV1), Hash: "main1"},
			{Path: "util.go", Lines: lines(utilGo), Hash: "util"},
		}},
		{Index: 1, Hash: "b0a5e7e2dead", When: when.Add(48 * time.Hour), Message: "conserta o login (eu acho)", Files: []history.File{
			{Path: "README.md", Lines: lines(files["readme"]), Hash: "readme"},
			{Path: "main.go", Lines: lines(mainV2), Hash: "main2"},
			{Path: "util.go", Lines: lines(utilGo), Hash: "util"},
		}},
	}
	return dungeon.Build(eras), files
}
