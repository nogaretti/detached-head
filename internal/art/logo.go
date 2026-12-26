package art

// Fonte em blocos 5x7 só pras letras do logo.
var logoFont = map[rune][]string{
	'D': {"####.", "#...#", "#...#", "#...#", "#...#", "#...#", "####."},
	'E': {"#####", "#....", "#....", "####.", "#....", "#....", "#####"},
	'T': {"#####", "..#..", "..#..", "..#..", "..#..", "..#..", "..#.."},
	'A': {".###.", "#...#", "#...#", "#####", "#...#", "#...#", "#...#"},
	'C': {".####", "#....", "#....", "#....", "#....", "#....", ".####"},
	'H': {"#...#", "#...#", "#...#", "#####", "#...#", "#...#", "#...#"},
	' ': {".....", ".....", ".....", ".....", ".....", ".....", "....."},
}

// LogoPixels devolve os pixels acesos do texto (só as letras do logo), na grade de blocos.
func LogoPixels(s string) (pixels [][2]int, width int) {
	x := 0
	for _, r := range s {
		g, ok := logoFont[r]
		if !ok {
			continue
		}
		for y, row := range g {
			for dx, c := range row {
				if c == '#' {
					pixels = append(pixels, [2]int{x + dx, y})
				}
			}
		}
		x += 6
	}
	return pixels, x - 1
}

const LogoHeight = 7
