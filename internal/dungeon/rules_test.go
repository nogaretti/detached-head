package dungeon

import "testing"

func TestRoomSizeCabeNoSlot(t *testing.T) {
	for _, lines := range []int{0, 1, 5, 50, 200, 1000, 5000, 100000} {
		w, h := RoomSize(lines)
		if w < MinRoomW || w > MaxRoomW || h < MinRoomH || h > MaxRoomH {
			t.Errorf("RoomSize(%d) = %dx%d, tem que ficar entre %dx%d e %dx%d",
				lines, w, h, MinRoomW, MinRoomH, MaxRoomW, MaxRoomH)
		}
	}
}

func TestRoomSizeNuncaDiminui(t *testing.T) {
	pw, ph := RoomSize(0)
	for lines := 1; lines <= 20000; lines += 7 {
		w, h := RoomSize(lines)
		if w < pw || h < ph {
			t.Fatalf("RoomSize(%d) = %dx%d é menor que a de um arquivo com menos linhas (%dx%d)",
				lines, w, h, pw, ph)
		}
		pw, ph = w, h
	}
}

func TestIgnored(t *testing.T) {
	tests := map[string]bool{
		"main.go":                     false,
		"README.md":                   false,
		"go.sum":                      true,
		"web/package-lock.json":       true,
		"assets/logo.PNG":             true,
		"node_modules/react/index.js": true,
		"web/node_modules/x/y.js":     true,
		"internal/vendorizado/a.go":   false,
		"docs/fonts/Inter.woff2":      true,
		"cmd/vendor-tool/main.go":     false,
	}
	for p, want := range tests {
		if got := Ignored(p); got != want {
			t.Errorf("Ignored(%q) = %v, esperava %v", p, got, want)
		}
	}
}

func TestRoomSizeArquivoGrandeEGrande(t *testing.T) {
	sw, sh := RoomSize(10)
	bw, bh := RoomSize(3000)
	if bw*bh <= sw*sh {
		t.Errorf("arquivo de 3000 linhas (%dx%d) tem que ter sala maior que um de 10 (%dx%d)", bw, bh, sw, sh)
	}
}
