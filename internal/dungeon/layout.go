package dungeon

import (
	"hash/fnv"
	"path"
	"sort"
	"strings"
)

// o mapa é dividido em slots, cada sala ocupa um slot
const (
	slotW = 16
	slotH = 10
)

type slot struct{ X, Y int }

var around = [8]slot{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}}

// fnv e não maphash: precisa dar o mesmo valor em toda execução
func hash(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return h.Sum64()
}

func parentDir(p string) string {
	d := path.Dir(p)
	if d == "." || d == "/" {
		return ""
	}
	return d
}

func depth(d string) int {
	if d == "" {
		return 0
	}
	return strings.Count(d, "/") + 1
}

// layout guarda o slot de cada pasta e arquivo que já existiu no histórico.
// Como é calculado uma vez só pra todas as eras, um arquivo nunca muda de lugar.
type layout struct {
	used  map[slot]bool
	dirs  map[string]slot
	files map[string]slot
}

func newLayout(files []string) *layout {
	l := &layout{used: map[slot]bool{}, dirs: map[string]slot{}, files: map[string]slot{}}

	dirSet := map[string]bool{"": true}
	for _, f := range files {
		for d := parentDir(f); d != ""; d = parentDir(d) {
			dirSet[d] = true
		}
	}
	dirs := make([]string, 0, len(dirSet))
	for d := range dirSet {
		dirs = append(dirs, d)
	}
	sort.Slice(dirs, func(i, j int) bool {
		if depth(dirs[i]) != depth(dirs[j]) {
			return depth(dirs[i]) < depth(dirs[j])
		}
		return dirs[i] < dirs[j]
	})

	// pastas filhas vão pra longe da mãe, numa direção que depende do nome
	for _, d := range dirs {
		if d == "" {
			l.dirs[d] = l.take(slot{0, 0})
			continue
		}
		p := l.dirs[parentDir(d)]
		dir := around[hash(d)%8]
		l.dirs[d] = l.take(slot{p.X + dir.X*2, p.Y + dir.Y*2})
	}

	sorted := append([]string(nil), files...)
	sort.Strings(sorted)
	for _, f := range sorted {
		hub := l.dirs[parentDir(f)]
		dir := around[hash(f)%8]
		l.files[f] = l.take(slot{hub.X + dir.X, hub.Y + dir.Y})
	}
	return l
}

// take pega o slot livre mais perto de want, procurando em anéis cada vez maiores
func (l *layout) take(want slot) slot {
	var got slot
	for r := 0; ; r++ {
		if ring(want, r, func(s slot) bool {
			if l.used[s] {
				return false
			}
			l.used[s] = true
			got = s
			return true
		}) {
			return got
		}
	}
}

// ring visita as 8*r posições do anel de raio r em volta de c. Para quando fn devolve true.
func ring(c slot, r int, fn func(slot) bool) bool {
	if r == 0 {
		return fn(c)
	}
	for i := -r; i < r; i++ {
		if fn(slot{c.X + i, c.Y - r}) || fn(slot{c.X + r, c.Y + i}) ||
			fn(slot{c.X - i, c.Y + r}) || fn(slot{c.X - r, c.Y - i}) {
			return true
		}
	}
	return false
}

func (l *layout) bounds() (lo, hi slot) {
	first := true
	for s := range l.used {
		if first {
			lo, hi, first = s, s, false
			continue
		}
		lo = slot{min(lo.X, s.X), min(lo.Y, s.Y)}
		hi = slot{max(hi.X, s.X), max(hi.Y, s.Y)}
	}
	return lo, hi
}
