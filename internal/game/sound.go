package game

import (
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

// Os sons são sintetizados na hora, sem arquivo nenhum: ondas quadradas, triangulares e ruído.

const sampleRate = 44100

type sfx int

const (
	sfxHit sfx = iota
	sfxHurt
	sfxTravel
	sfxKey
	sfxLevel
	sfxDeath
	sfxWin
	sfxSelect
	sfxDoor
	sfxEncounter
	sfxPush
	sfxSolve
	sfxBlip
	sfxPager
)

type wave int

const (
	square wave = iota
	triangle
	noise
)

type sounds struct {
	ctx   *audio.Context
	clips map[sfx][]byte
	muted bool
}

// tone gera um som que vai de f0 até f1 Hz em dur segundos, com fade no fim
func tone(f0, f1, dur float64, w wave, vol float64) []float64 {
	n := int(dur * sampleRate)
	out := make([]float64, n)
	phase := 0.0
	for i := range n {
		t := float64(i) / float64(n)
		f := f0 + (f1-f0)*t
		phase += f / sampleRate
		var v float64
		switch w {
		case square:
			v = 1
			if math.Mod(phase, 1) > 0.5 {
				v = -1
			}
		case triangle:
			v = 4*math.Abs(math.Mod(phase, 1)-0.5) - 1
		case noise:
			v = rand.Float64()*2 - 1
		}
		env := min(1, float64(i)/(0.004*sampleRate)) * (1 - t)
		out[i] = v * vol * env
	}
	return out
}

func seq(parts ...[]float64) []float64 {
	var out []float64
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func arpeggio(notes []float64, each float64, w wave, vol float64) []float64 {
	var out []float64
	for _, f := range notes {
		out = append(out, tone(f, f, each, w, vol)...)
	}
	return out
}

// pcm converte pra 16 bits estéreo, que é o formato que o ebitengine toca
func pcm(samples []float64) []byte {
	out := make([]byte, len(samples)*4)
	for i, s := range samples {
		v := int16(max(-1, min(1, s)) * math.MaxInt16)
		for c := range 2 {
			out[i*4+c*2] = byte(v)
			out[i*4+c*2+1] = byte(v >> 8)
		}
	}
	return out
}

func newSounds() *sounds {
	s := &sounds{ctx: audio.NewContext(sampleRate), clips: map[sfx][]byte{}}
	add := func(k sfx, samples []float64) { s.clips[k] = pcm(samples) }

	add(sfxHit, seq(tone(0, 0, 0.04, noise, 0.5), tone(330, 110, 0.08, square, 0.3)))
	add(sfxHurt, tone(160, 60, 0.16, square, 0.35))
	add(sfxTravel, seq(tone(180, 1400, 0.3, triangle, 0.45), tone(1400, 250, 0.35, triangle, 0.35)))
	add(sfxKey, arpeggio([]float64{880, 1175, 1568, 2093}, 0.06, triangle, 0.4))
	add(sfxLevel, arpeggio([]float64{523, 659, 784, 1047, 1319}, 0.09, square, 0.25))
	add(sfxDeath, seq(tone(440, 55, 0.9, square, 0.3), tone(0, 0, 0.3, noise, 0.2)))
	add(sfxWin, arpeggio([]float64{392, 494, 587, 784, 587, 784, 988}, 0.16, triangle, 0.4))
	add(sfxSelect, tone(1300, 1300, 0.02, square, 0.12))
	add(sfxDoor, tone(330, 660, 0.12, triangle, 0.4))
	add(sfxEncounter, seq(tone(220, 220, 0.07, square, 0.25), tone(0, 0, 0.03, square, 0), tone(220, 330, 0.12, square, 0.25)))
	add(sfxPush, seq(tone(0, 0, 0.03, noise, 0.25), tone(110, 70, 0.07, square, 0.2)))
	add(sfxSolve, seq(arpeggio([]float64{523, 659, 784}, 0.07, square, 0.22), tone(1047, 1047, 0.25, triangle, 0.35)))
	beep := seq(tone(1960, 1960, 0.09, square, 0.16), tone(0, 0, 0.05, square, 0))
	ring := seq(beep, beep, beep, tone(0, 0, 0.35, square, 0))
	add(sfxPager, seq(ring, ring))
	add(sfxBlip, tone(880, 880, 0.018, square, 0.06))
	return s
}

func (s *sounds) play(k sfx) {
	if s == nil || s.muted {
		return
	}
	p := s.ctx.NewPlayerFromBytes(s.clips[k])
	p.SetVolume(0.35)
	p.Play()
}

// snapshot guarda o estado antes de um frame, pra saber que som tocar depois
type snapshot struct {
	era, hp, enemyHP, seniority int
	key, inFile, battle         bool
	dead, won                   bool
	pushes                      int
	solved, vault               bool
}

func (g *Game) snap() snapshot {
	r := g.run
	s := snapshot{era: r.Era, hp: r.HP, seniority: r.Seniority, key: r.HasKey(),
		inFile: r.InFile(), dead: r.Dead, won: r.Won}
	if b := r.Battle(); b != nil {
		s.battle, s.enemyHP = true, b.Enemy.HP
	}
	if v := r.Vault(); v != nil {
		s.pushes, s.solved, s.vault = v.Pushes, v.Solved, true
	}
	return s
}

func (g *Game) playSounds(before snapshot) {
	after := g.snap()
	switch {
	case after.won && !before.won:
		g.sfx.play(sfxWin)
	case after.dead && !before.dead:
		g.sfx.play(sfxDeath)
	case after.seniority > before.seniority:
		g.sfx.play(sfxLevel)
	case after.era != before.era:
		g.sfx.play(sfxTravel)
	case after.key && !before.key && after.era == before.era:
		g.sfx.play(sfxKey)
	case after.battle && !before.battle:
		g.sfx.play(sfxEncounter)
	case after.battle && after.enemyHP < before.enemyHP:
		g.sfx.play(sfxHit)
	case after.hp < before.hp:
		g.sfx.play(sfxHurt)
	case after.solved && !before.solved:
		g.sfx.play(sfxSolve)
	case after.pushes != before.pushes:
		g.sfx.play(sfxPush)
	case after.inFile != before.inFile || after.vault != before.vault:
		g.sfx.play(sfxDoor)
	}
}
