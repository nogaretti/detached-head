package grid

import "testing"

func TestMove(t *testing.T) {
	// os números são os das teclas na tela (começam em 1)
	for _, c := range []struct {
		n, cols, from, dx, dy, to int
	}{
		{5, 3, 1, 1, 0, 2}, {5, 3, 3, 1, 0, 1}, {5, 3, 1, -1, 0, 3},
		{5, 3, 5, 1, 0, 4}, {5, 3, 4, -1, 0, 5},
		{5, 3, 1, 0, 1, 4}, {5, 3, 2, 0, 1, 5}, {5, 3, 3, 0, 1, 5}, {5, 3, 5, 0, -1, 2}, {5, 3, 4, 0, 1, 1},
		{6, 3, 3, 0, 1, 6}, {6, 3, 6, 1, 0, 4},
		{5, 2, 3, 0, 1, 5}, {5, 2, 4, 0, 1, 5}, {5, 2, 5, 1, 0, 5}, {5, 2, 5, 0, 1, 1},
		{5, 5, 2, 0, 1, 2},
	} {
		if got := Move(c.from-1, c.n, c.cols, c.dx, c.dy) + 1; got != c.to {
			t.Errorf("%d itens em %d colunas, de %d com (%d,%d): foi pra %d, esperava %d", c.n, c.cols, c.from, c.dx, c.dy, got, c.to)
		}
	}
	if got := Move(5, 5, 3, 0, 0); got != 4 {
		t.Errorf("cursor fora da lista devia ser puxado pra dentro, veio %d", got)
	}
}
