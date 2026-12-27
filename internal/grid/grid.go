// Package grid é a navegação de um menu em tabela. Fica separado do game pra dar pra testar sem abrir janela.
package grid

// Move devolve o novo cursor num menu de n itens em cols colunas, preenchido linha por linha.
// Pros lados dá a volta dentro da linha; pra cima e pra baixo dá a volta mantendo a coluna.
// Se a última linha é incompleta e não tem aquela coluna, vai pro último item.
func Move(cur, n, cols, dx, dy int) int {
	if n <= 0 || cols <= 0 {
		return 0
	}
	cur = min(max(cur, 0), n-1)
	row, col := cur/cols, cur%cols
	if dx != 0 {
		size := min(cols, n-row*cols)
		return row*cols + (col+dx+size)%size
	}
	if dy != 0 {
		rows := (n + cols - 1) / cols
		if rows == 1 {
			return cur
		}
		return min((row+dy+rows)%rows*cols+col, n-1)
	}
	return cur
}
