package run

import (
	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/world"
)

const (
	mirrorHP  = 30
	mirrorAtk = 4
	mirrorID  = "origem"
)

// a origem fica dentro do maior arquivo do primeiro commit, onde o primeiro bug nasceu
func originFile(first dungeon.Level) string {
	best, lines := "", -1
	for _, r := range first.Rooms {
		if !r.Dir && r.Lines > lines {
			best, lines = r.Path, r.Lines
		}
	}
	return best
}

// o guardião da origem é um reflexo do jogador
func mirror(at world.Pos) *Monster {
	return &Monster{ID: mirrorID, Name: "???", Glyph: '@', HP: mirrorHP, MaxHP: mirrorHP, Atk: mirrorAtk, Pos: at}
}

// OriginVisible diz se o jogador tá dentro do arquivo da origem, na gênese.
func (r *Run) OriginVisible() bool {
	return r.inside != nil && r.inside.era == 0 && r.inside.file == r.OriginFile
}

// OriginDoor é onde fica a escada do arquivo da origem no mapa da gênese.
func (r *Run) OriginDoor() (world.Pos, bool) {
	room, ok := r.fileIn(0, r.OriginFile)
	return room.Rect.Center(), ok
}

func (r *Run) checkOrigin() {
	if !r.OriginVisible() || r.World.Player != r.Origin {
		return
	}
	r.Won = true
	r.say("git blame aponta pra voce.")
}
