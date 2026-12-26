package run

import (
	"github.com/nogaretti/detached-head/internal/dungeon"
	"github.com/nogaretti/detached-head/internal/world"
)

const (
	mirrorHP  = 25
	mirrorAtk = 4
	mirrorID  = "origem"
)

// a origem fica na sala do maior arquivo do primeiro commit, onde o primeiro bug nasceu
func findOrigin(first dungeon.Level) world.Pos {
	best, lines := first.Start, -1
	for _, r := range first.Rooms {
		if !r.Dir && r.Lines > lines {
			best, lines = r.Rect.Center(), r.Lines
		}
	}
	return best
}

// o guardião da origem é um reflexo do jogador
func mirror(at world.Pos) *Monster {
	return &Monster{ID: mirrorID, Name: "???", Glyph: '@', HP: mirrorHP, MaxHP: mirrorHP, Atk: mirrorAtk, Pos: at}
}

func (r *Run) OriginVisible() bool {
	return r.reflog == nil && r.Era == 0
}

func (r *Run) checkOrigin() {
	if !r.OriginVisible() || r.World.Player != r.Origin {
		return
	}
	r.Won = true
	r.say("git blame aponta pra voce.")
}
