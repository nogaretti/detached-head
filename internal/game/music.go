package game

import (
	"bytes"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

// A trilha também é gerada no código: três músicas em loop que trocam com fade.

type track int

const (
	trackNone track = iota
	trackExplore
	trackBoss
	trackCinema
	numTracks
)

const musicVolume = 0.22

type music struct {
	players [numTracks]*audio.Player
	vol     [numTracks]float64
	want    track
	muted   bool
}

// notas em Hz
const (
	nE2, nF2, nG2, nA2       = 82.41, 87.31, 98.00, 110.00
	nC3, nD3, nE3            = 130.81, 146.83, 164.81
	nE4, nF4, nG4, nGs4, nA4 = 329.63, 349.23, 392.00, 415.30, 440.00
	nB4, nC5, nD5, nE5, nG5  = 493.88, 523.25, 587.33, 659.25, 783.99
	nA5                      = 880.00
)

type chord struct {
	bass  float64
	notes []float64
}

// mix é um buffer onde as notas vão sendo somadas
type mix []float64

func (m mix) note(start, dur, freq float64, w wave, vol, attack, release float64) {
	i0 := int(start * sampleRate)
	n := int(dur * sampleRate)
	phase := 0.0
	for i := 0; i < n && i0+i < len(m); i++ {
		t := float64(i) / sampleRate
		phase += freq / sampleRate
		var v float64
		switch w {
		case square:
			v = 0.6
			if math.Mod(phase, 1) > 0.5 {
				v = -0.6
			}
		case triangle:
			v = 4*math.Abs(math.Mod(phase, 1)-0.5) - 1
		case noise:
			v = rand.Float64()*2 - 1
		}
		env := min(1, t/max(attack, 0.001)) * min(1, (dur-t)/max(release, 0.001))
		m[i0+i] += v * vol * max(0, env)
	}
}

// bumbo: um seno que despenca de grave
func (m mix) kick(start, vol float64) {
	i0 := int(start * sampleRate)
	phase := 0.0
	for i := 0; i < int(0.16*sampleRate) && i0+i < len(m); i++ {
		t := float64(i) / sampleRate
		phase += (40 + 110*math.Exp(-t*30)) / sampleRate
		m[i0+i] += math.Sin(2*math.Pi*phase) * vol * math.Exp(-t*18)
	}
}

func (m mix) pcm() []byte {
	peak := 0.0
	for _, v := range m {
		peak = max(peak, math.Abs(v))
	}
	if peak > 1 {
		for i := range m {
			m[i] /= peak
		}
	}
	return pcm(m)
}

var calm = []chord{
	{nA2, []float64{nA4, nC5, nE5}}, {nF2, []float64{nF4, nA4, nC5}},
	{nC3, []float64{nC5, nE5, nG5}}, {nG2, []float64{nG4, nB4, nD5}},
}

// exploração: baixo triangular, arpejo lento com eco e um chimbal bem baixinho
func exploreTrack() []byte {
	bpm := 84.0
	beat := 60 / bpm
	bars := 8
	m := make(mix, int(float64(bars*4)*beat*sampleRate))
	for bar := range bars {
		c := calm[(bar/2)%len(calm)]
		t0 := float64(bar*4) * beat
		m.note(t0, beat*2, c.bass, triangle, 0.38, 0.02, 0.3)
		m.note(t0+beat*2, beat*2, c.bass*2, triangle, 0.26, 0.02, 0.3)
		for k := range 8 {
			f := c.notes[[]int{0, 1, 2, 1, 0, 2, 1, 2}[k]]
			t := t0 + float64(k)*beat/2
			m.note(t, beat*0.45, f, triangle, 0.12, 0.005, 0.2)
			m.note(t+beat*0.75, beat*0.4, f, triangle, 0.06, 0.005, 0.2) // eco
			if k%2 == 1 {
				m.note(t, 0.03, 0, noise, 0.03, 0.001, 0.02)
			}
		}
	}
	return m.pcm()
}

// boss: progressão andaluza, baixo pulsando em colcheia, bumbo, caixa e arpejo rápido
func bossTrack() []byte {
	bpm := 138.0
	beat := 60 / bpm
	prog := []chord{
		{nA2, []float64{nA4, nC5, nE5}}, {nG2, []float64{nG4, nB4, nD5}},
		{nF2, []float64{nF4, nA4, nC5}}, {nE2, []float64{nE4, nGs4, nB4}},
	}
	bars := 8
	m := make(mix, int(float64(bars*4)*beat*sampleRate))
	for bar := range bars {
		c := prog[bar%len(prog)]
		t0 := float64(bar*4) * beat
		for k := range 8 {
			t := t0 + float64(k)*beat/2
			f := c.bass
			if k%2 == 1 {
				f *= 2
			}
			m.note(t, beat*0.42, f, square, 0.22, 0.003, 0.05)
		}
		for k := range 4 {
			t := t0 + float64(k)*beat
			m.kick(t, 0.7)
			if k%2 == 1 {
				m.note(t, 0.12, 0, noise, 0.22, 0.001, 0.1)
			}
		}
		for k := range 16 {
			f := c.notes[k%3]
			if bar%4 == 3 && k >= 12 {
				f = nA5
			}
			m.note(t0+float64(k)*beat/4, beat*0.2, f, square, 0.07, 0.002, 0.04)
		}
	}
	return m.pcm()
}

// cinema: acordes longos que entram e saem devagar, com um sininho de vez em quando
func cinemaTrack() []byte {
	bpm := 60.0
	beat := 60 / bpm
	prog := []chord{
		{nA2, []float64{nA4, nC5, nE5}}, {nF2, []float64{nF4, nA4, nC5}},
		{nD3, []float64{nD5, nF4, nA4}}, {nE3, []float64{nE4, nGs4, nB4}},
	}
	bars := 8
	m := make(mix, int(float64(bars*4)*beat*sampleRate))
	for bar := range bars {
		c := prog[(bar/2)%len(prog)]
		t0 := float64(bar*4) * beat
		if bar%2 == 0 {
			m.note(t0, beat*8, c.bass, triangle, 0.3, 1.2, 1.5)
			for _, f := range c.notes {
				m.note(t0, beat*8, f, triangle, 0.09, 1.5, 2)
			}
		}
		if bar%2 == 1 {
			m.note(t0+beat, beat*2.5, c.notes[2]*2, triangle, 0.06, 0.005, 2)
		}
	}
	return m.pcm()
}

func newMusic(ctx *audio.Context) *music {
	mu := &music{}
	for t, gen := range map[track]func() []byte{trackExplore: exploreTrack, trackBoss: bossTrack, trackCinema: cinemaTrack} {
		data := gen()
		p, err := ctx.NewPlayer(audio.NewInfiniteLoop(bytes.NewReader(data), int64(len(data))))
		if err != nil {
			continue
		}
		p.SetVolume(0)
		mu.players[t] = p
	}
	return mu
}

// update faz o fade: a música que o jogo quer sobe, as outras descem e param
func (mu *music) update() {
	if mu == nil {
		return
	}
	for t := trackExplore; t < numTracks; t++ {
		p := mu.players[t]
		if p == nil {
			continue
		}
		target := 0.0
		if t == mu.want && !mu.muted {
			target = musicVolume
		}
		step := musicVolume / 60
		switch {
		case mu.vol[t] < target:
			mu.vol[t] = min(target, mu.vol[t]+step)
		case mu.vol[t] > target:
			mu.vol[t] = max(target, mu.vol[t]-step)
		}
		p.SetVolume(mu.vol[t])
		switch {
		case mu.vol[t] > 0 && !p.IsPlaying():
			p.Play()
		case mu.vol[t] == 0 && p.IsPlaying():
			p.Pause()
		}
	}
}

// qual música combina com o que tá na tela
func (g *Game) wantedTrack() track {
	boss := false
	if g.run != nil {
		if b := g.run.Battle(); b != nil && b.Enemy.Boss() && !b.Done {
			boss = true
		}
	}
	switch g.scene {
	case sceneCut:
		if g.cut != nil && g.cut.beat().mute {
			return trackNone
		}
		if boss || (g.cut != nil && g.cut.beat().boss) {
			return trackBoss
		}
		return trackCinema
	case scenePlay, scenePause:
		switch {
		case g.run.Dead:
			return trackNone
		case g.run.Won:
			return trackCinema
		case boss:
			return trackBoss
		case g.tut == nil && g.originSilence():
			return trackNone
		}
		return trackExplore
	}
	return trackCinema
}
