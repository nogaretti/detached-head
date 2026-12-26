package history

import "time"

type File struct {
	Path  string
	Lines int
	Hash  string // hash do blob, pra ler o conteúdo depois
}

// Era é uma "foto" do repositório num commit. Era 0 é a mais antiga.
type Era struct {
	Index   int
	Hash    string
	When    time.Time
	Message string
	Files   []File
}
