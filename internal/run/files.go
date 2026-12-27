package run

import (
	"fmt"
	"strings"

	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/puzzle"
	"github.com/nogaretti/detached-head/internal/world"
)

// Source lê o conteúdo dos arquivos (o history.Repo implementa).
type Source interface {
	Blob(hash string) ([]byte, error)
}

// interior é o "dentro" de um arquivo numa era. Fica guardado, então o que morreu lá continua morto.
type interior struct {
	level    dungeon.Level
	file     string
	era      int
	monsters []*Monster
	key      *world.Pos // onde tá o hash da era anterior, se esse arquivo tem
	hotfixes []world.Pos

	vault     *puzzle.Puzzle // cofre com o hash dentro (quando não fica no chão)
	vaultDoor world.Pos
	vaultHash bool // o hash ainda tá no cofre
}

func interiorKey(era int, file string) string {
	return fmt.Sprintf("%d|%s", era, file)
}

func (r *Run) InFile() bool { return r.inside != nil }

// File é o arquivo onde o jogador tá (vazio se não tá em nenhum).
func (r *Run) File() string {
	if r.inside == nil {
		return ""
	}
	return r.inside.file
}

// Interact usa o que tá embaixo do jogador: escada > entra no arquivo, escada < sai.
func (r *Run) Interact() bool {
	if r.busy() {
		return false
	}
	if r.inVault {
		v := r.inside.vault
		if r.World.Map.At(r.World.Player) == world.StairsUp {
			r.leaveVault()
			return true
		}
		was := v.Solved
		if v.Press(r.World.Player) {
			r.World.Turn++
			r.afterPuzzle(was)
			r.tick()
			return true
		}
		return false
	}
	switch r.World.Map.At(r.World.Player) {
	case world.StairsDown:
		return r.enterFile()
	case world.StairsUp:
		r.leaveFile()
		return true
	case world.VaultDoor:
		return r.enterVault()
	}
	return false
}

func (r *Run) enterFile() bool {
	lvl := &r.Levels[r.Era]
	room := lvl.RoomAt(r.World.Player)
	if room == nil || room.Dir {
		return false
	}

	it := r.interiorFor(r.Era, room.Path)
	r.inside = it
	r.markChecked(it)
	r.door = r.World.Player
	r.World.Map = it.level.Map
	r.World.Player = it.level.Start
	r.landSafely() // o bug que te perseguiu até a escada pode estar bem ali
	r.say("você entrou em %s.", room.Path)
	r.arrive()
	return true
}

func (r *Run) leaveFile() {
	r.say("você saiu de %s.", r.inside.file)
	r.inside = nil
	r.World.Map = r.Levels[r.Era].Map
	r.World.Player = r.door
	r.landSafely()
}

func (r *Run) fileIn(era int, path string) (dungeon.Room, bool) {
	for _, room := range r.Levels[era].Rooms {
		if !room.Dir && room.Path == path {
			return room, true
		}
	}
	return dungeon.Room{}, false
}

func (r *Run) interiorFor(era int, path string) *interior {
	key := interiorKey(era, path)
	if it, ok := r.interiors[key]; ok {
		return it
	}

	var data []byte
	lines := 0
	for _, f := range r.Levels[era].Era.Files {
		if f.Path == path {
			lines = f.Lines
			if r.src != nil {
				data, _ = r.src.Blob(f.Hash)
			}
			break
		}
	}
	sections := dungeon.Sections(path, data)
	if data == nil && lines > 0 {
		sections = dungeon.Blocks(lines) // sem o conteúdo, pelo menos o tamanho certo
	}
	it := &interior{
		level: dungeon.Interior(path, sections),
		file:  path,
		era:   era,
	}
	r.populate(it, strings.Split(string(data), "\n"))
	r.interiors[key] = it
	return it
}

// a maior câmara do arquivo, onde o bug dele mora
func biggest(l dungeon.Level) dungeon.Room {
	best := l.Rooms[0]
	for _, room := range l.Rooms[1:] {
		if room.Lines > best.Lines {
			best = room
		}
	}
	return best
}

// snippet escolhe uma linha "de verdade" da seção pra aparecer na batalha
func snippet(lines []string, sec dungeon.Room, seed uint64) string {
	type cand struct {
		n    int
		text string
	}
	var cands []cand
	for n := sec.Start; n < sec.Start+sec.Lines && n <= len(lines); n++ {
		t := strings.TrimSpace(lines[n-1])
		if len(t) < 8 || len(t) > 60 || strings.HasPrefix(t, "//") || strings.HasPrefix(t, "#") ||
			strings.HasPrefix(t, "*") || strings.HasPrefix(t, "--") {
			continue
		}
		cands = append(cands, cand{n, t})
	}
	if len(cands) == 0 {
		return ""
	}
	c := cands[seed%uint64(len(cands))]
	return fmt.Sprintf("linha %d: %s", c.n, c.text)
}

// o arquivo que guarda o hash sempre tem bug, menos no caminho do cofre de um merge
func (r *Run) bugIn(era int, file dungeon.Room) bool {
	if r.traits[era] == TraitMerge && r.keyFile[era] == file.Path {
		return false
	}
	return hasBug(file) || r.holdsKey(era, file.Path)
}

func (r *Run) populate(it *interior, lines []string) {
	home := biggest(it.level)
	age := len(r.Levels) - 1 - it.era
	if r.Tutorial && it.era == 0 {
		return
	}
	// em arquivo pequeno o centro da câmara pode ser onde o jogador aparece
	spot := home.Rect.Center()
	if spot == it.level.Start || spot == it.level.Stairs {
		spot = world.Pos{X: home.Rect.X + home.Rect.W - 1, Y: home.Rect.Y + home.Rect.H - 1}
	}

	if it.era == 0 && it.file == r.OriginFile {
		r.Origin = spot
		it.monsters = append(it.monsters, mirror(spot))
	} else if file, ok := r.fileIn(it.era, it.file); ok && r.bugIn(it.era, file) {
		// um paradoxo pode ter apagado ele
		if at, dead := r.killedAt[it.file]; !dead || at > it.era {
			bug := newBug(file, age)
			bug.Pos = spot
			bug.Where = home.Label
			bug.Snippet = snippet(lines, home, hashOf("snip:"+it.file))
			switch t := r.traits[it.era]; {
			case t == TraitFix:
				bug.HP = max(8, bug.HP*2/3)
			case t == TraitNew:
				bug.HP = max(8, bug.HP*2/3)
				bug.Atk += 2
			case t == TraitSmall || t == TraitMerge && r.holdsKey(it.era, it.file):
				bug.HP += guardHP
			}
			bug.MaxHP = bug.HP
			it.monsters = append(it.monsters, bug)
			if r.traits[it.era] == TraitFix {
				r.addRegression(it, home, bug)
			}
		}
	}

	r.placeKey(it, home)

	// às vezes tem um hotfix numa câmara do meio
	if len(it.level.Rooms) > 1 && (r.traits[it.era] == TraitGiant || int(hashOf("hotfix:"+it.file)%100) < hotfixPct) {
		sec := it.level.Rooms[1+int(hashOf("hotfix-sala:"+it.file)%uint64(len(it.level.Rooms)-1))]
		p := world.Pos{X: sec.Rect.X, Y: sec.Rect.Y}
		if (it.key == nil || *it.key != p) && (it.vault == nil || it.vaultDoor != p) {
			it.hotfixes = append(it.hotfixes, p)
		}
	}

	for _, sec := range it.level.Rooms {
		entrance := sec.Rect.Contains(it.level.Start)
		if r.Tutorial || r.traits[it.era] == TraitDocs || entrance || sec.Label == home.Label || hashOf("warn:"+it.file+"#"+sec.Label)%3 != 0 {
			continue
		}
		w := newWarning(it.file, sec, age)
		w.Where = sec.Label
		w.Snippet = snippet(lines, sec, hashOf("snip:"+w.ID))
		it.monsters = append(it.monsters, w)
	}
}

// travelInFile viaja sem sair do arquivo: o jogador aparece na versão dele da outra era,
// na mesma função se ela já existia. Se o arquivo inteiro não existia, cai no reflog.
func (r *Run) travelInFile(dir, target int) {
	if r.inVault {
		r.leaveVault()
	}
	file := r.inside.file
	section := ""
	if room := r.inside.level.RoomAt(r.World.Player); room != nil {
		section = room.Label
	}
	short := r.Levels[target].Era.Hash
	if len(short) > 7 {
		short = short[:7]
	}

	r.Era = target
	r.brew()
	r.ensureEra(target)
	room, existed := r.fileIn(target, file)
	if !existed {
		// volta pro mapa da era na porta de onde ele entrou, e de lá cai no reflog
		r.inside = nil
		r.World.Map = r.Levels[target].Map
		r.World.Player = r.door
		r.enterReflog()
		r.say("%s não existia em %s. você caiu no reflog.", file, short)
		return
	}

	it := r.interiorFor(target, file)
	r.inside = it
	r.door = room.Rect.Center()
	r.markChecked(it)
	r.World.Map = it.level.Map
	r.World.Player = it.level.Start
	landed := false
	for _, sec := range it.level.Rooms {
		if sec.Label == section && section != "" {
			r.World.Player = sec.Rect.Center()
			landed = true
			break
		}
	}
	r.landSafely()

	where := "na mesma função"
	switch {
	case landed:
	case section == "":
		where = "na entrada"
	default:
		where = "na entrada (" + section + " não existe nessa era)"
	}
	r.say("%s -> %s, dentro de %s %s.", direction(dir), short, file, where)
	r.arrive()
}
