package run

import "fmt"

const (
	startFoco     = 2 // o foco é da luta: toda luta começa com isso, e não volta andando no mapa
	blameFoco     = 1
	revertFoco    = 2  // o que o revert devolve quando desfaz um golpe especial
	stashBelow    = 50 // % de vida do bug pra caber no stash (igual o merge do boss)
	heavyMult     = 3
	maxBattleLog  = 5
	forceDamage   = 10
	forceRecoil   = 2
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
	ActPop   // só na subida: solta um bug guardado
)

type ActionInfo struct {
	Action  Action
	Name    string
	Desc    string
	Cost    int
	Enabled bool
	Why     string // por que não dá pra usar agora
}

type IntentKind int

const (
	IntentAttack IntentKind = iota
	IntentHeavy
	IntentReplicate
	IntentCorrupt
	IntentMimic
	IntentTheirs // o conflito puxando pro outro lado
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
	Lost   bool   // caiu na subida e o ORIG puxou de volta
	Result string // o que aparece no fim
	Phase  int    // fase do boss: 0, 1 (perto da metade da vida), 2 (dá pra fazer merge)

	blamed     bool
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
	r.Foco = startFoco
	if r.Trait() == TraitTests {
		r.Foco = testsFoco // os testes avisaram antes
	}
	switch {
	case m.ID == mirrorID:
		r.battle.say("HEAD@{1}, você de ontem à noite, bloqueia a origem.")
	case m.Conflict:
		r.battle.say("<<<<<<< o que você lembra não bate com o que ele lembra >>>>>>>")
	case m.Hole:
		r.battle.say("o %s ainda tá aberto.", m.Name)
	case m.Stray:
		r.battle.say("um glitch te achou dormindo.")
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
	{ActDebug, "depurar", "ataque normal", 0, true, ""},
	{ActBlame, "git blame", "+1 foco, e o próximo depurar é crítico", 0, true, ""},
	{ActRevert, "git revert", "desfaz o que ele fizer agora. golpe especial devolve 2 de foco", 1, true, ""},
	{ActForce, "--force", fmt.Sprintf("%d de dano, mas te machuca %d", forceDamage, forceRecoil), 1, true, ""},
	{ActStash, "git stash", "guarda o bug sem matar (só com ele na metade da vida)", 3, true, ""},
}

// Actions é o menu de batalha, com o que dá pra usar agora.
func (r *Run) Actions() []ActionInfo {
	out := make([]ActionInfo, len(actionTable))
	copy(out, actionTable)
	for i := range out {
		if r.Foco < out[i].Cost {
			out[i].Enabled = false
			out[i].Why = fmt.Sprintf("falta foco: custa %d e você tem %d. o git blame dá foco.", out[i].Cost, r.Foco)
		}
		if out[i].Action == ActStash && r.battle != nil && r.battle.Enemy.ID == mirrorID {
			out[i].Enabled = false
			out[i].Why = "não dá pra guardar o próprio reflexo."
			continue
		}
		if out[i].Action == ActStash && r.battle != nil && !r.battle.Enemy.weak() {
			out[i].Enabled = false
			out[i].Why = "ele ainda tá forte demais: só cabe no stash com metade da vida ou menos."
		}
	}
	if r.Returning {
		for i := range out {
			if out[i].Action == ActStash {
				out[i] = r.popAction()
			}
		}
	}
	if b := r.battle; b != nil && b.Enemy.ID == mirrorID && b.Phase >= 2 {
		out = append(out, ActionInfo{ActMerge, "git merge", "junta a história dele com a sua, sem apagar ninguém", 0, true, ""})
	}
	return out
}

// sparable são os bugs de arquivo, os que faz sentido poupar
func (m *Monster) sparable() bool { return !m.Glitch && !m.Warning && m.ID != mirrorID }

// weak diz se o bug já apanhou o bastante pra caber no stash.
func (m *Monster) weak() bool { return m.HP*100 <= m.MaxHP*stashBelow }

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
		b.say("HEAD@{1} abaixou a guarda.")
	case pct <= halfBelow && b.Phase < 1:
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
	if m.Conflict {
		return r.conflictIntent()
	}
	roll := r.rng.IntN(100)
	switch {
	case m.Glitch:
		if m.Hole && roll >= 70 {
			return Intent{IntentHeavy, "prepara um ATAQUE FORTE"}
		}
		if roll < 40 {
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
	wasWeak := m.weak()

	switch a {
	case ActDebug:
		dmg := r.roll(r.atk())
		crit := b.blamed
		if crit {
			dmg *= 2
			b.blamed = false
		}
		if b.blocked() {
			dmg = (dmg + 1) / 2
		}
		m.HP -= dmg
		b.lastDealt = dmg
		// uma mensagem só: a tela mostra duas linhas, e o crítico não pode ficar de fora
		switch {
		case m.HP <= 0 && !wasWeak && m.sparable():
			b.say("%s tá por um fio (-%d). apagar ou guardar?", m.Name, dmg)
		case b.blocked():
			b.say("isso ele lembra diferente: só metade pegou (-%d)", dmg)
		case crit:
			b.say("CRÍTICO! o blame mostrou onde dói: %s levou %d", m.Name, dmg)
		default:
			b.say("você depurou %s (-%d)", m.Name, dmg)
		}
	case ActBlame:
		b.blamed = true
		r.Foco = min(r.MaxFoco(), r.Foco+blameFoco)
		b.say("git blame: %s. o próximo golpe é crítico.", blameLine(m))
	case ActRevert:
		b.say("git revert no próximo commit de %s.", m.Name)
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
	case ActPop:
		n := len(r.stashed) - 1
		who := r.stashed[n]
		r.stashed = r.stashed[:n]
		m.HP -= popDamage
		b.lastDealt = popDamage
		b.say("%s lembrou de quem poupou ele: %s levou %d", who, m.Name, popDamage)
	case ActStash:
		r.Stashes++
		r.stashed = append(r.stashed, m.Name)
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
	// o depurar nunca pula a metade da vida: sempre sobra a escolha entre apagar e guardar. o --force não pergunta
	if a == ActDebug && m.HP <= 0 && !wasWeak && m.sparable() {
		m.HP = 1
	}
	if m.HP <= 0 {
		r.win(m)
		return
	}

	r.enemyAct(m)
	b.round++
	if !r.Dead && !b.Done {
		r.updatePhase()
		b.Intent = r.chooseIntent(m)
	}
}

func blameLine(m *Monster) string {
	switch {
	case m.Conflict:
		return "os dois lados são de vocês"
	case m.Stray:
		return "esse veio atrás do seu ronco"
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
		b.say("%s te acertou (-%d)", m.Name, dmg)
	}

	if b.lastAction == ActRevert && b.Intent.Kind != IntentMimic {
		if b.Intent.Kind == IntentAttack {
			b.say("o ataque de %s foi revertido.", m.Name)
			return
		}
		r.Foco = min(r.MaxFoco(), r.Foco+revertFoco)
		b.say("revert em cheio! nada aconteceu e você ganhou %d de foco.", revertFoco)
		return
	}

	switch b.Intent.Kind {
	case IntentAttack:
		hit(r.roll(m.Atk))
	case IntentHeavy:
		if m.ID == mirrorID {
			hit(r.roll(m.Atk) + 3) // o force push de ontem dói, mas não pode acabar com quem poupou todo mundo
		} else {
			hit(r.roll(m.Atk) * heavyMult)
		}
	case IntentTheirs:
		hit(r.roll(m.Atk) * conflictHeavy)
	case IntentReplicate:
		heal := max(2, m.MaxHP/replicateFrac)
		m.HP = min(m.MaxHP, m.HP+heal)
		b.say("%s se replicou (+%d)", m.Name, heal)
	case IntentCorrupt:
		r.Foco = max(0, r.Foco-1)
		r.HP--
		b.say("o glitch te acertou (-1) e corrompeu 1 de foco.")
	case IntentMimic:
		switch b.lastAction {
		case ActRevert:
			m.HP = min(m.MaxHP, m.HP+b.lastDealt)
			b.say("o reflexo também deu revert (+%d)", b.lastDealt)
		case ActBlame:
			b.say("o reflexo te encara de volta. ele sabe quem você é.")
		default:
			hit(max(1, b.lastDealt))
		}
	}
	if r.HP <= 0 {
		r.die()
	}
}

func (r *Run) die() {
	if r.Returning {
		r.pullBack(r.battle.Enemy)
		return
	}
	r.HP = 0
	r.Dead = true
	r.battle.say("Segmentation fault (core dumped).")
	r.say("Segmentation fault (core dumped). aperte r pra tentar de novo.")
}

func (r *Run) win(m *Monster) {
	b := r.battle
	paradox := r.CreatesParadox(m)
	r.kill(m)
	xp := m.MaxHP * 2 / 3
	if r.Trait() == TraitGiant {
		xp = m.MaxHP
	}
	if m.Stray {
		xp = 0 // senão cochilar virava jeito de subir de nível
	}
	r.gainXP(xp)
	b.Done = true
	switch {
	case m.Conflict:
		b.Result = "git add: conflito resolvido."
	case m.Hole:
		b.Result = fmt.Sprintf("git commit: o %s fechou.", m.Name)
	case m.ID == mirrorID:
		b.Result = "git reset --hard: HEAD@{1} se desfez. a origem tá livre."
	case m.Stray:
		b.Result = m.Name + " se desfez. nada de xp por isso."
	case paradox:
		b.Result = fmt.Sprintf("%s corrigido. PARADOXO: o futuro mudou.", m.Name)
	default:
		b.Result = fmt.Sprintf("%s corrigido. +%d xp.", m.Name, xp)
	}
}

// EndBattle fecha a tela de batalha depois do resultado.
func (r *Run) EndBattle() {
	if r.battle != nil && (r.battle.Done || r.Dead) {
		boss := r.battle.Enemy.Boss()
		r.battle = nil
		if boss && !r.Dead {
			// a luta é do lado da origem: resolveu, você já tá nela
			r.World.Player = r.Origin
			r.arrive()
			return
		}
		r.checkHome()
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
