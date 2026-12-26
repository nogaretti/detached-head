package art

// O dev de capuz em três vistas (frente, costas, lado). O corpo é sempre o mesmo
// e as pernas mudam pra fazer o passo.

const (
	ViewDown = iota
	ViewUp
	ViewSide // olhando pra direita; pra esquerda é só espelhar
	numViews
)

const (
	FrameIdle = iota
	FrameStepA
	FrameStepB
	numFrames
)

var playerFront = []string{
	"................",
	"......0000......",
	"....00tttt00....",
	"...0tttttttt0...",
	"...0t000000t0...",
	"...0t0y00y0t0...",
	"...0t000000t0...",
	"....0tttttt0....",
	"...00bbbbbb00...",
	"..0bb0bbbb0bb0..",
	"..0bb0bbbb0bb0..",
	"..0550bBBb0550..",
	"....0bbbbbb0....",
}

var playerBack = []string{
	"................",
	"......0000......",
	"....00tttt00....",
	"...0tttttttt0...",
	"...0ttTttTtt0...",
	"...0ttTttTtt0...",
	"...0tTTTTTTt0...",
	"....0TTTTTT0....",
	"...00b4444b00...",
	"..0bb044440bb0..",
	"..0bb044440bb0..",
	"..0550b44b0550..",
	"....0bbbbbb0....",
}

var playerSide = []string{
	"................",
	".....00000......",
	"....0ttttt00....",
	"...0tttttTTt0...",
	"...0tttT00000...",
	"...0tttT000y0...",
	"...0tttT00000...",
	"....0ttttTT0....",
	"....00bbbbb0....",
	"....0bbbbbbb0...",
	"....0bb0bbbb0...",
	"....0bb05bbb0...",
	"....0bbbbbb0....",
}

var legsFront = [numFrames][]string{
	{"....0BB00BB0....", "....0BB00BB0....", "....000..000...."},
	{"....0BB00BB0....", "....0BB0.000....", "....000........."},
	{"....0BB00BB0....", "....000.0BB0....", ".........000...."},
}

var legsSide = [numFrames][]string{
	{".....0BBBB0.....", ".....0BBBB0.....", ".....000000....."},
	{"....0BB03B0.....", "...0BB0.033B0...", "...000...0000..."},
	{"....0B30BB0.....", "...0330..0BB0...", "...0000...000..."},
}

func withLegs(body, legs []string) []string {
	return append(append([]string{}, body...), legs...)
}

// PlayerFrames devolve os desenhos do jogador [vista][quadro]
func playerFrames() [numViews][numFrames][]string {
	var out [numViews][numFrames][]string
	for f := range numFrames {
		out[ViewDown][f] = withLegs(playerFront, legsFront[f])
		out[ViewUp][f] = withLegs(playerBack, legsFront[f])
		out[ViewSide][f] = withLegs(playerSide, legsSide[f])
	}
	return out
}

// o besouro mexendo as perninhas
var bugStep = []string{
	"................",
	"................",
	"...0........0...",
	".....0....0.....",
	"......0000......",
	"....00xxxx00....",
	"...0xxXxxXxx0...",
	"..0x0xxxxxx0x0..",
	"..0xx60xx06xx0..",
	"0.0xxxxxxxxxx0.0",
	".0xXxxXXxxXx0.0.",
	"...0xxxxxxxx0...",
	"..0.0xXxxXx0.0..",
	".0..0.xxxx.0..0.",
	"......0000......",
	"................",
}
