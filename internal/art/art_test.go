package art

import (
	"fmt"
	"testing"
)

func TestSpritesBemFormados(t *testing.T) {
	all := map[string][]string{
		"bug": bug, "bugStep": bugStep, "bugBig": bugBig, "warning": warning, "glitch": glitch,
		"hashCoin": hashCoin, "hotfix": hotfix, "origin": origin, "stairsDown": stairsDown,
		"stairsUp": stairsUp, "portalA": portalA, "portalB": portalB,
		"vaultDoor": vaultDoor, "conflictBlock": conflictBlock, "mergeMark": mergeMark, "gateBars": gateBars,
		"testFail": testFail, "testPass": testPass, "decalPaper": decalPaper, "decalCable": decalCable,
		"decalMug": decalMug, "decalFloppy": decalFloppy, "decalCrack": decalCrack, "decalNote": decalNote,
		"decalShard": decalShard, "propVent": propVent, "propTodo": propTodo,
		"orig0": orig[0], "orig1": orig[1], "pager": pager, "monitor0": propMonitor[0], "monitor1": propMonitor[1], "rack0": rack[0], "rack1": rack[1],
	}
	for v, frames := range playerFrames() {
		for f, rows := range frames {
			all[fmt.Sprintf("player%d.%d", v, f)] = rows
		}
	}
	for name, s := range all {
		checkSprite(t, name, s, 16)
	}
	for name, s := range map[string][]string{"heart": iconHeart, "cafe": iconCoffee, "foco": iconFoco, "focoVazio": iconFocoEmpty,
		"espada": iconSword, "pesado": iconHeavy, "cura": iconHeal, "corrompe": iconCorrupt, "imita": iconMimic} {
		checkSprite(t, name, s, 8)
	}
}

func checkSprite(t *testing.T, name string, s []string, size int) {
	t.Helper()
	if len(s) != size {
		t.Errorf("%s tem %d linhas, devia ter %d", name, len(s), size)
	}
	for y, row := range s {
		if len([]rune(row)) != size {
			t.Errorf("%s linha %d tem %d pixels: %q", name, y, len([]rune(row)), row)
		}
		for _, c := range row {
			if _, ok := Palette[c]; !ok && c != '.' {
				t.Errorf("%s linha %d usa a cor %q que nao ta na paleta", name, y, c)
			}
		}
	}
}
