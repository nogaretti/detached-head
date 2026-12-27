package dungeon

import (
	"testing"

	"github.com/nogaretti/detached-head/internal/history"
)

func TestPlayable(t *testing.T) {
	eras := []history.Era{{Hash: "a"}, {Hash: "b", Files: []history.File{{Path: "logo.png"}}}, {Hash: "c", Files: []history.File{{Path: "a.go"}}}, {Hash: "d"}}
	if got := Playable(eras); len(got) != 2 || got[0].Hash != "c" {
		t.Errorf("devia começar na era c: %v", got)
	}
	if got := Playable(eras[:2]); got != nil {
		t.Errorf("sem arquivo jogável devia vir vazio: %v", got)
	}
}
