package run

import (
	"sort"
	"strings"

	"github.com/nogaretti/detached-head/internal/dungeon"
)

// Trait é a regra própria de uma era, tirada do commit de verdade: a mensagem, a hora, os arquivos
// que ele mexeu e o tamanho da mudança. O HEAD e a gênese não têm, porque já têm papel próprio na partida.
type Trait int

const (
	TraitNone  Trait = iota
	TraitFix         // bugs mais fracos, mas cada um trouxe uma regressão
	TraitMerge       // o hash tá em dois arquivos: um cofre e uma luta
	TraitGiant       // mais lugar pra procurar, mais recompensa
	TraitDocs        // dois suspeitos e nenhum warning
	TraitSmall       // um arquivo só, com um bug teimoso guardando
	TraitNight       // escuro: ninguém enxerga longe, nem os bugs
	TraitNew         // bugs recém-nascidos: pouca vida, mordida forte
	TraitTests       // o cofre é de testes, e as lutas começam com mais foco
)

const (
	giantSuspects = 8
	docsSuspects  = 2
	guardHP       = 8 // o que o bug teimoso tem a mais
	nightWake     = 4
	nightStart    = 23 // hora
	nightEnd      = 5
	testsFoco     = 4
	minMeasured   = 3 // com menos eras que isso no meio, não dá pra dizer qual é grande ou pequena
)

var traitText = map[Trait][2]string{
	TraitFix:   {"commit de correção", "bugs mais fracos, mas cada um trouxe uma regressão junto"},
	TraitMerge: {"commit em duas frentes", "o hash tá em dois lugares, um com cofre e outro com luta. escolha"},
	TraitGiant: {"commit gigante", "mais arquivos suspeitos, mas todos têm hotfix e os bugs dão mais xp"},
	TraitDocs:  {"commit de documentação", "alguém anotou tudo. só dois suspeitos, e nenhum warning"},
	TraitSmall: {"commit pequeno", "um suspeito só, e o bug dele é teimoso"},
	TraitNight: {"commit de madrugada", "tá escuro. você enxerga pouco, e os bugs também"},
	TraitNew:   {"commit de novidade", "bugs recém-nascidos, com pouca vida e mordida forte"},
	TraitTests: {"commit de teste", "cofre de testes, e toda luta começa com 4 de foco"},
}

func (t Trait) Name() string { return traitText[t][0] }
func (t Trait) Rule() string { return traitText[t][1] }

// Trait é a regra da era atual. Na subida ninguém mais procura hash, então não vale.
func (r *Run) Trait() Trait {
	if r.Returning {
		return TraitNone
	}
	return r.traits[r.Era]
}

func hasAny(s string, words ...string) bool {
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

// o que o commit diz de si mesmo, do mais específico pro mais geral
func traitsOf(l dungeon.Level, changes []change) []Trait {
	var out []Trait
	msg := strings.ToLower(l.Era.Message)
	if len(changes) >= 2 && hasAny(msg, "merge") {
		out = append(out, TraitMerge)
	}
	if hasAny(msg, "test", "ci:", "ci ") {
		out = append(out, TraitTests)
	}
	if hasAny(msg, "readme", "doc") {
		out = append(out, TraitDocs)
	}
	if hasAny(msg, "fix", "corrig", "conserta", "arruma", "bug") {
		out = append(out, TraitFix)
	}
	if h := l.Era.When.Hour(); !l.Era.When.IsZero() && (h >= nightStart || h < nightEnd) {
		out = append(out, TraitNight)
	}
	// a mensagem não disse, mas os arquivos que mais mudaram dizem
	fresh, tests, docs := 0, 0, 0
	top := changes[:min(len(changes), maxSuspects)]
	for _, c := range top {
		if c.fresh {
			fresh++
		}
		if hasAny(strings.ToLower(c.path), "test", "spec") {
			tests++
		}
		if strings.HasSuffix(strings.ToLower(c.path), ".md") {
			docs++
		}
	}
	if tests > 0 {
		out = append(out, TraitTests)
	}
	if fresh*2 >= len(top) && fresh > 0 {
		out = append(out, TraitNew)
	}
	if docs > 0 {
		out = append(out, TraitDocs)
	}
	return out
}

// pickTraits dá uma regra pra cada era do meio, sem repetir enquanto der
func pickTraits(levels []dungeon.Level, changes map[int][]change) map[int]Trait {
	out := map[int]Trait{}
	used := map[Trait]bool{}
	var rest []int
	for k := len(levels) - 2; k >= 1; k-- {
		if len(changes[k]) == 0 {
			continue // passagem livre: não tem o que procurar
		}
		for _, t := range traitsOf(levels[k], changes[k]) {
			if !used[t] {
				out[k], used[t] = t, true
				break
			}
		}
		if out[k] == TraitNone {
			rest = append(rest, k)
		}
	}
	if len(levels)-2 < minMeasured {
		return out
	}

	// quem não disse nada de especial é medido pelo tamanho da mudança
	size := func(k int) int {
		n := 0
		for _, c := range changes[k] {
			n += c.delta
		}
		return n
	}
	sort.SliceStable(rest, func(i, j int) bool { return size(rest[i]) > size(rest[j]) })
	if len(rest) > 0 && len(changes[rest[0]]) > maxSuspects {
		out[rest[0]] = TraitGiant
		rest = rest[1:]
	}
	if n := len(rest); n > 0 {
		out[rest[n-1]] = TraitSmall
		rest = rest[:n-1]
	}
	// repetir pode, desde que não seja do lado de uma igual
	for _, k := range rest {
		options := traitsOf(levels[k], changes[k])
		if len(changes[k]) >= 2 {
			options = append(options, TraitMerge)
		}
		for _, t := range options {
			if out[k-1] != t && out[k+1] != t {
				out[k] = t
				break
			}
		}
	}
	return out
}

// suspects são os arquivos onde o hash pode estar, conforme a regra da era
func suspects(t Trait, changes []change) []string {
	n := maxSuspects
	switch t {
	case TraitGiant:
		n = giantSuspects
	case TraitDocs, TraitMerge:
		n = docsSuspects
	case TraitSmall:
		n = 1
	}
	var out []string
	for i := 0; i < len(changes) && i < n; i++ {
		out = append(out, changes[i].path)
	}
	sort.Strings(out)
	return out
}

// holdsKey diz se o hash daquela era tá nesse arquivo (no merge são dois)
func (r *Run) holdsKey(era int, file string) bool {
	return r.keyFile[era] == file || (r.traits[era] == TraitMerge && r.altKey[era] == file)
}

// SideOf diz o que espera num dos dois caminhos do merge ("" se não é um deles).
func (r *Run) SideOf(file string) string {
	switch {
	case r.Trait() != TraitMerge || r.inside != nil:
		return ""
	case file == r.keyFile[r.Era]:
		return "cofre"
	case file == r.altKey[r.Era]:
		return "luta"
	}
	return ""
}

// a distância em que os bugs acordam
func (r *Run) wake() int {
	if r.Trait() == TraitNight {
		return nightWake
	}
	return wakeRadius
}

// regressão é o que veio junto com a correção: um warning do lado do bug
func (r *Run) addRegression(it *interior, home dungeon.Room, bug *Monster) {
	for y := home.Rect.Y; y < home.Rect.Y+home.Rect.H; y++ {
		for x := home.Rect.X; x < home.Rect.X+home.Rect.W; x++ {
			p := bug.Pos
			p.X, p.Y = x, y
			if p == bug.Pos || p == it.level.Start || !adjacent(p, bug.Pos) || !it.level.Map.Walkable(p) {
				continue
			}
			w := newWarning(it.file, home, len(r.Levels)-1-it.era)
			w.ID, w.Name = "warn:"+it.file+"#regressao", "regressão de "+bug.Name
			w.Pos, w.Where, w.Snippet = p, bug.Where, bug.Snippet
			it.monsters = append(it.monsters, w)
			return
		}
	}
}
