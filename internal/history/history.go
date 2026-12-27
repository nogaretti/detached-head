//go:build !js

package history

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// arquivos maiores que isso não são lidos (lockfiles, assets, etc)
const maxFileSize = 512 * 1024

type Repo struct {
	git *git.Repository
}

func Open(path string) (*Repo, error) {
	// EnableDotGitCommonDir é o que faz git worktree funcionar
	repo, err := git.PlainOpenWithOptions(path, &git.PlainOpenOptions{DetectDotGit: true, EnableDotGitCommonDir: true})
	if errors.Is(err, git.ErrRepositoryNotExists) {
		repo, err = git.PlainOpen(path) // repo bare não tem .git pra procurar
	}
	if err != nil {
		return nil, fmt.Errorf("abrindo repo: %w", err)
	}
	return &Repo{git: repo}, nil
}

// LoadEras é o atalho pra Open + Eras.
func LoadEras(path string, n int) ([]Era, error) {
	r, err := Open(path)
	if err != nil {
		return nil, err
	}
	return r.Eras(n)
}

// Blob lê o conteúdo de um arquivo pelo hash.
func (r *Repo) Blob(hash string) ([]byte, error) {
	b, err := r.git.BlobObject(plumbing.NewHash(hash))
	if err != nil {
		return nil, err
	}
	if b.Size > maxFileSize {
		return nil, errors.New("arquivo grande demais")
	}
	rd, err := b.Reader()
	if err != nil {
		return nil, err
	}
	defer rd.Close()
	return io.ReadAll(rd)
}

// Eras divide o histórico do HEAD em até n eras, sempre incluindo o primeiro e o último commit.
func (r *Repo) Eras(n int) ([]Era, error) {
	if n < 2 {
		return nil, errors.New("precisa de pelo menos 2 eras")
	}

	commits, err := firstParentHistory(r.git)
	if err != nil {
		return nil, err
	}

	picked := pickEvenly(commits, n)
	lines := map[plumbing.Hash]int{} // o mesmo blob se repete muito entre eras

	eras := make([]Era, len(picked))
	for i, c := range picked {
		files, err := readTree(c, lines)
		if err != nil {
			return nil, fmt.Errorf("lendo commit %s: %w", c.Hash.String()[:7], err)
		}
		eras[i] = Era{
			Index:   i,
			Hash:    c.Hash.String(),
			When:    c.Committer.When,
			Message: firstLine(c.Message),
			Files:   files,
		}
	}
	return eras, nil
}

// segue só o primeiro pai pra ter uma linha do tempo reta, sem os commits de dentro dos merges
func firstParentHistory(repo *git.Repository) ([]*object.Commit, error) {
	ref, err := repo.Head()
	if err != nil {
		return nil, fmt.Errorf("lendo HEAD: %w", err)
	}

	c, err := repo.CommitObject(ref.Hash())
	if err != nil {
		return nil, err
	}

	var out []*object.Commit
	for {
		out = append(out, c)
		if c.NumParents() == 0 {
			break
		}
		if c, err = c.Parent(0); errors.Is(err, plumbing.ErrObjectNotFound) {
			break // clone raso (--depth): o passado acaba no commit mais velho que veio
		} else if err != nil {
			return nil, err
		}
	}

	// do mais antigo pro mais novo
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

func pickEvenly(commits []*object.Commit, n int) []*object.Commit {
	if len(commits) <= n {
		return commits
	}
	out := make([]*object.Commit, n)
	last := len(commits) - 1
	for i := range n {
		out[i] = commits[i*last/(n-1)]
	}
	return out
}

func readTree(c *object.Commit, cache map[plumbing.Hash]int) ([]File, error) {
	tree, err := c.Tree()
	if err != nil {
		return nil, err
	}

	var files []File
	err = tree.Files().ForEach(func(f *object.File) error {
		if !f.Mode.IsFile() {
			return nil
		}
		n, ok := cache[f.Hash]
		if !ok {
			n = countLines(f)
			cache[f.Hash] = n
		}
		files = append(files, File{Path: f.Name, Lines: n, Hash: f.Hash.String()})
		return nil
	})
	return files, err
}

// binário ou grande demais conta como 0
func countLines(f *object.File) int {
	if f.Size > maxFileSize {
		return 0
	}
	r, err := f.Reader()
	if err != nil {
		return 0
	}
	defer r.Close()

	data, err := io.ReadAll(r)
	if err != nil || bytes.IndexByte(data, 0) >= 0 {
		return 0
	}
	n := bytes.Count(data, []byte("\n"))
	if len(data) > 0 && data[len(data)-1] != '\n' {
		n++
	}
	return n
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}
