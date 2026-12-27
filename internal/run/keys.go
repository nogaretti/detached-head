package run

import (
	"sort"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/world"
)

// Pra voltar da era k pra k-1 precisa do hash de k-1, que fica escondido
// dentro de um dos arquivos que mudaram entre as duas.

// no máximo esses suspeitos por era, senão em repo grande o hash fica perdido entre centenas de arquivos
const maxSuspects = 5

type change struct {
	path  string
	delta int
	code  bool
	fresh bool // não existia na era anterior
}

// allChanges devolve, pra cada era k >= 1, os arquivos que mudaram desde a era k-1 (criados ou
// modificados), dos que mais mudaram pros que menos mudaram.
func allChanges(levels []dungeon.Level) map[int][]change {
	out := map[int][]change{}
	for k := 1; k < len(levels); k++ {
		type prevFile struct {
			hash  string
			lines int
		}
		prev := map[string]prevFile{}
		for _, f := range levels[k-1].Era.Files {
			prev[f.Path] = prevFile{f.Hash, f.Lines}
		}

		var changes []change
		for _, f := range levels[k].Era.Files {
			p, existed := prev[f.Path]
			if (existed && p.hash == f.Hash) || dungeon.Ignored(f.Path) {
				continue
			}
			changes = append(changes, change{f.Path, abs(f.Lines - p.lines), dungeon.IsCode(f.Path), !existed})
		}
		// código primeiro: json e arquivo de tradução gigante mudam muito mas não são interessantes
		sort.Slice(changes, func(i, j int) bool {
			if changes[i].code != changes[j].code {
				return changes[i].code
			}
			if changes[i].delta != changes[j].delta {
				return changes[i].delta > changes[j].delta
			}
			return changes[i].path < changes[j].path
		})

		out[k] = changes
	}
	return out
}

func (r *Run) setupKeys() {
	all := allChanges(r.Levels)
	r.traits = pickTraits(r.Levels, all)
	r.changed = map[int][]string{}
	r.altKey = map[int]string{}
	r.keyFile = map[int]string{}
	r.unlocked = map[int]bool{}
	r.checked = map[int]map[string]bool{}
	for k := 1; k < len(r.Levels); k++ {
		files := suspects(r.traits[k], all[k])
		r.changed[k] = files
		if len(files) == 0 {
			r.unlocked[k-1] = true // nada mudou, passagem livre
			continue
		}
		i := int(hashOf(r.Levels[k].Era.Hash) % uint64(len(files)))
		r.keyFile[k] = files[i]
		if r.traits[k] == TraitMerge {
			r.altKey[k] = files[(i+1)%len(files)]
		}
	}
}

// Changed são os arquivos modificados na era atual (onde o hash pode estar).
func (r *Run) Changed() []string { return r.changed[r.Era] }

func (r *Run) IsChanged(path string) bool {
	for _, f := range r.changed[r.Era] {
		if f == path {
			return true
		}
	}
	return false
}

// Checked diz se o jogador já vasculhou esse arquivo na era atual.
func (r *Run) Checked(path string) bool { return r.checked[r.Era][path] }

// HasKey diz se já dá pra voltar uma era.
func (r *Run) HasKey() bool { return r.Era == 0 || r.unlocked[r.Era-1] }

// só conta como vasculhado se o hash não ficou pra trás; se ficou, a bússola volta pra ele
func (r *Run) markChecked(it *interior) {
	if it.key != nil || it.vaultHash {
		r.found[it.era] = it.file
		return
	}
	if r.checked[it.era] == nil {
		r.checked[it.era] = map[string]bool{}
	}
	r.checked[it.era][it.file] = true
}

// põe o hash numa câmara do arquivo que não seja a entrada nem a do bug
func (r *Run) placeKey(it *interior, home dungeon.Room) {
	if !r.holdsKey(it.era, it.file) || r.unlocked[it.era-1] {
		return
	}
	var options []dungeon.Room
	for _, sec := range it.level.Rooms {
		if !sec.Rect.Contains(it.level.Start) && sec.Label != home.Label {
			options = append(options, sec)
		}
	}
	var p world.Pos
	if len(options) > 0 {
		p = options[hashOf(it.file+"#key")%uint64(len(options))].Rect.Center()
	} else {
		// arquivo de uma câmara só: canto de cima
		first := it.level.Rooms[0].Rect
		p = world.Pos{X: first.X + first.W - 1, Y: first.Y}
	}
	if r.wantsVault(it.era, it.file) {
		it.vault = r.newVault(it.era)
		it.vaultDoor = p
		it.vaultHash = true
		it.level.Map.Set(p, world.VaultDoor)
		return
	}
	it.key = &p
}

// KeyPos é onde tá o hash, se o jogador tá no arquivo que tem ele.
func (r *Run) KeyPos() (world.Pos, bool) {
	switch {
	case r.inside == nil:
		return world.Pos{}, false
	case r.inVault:
		return r.inside.vault.Hash, r.inside.vaultHash
	case r.inside.key == nil:
		return world.Pos{}, false
	}
	return *r.inside.key, true
}

func (r *Run) pickKey() {
	it := r.inside
	key, ok := r.KeyPos()
	if !ok || key != r.World.Player {
		return
	}
	// no merge tem dois: pegou um, o outro caminho perde a serventia
	for _, other := range r.interiors {
		if other.era == it.era {
			other.key, other.vaultHash = nil, false
		}
	}
	r.found[it.era] = ""
	r.markChecked(it)
	r.unlocked[it.era-1] = true
	short := r.Levels[it.era-1].Era.Hash
	if len(short) > 7 {
		short = short[:7]
	}
	r.say("você pegou o hash %s! aperte , pra voltar no tempo (dá pra viajar daqui mesmo).", short)
}
