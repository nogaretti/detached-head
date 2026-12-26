package run

// Senioridade: corrigir bug dá experiência, e cada nível aumenta vida e ataque.
// O stash não dá experiência, então poupar os bugs do passado tem um preço.

type rank struct {
	Title string
	XP    int // experiência pra chegar nesse nível
	HP    int
	Atk   int
	Foco  int
}

var ranks = []rank{
	{"estagiário", 0, 40, 5, 5},
	{"júnior", 30, 44, 6, 5},
	{"pleno", 80, 48, 6, 6},
	{"sênior", 150, 52, 7, 6},
	{"staff", 260, 56, 8, 7},
}

func (r *Run) rank() rank { return ranks[r.Seniority] }

// Rank é o título do nível atual (estagiario, junior...).
func (r *Run) Rank() string { return r.rank().Title }

func (r *Run) MaxHP() int   { return r.rank().HP }
func (r *Run) MaxFoco() int { return r.rank().Foco }
func (r *Run) atk() int     { return r.rank().Atk }

// NextXP é quanto falta de experiência pro próximo nível (0 se já tá no máximo).
func (r *Run) NextXP() int {
	if r.Seniority+1 >= len(ranks) {
		return 0
	}
	return ranks[r.Seniority+1].XP - r.XP
}

func (r *Run) gainXP(n int) {
	r.XP += n
	for r.Seniority+1 < len(ranks) && r.XP >= ranks[r.Seniority+1].XP {
		old := r.MaxHP()
		r.Seniority++
		r.HP += r.MaxHP() - old
		r.say("PROMOÇÃO! agora você é %s: mais vida e mais ataque.", r.Rank())
		if r.battle != nil {
			r.battle.say("promovido a %s!", r.Rank())
		}
	}
}
