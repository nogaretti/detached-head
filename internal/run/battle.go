package run

import "fmt"

const (
	startFoco     = 3
	focoEvery     = 12 // turnos pra recuperar 1 de foco
	maxBattleLog  = 5
	forceDamage   = 10
	forceRecoil   = 3
	revertBonus   = 2
	replicateFrac = 4 // o bug recupera 1/4 da vida
)

type Action int

const (
	ActDebug Action = iota
	ActBlame
	ActRevert
	ActForce
	ActStash
	ActMerge // só contra o boss, quando ele tá fraco
)

type ActionInfo struct {
	Action  Action
	Name    string
	Desc    string
	Cost    int
	Enabled bool
}

type IntentKind int

const (
	IntentAttack IntentKind = iota
	IntentHeavy
	IntentReplicate
	IntentCorrupt
	IntentMimic
)

type Intent struct {
	Kind IntentKind
	Text string
}

// Battle é a luta contra um monstro. O mapa fica parado enquanto ela acontece.
type Battle struct {
	Enemy  *Monster
	Intent Intent
	Log    []string
	Done   bool   // acabou (vitória ou stash), esperando o jogador confirmar
	Result string // o que aparece no fim
	Phase  int    // fase do boss: 0, 1 (metade da vida), 2 (dá pra fazer merge)

	blamed     bool
	lastHit    int // último dano que o jogador levou, pro revert
	lastDealt  int
	lastAction Action
	acted      bool
	round      int
}

func (b *Battle) say(format string, args ...any) {
	b.Log = append(b.Log, fmt.Sprintf(format, args...))
	if len(b.Log) > maxBattleLog {
		b.Log = b.Log[len(b.Log)-maxBattleLog:]
	}
}

func (r *Run) Battle() *Battle { return r.battle }

// InPast diz se matar esse monstro aqui criaria um paradoxo.
func (r *Run) CreatesParadox(m *Monster) bool {
	return !m.Glitch && !m.Warning && m.ID != mirrorID && r.Era < len(r.Levels)-1
}

func (r *Run) startBattle(m *Monster) {
	r.battle = &Battle{Enemy: m}
	switch {
	case m.ID == mirrorID:
		r.battle.say("HEAD@{1}, você de ontem à noite, bloqueia a origem.")
	case m.Glitch:
		r.battle.say("um glitch do tempo te encontrou.")
	case m.Where != "" && !m.Warning:
		r.battle.say("um bug saiu de %s!", m.Where)
	default:
		r.battle.say("%s apareceu!", m.Name)
	}
	r.battle.Intent = r.chooseIntent(m)
}

var actionTable = []ActionInfo{
	{ActDebug, "depurar", "ataque normal", 0, true},
	{ActBlame, "git blame", "acha a fraqueza: o próximo golpe é crítico", 2, true},
	{ActRevert, "git revert", "desfaz o último dano que você levou", 2, true},
	{ActForce, "--force", fmt.Sprintf("%d de dano, mas te machuca %d", forceDamage, forceRecoil), 1, true},
	{ActStash, "git stash", "guarda o bug e sai da luta sem matar", 3, true},
}

// Actions é o menu de batalha, com o que dá pra usar agora.
func (r *Run) Actions() []ActionInfo {
	out := make([]ActionInfo, len(actionTable))
	copy(out, actionTable)
	for i := range out {
		out[i].Enabled = r.Foco >= out[i].Cost
		if out[i].Action == ActStash && r.battle != nil && r.battle.Enemy.ID == mirrorID {
			out[i].Enabled = false
			out[i].Desc = "não dá pra guardar o próprio reflexo"
		}
		if out[i].Action == ActRevert && r.battle != nil && r.battle.lastHit == 0 {
			out[i].Enabled = false
		}
	}
	if b := r.battle; b != nil && b.Enemy.ID == mirrorID && b.Phase >= 2 {
		out = append(out, ActionInfo{ActMerge, "git merge", "junta a história dele com a sua, sem apagar ninguém", 0, true})
	}
	return out
}

// a fase sobe conforme o boss perde vida; cada fase nova tem fala na tela
func (r *Run) updatePhase() {
	b := r.battle
	m := b.Enemy
	if m.ID != mirrorID || m.HP <= 0 {
		return
	}
	switch pct := m.HP * 100 / m.MaxHP; {
	case pct <= mergeBelow && b.Phase < 2:
		b.Phase = 2
		b.say("ORIG: espera! você não precisa apagar ele.")
	case pct <= 50 && b.Phase < 1:
		b.Phase = 1
		b.say("HEAD@{1} lembra de tudo que você esqueceu.")
	}
}

func (r *Run) chooseIntent(m *Monster) Intent {
	if m.ID == mirrorID {
		// na segunda metade ele alterna entre imitar e o force push de ontem
		if r.battle != nil && r.battle.Phase >= 1 && r.battle.round%2 == 0 {
			return Intent{IntentHeavy, "prepara o --force de ontem à noite"}
		}
		return Intent{IntentMimic, "vai IMITAR o que você fizer"}
	}
	roll := r.rng.IntN(100)
	switch {
	case m.Glitch:
		if roll < 50 {
			return Intent{IntentCorrupt, "vai CORROMPER seu foco"}
		}
	case m.Warning:
		if roll < 20 {
			return Intent{IntentHeavy, "prepara um ATAQUE FORTE"}
		}
	default:
		if roll < 15 && m.HP < m.MaxHP {
			return Intent{IntentReplicate, "vai se REPLICAR (recupera vida)"}
		}
		if roll < 40 {
			return Intent{IntentHeavy, "prepara um ATAQUE FORTE"}
		}
	}
	return Intent{IntentAttack, "vai atacar"}
}

// Act resolve a ação do jogador e depois a do inimigo.
func (r *Run) Act(a Action) {
	b := r.battle
	if b == nil || b.Done || r.Dead {
		return
	}
	var info ActionInfo
	for _, x := range r.Actions() {
		if x.Action == a {
			info = x
		}
	}
	if !info.Enabled {
		return
	}
	r.Foco -= info.Cost
	m := b.Enemy

	switch a {
	case ActDebug:
		dmg := r.roll(r.atk())
		if b.blamed {
			dmg *= 2
			b.blamed = false
			b.say("CRÍTICO! o blame mostrou onde doi.")
		}
		m.HP -= dmg
		b.lastDealt = dmg
		b.say("você depurou %s (-%d)", m.Name, dmg)
	case ActBlame:
		b.blamed = true
		b.say("git blame: %s. o próximo golpe é crítico.", blameLine(m))
	case ActRevert:
		heal := b.lastHit + revertBonus
		r.HP = min(r.MaxHP(), r.HP+heal)
		b.say("git revert: você recuperou %d de vida.", heal)
		b.lastHit = 0
	case ActForce:
		m.HP -= forceDamage
		r.HP -= forceRecoil
		b.lastDealt = forceDamage
		b.say("--force! %s levou %d e você levou %d.", m.Name, forceDamage, forceRecoil)
	case ActMerge:
		r.removeHere(m)
		r.Merged = true
		b.Done, b.Result = true, "git merge: as duas histórias viraram uma. a origem tá livre."
		r.say("você fez merge com HEAD@{1}.")
		return
	case ActStash:
		r.Stashes++
		r.removeHere(m)
		b.Done, b.Result = true, fmt.Sprintf("você guardou %s com git stash. ninguém morreu.", m.Name)
		r.say("%s foi pro stash.", m.Name)
		return
	}
	b.lastAction = a
	b.acted = true

	if r.HP <= 0 {
		r.die()
		return
	}
	// o boss sempre aguenta até o jogador ver que dá pra fazer merge
	if m.ID == mirrorID && m.HP <= 0 && b.Phase < 2 {
		m.HP = 1
	}
	if m.HP <= 0 {
		r.win(m)
		return
	}

	r.enemyAct(m)
	b.round++
	if !r.Dead {
		r.updatePhase()
		b.Intent = r.chooseIntent(m)
	}
}

func blameLine(m *Monster) string {
	switch {
	case m.Glitch:
		return "esse glitch nasceu de um paradoxo seu"
	case m.Warning:
		return "warning antigo, ninguém nunca resolveu"
	case m.ID == mirrorID:
		return "o autor desse commit é... você?"
	}
	return "bug introduzido em " + m.ID
}

func (r *Run) enemyAct(m *Monster) {
	b := r.battle
	hit := func(dmg int) {
		r.HP -= dmg
		b.lastHit = dmg
		b.say("%s te acertou (-%d)", m.Name, dmg)
	}

	switch b.Intent.Kind {
	case IntentAttack:
		hit(r.roll(m.Atk))
	case IntentHeavy:
		if m.ID == mirrorID {
			hit(r.roll(m.Atk) + 3) // o force push de ontem dói, mas não pode acabar com quem poupou todo mundo
		} else {
			hit(r.roll(m.Atk) * 2)
		}
	case IntentReplicate:
		heal := max(2, m.MaxHP/replicateFrac)
		m.HP = min(m.MaxHP, m.HP+heal)
		b.say("%s se replicou (+%d)", m.Name, heal)
	case IntentCorrupt:
		r.Foco = max(0, r.Foco-1)
		hit(1)
		b.say("o glitch corrompeu 1 de foco.")
	case IntentMimic:
		switch b.lastAction {
		case ActRevert:
			m.HP = min(m.MaxHP, m.HP+b.lastDealt)
			b.say("o reflexo também deu revert (+%d)", b.lastDealt)
		case ActBlame:
			b.say("o reflexo te encara de volta. ele sabe quem você e.")
		default:
			hit(max(1, b.lastDealt))
		}
	}
	if r.HP <= 0 {
		r.die()
	}
}

func (r *Run) die() {
	r.HP = 0
	r.Dead = true
	r.battle.say("Segmentation fault (core dumped).")
	r.say("Segmentation fault (core dumped). aperte r pra tentar de novo.")
}

func (r *Run) win(m *Monster) {
	b := r.battle
	r.Foco = min(r.MaxFoco(), r.Foco+1)
	paradox := r.CreatesParadox(m)
	r.kill(m)
	r.gainXP(m.MaxHP)
	b.Done = true
	switch {
	case m.ID == mirrorID:
		b.Result = "git reset --hard: HEAD@{1} se desfez. a origem tá livre."
	case paradox:
		b.Result = fmt.Sprintf("%s corrigido. PARADOXO: o futuro mudou.", m.Name)
	default:
		b.Result = fmt.Sprintf("%s corrigido. +1 foco, +%d xp.", m.Name, m.MaxHP)
	}
}

// EndBattle fecha a tela de batalha depois do resultado.
func (r *Run) EndBattle() {
	if r.battle != nil && (r.battle.Done || r.Dead) {
		r.battle = nil
	}
}

// tira o monstro do lugar atual sem matar (stash)
func (r *Run) removeHere(m *Monster) {
	if r.inside != nil {
		r.inside.monsters = remove(r.inside.monsters, m)
		return
	}
	r.monsters[r.Era] = remove(r.monsters[r.Era], m)
}
