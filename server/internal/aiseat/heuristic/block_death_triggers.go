package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_death_triggers.go is Config.BlockDeathTriggers (#6791): the life
// this combat's own deaths cost the bot through the attacking side's
// declared death triggers, counted before a block calls the combat
// survivable.
//
// In #6791's window Dn-9027 the bot was on 53 life with 44 power
// unblocked. Edgar Markov's first strike killed the Warrior chumping him,
// and Cordial Vampire ("whenever this creature or another creature dies,
// put a +1/+1 counter on each Vampire you control") put a counter on each
// unblocked Vampire before the regular damage: seven more damage. The
// count of what connects saw none of it.
//
// With the switch on, each creature that dies with the blocks as they
// stand fires each opposing row that sees that death, a `death_payoff`
// row or (#7692) one that `fires` on opponent_creature_dies, times one
// plus its controller's death_extra_triggers:
//
//   - a drain (LoseLifeEachOpponent, DamageEachOpponent: Zulaport
//     Cutthroat, Syr Konrad) takes its amount;
//   - a targeted drain (Blood Artist) takes its amount when the bot is
//     that seat's only live opponent, and is otherwise the controller's
//     pick, counted only when it kills (combatLifeGainDrains' rule);
//   - its LifeGain is a life-gain event, which fires that seat's
//     `fires: life_gain` drains (Marauding Blight-Priest, Vito);
//   - counters (TeamCounters, SourceCounters) from a death in the
//     first-strike step grow the attackers still to deal regular damage
//     (CR 510.3a, 510.4): each that connects deals that much more. A
//     death in the regular step comes too late to add damage.
//
// Config.BlockEarlyGrowth (#7477) reads the growth of the blocks already
// declared too, on the attackers themselves, so only what it has not
// added is counted here.
//
// That loss comes off the bot's life before the desperate test, and a
// block is priced by its whole effect: the damage it saves less the
// triggers its own deaths fire. A chump in front of a first striker that
// grows six unblocked Vampires saves less than one in front of anything
// else. The survivable-set search (blockset.go) reads the same loss, and
// the attackers' lifelink drains with it.
//
// A death_payoff row sees its controller's creatures die, or every
// creature. An opponent_creature_dies row sees only the creatures its
// controller doesn't control: Sangromancer's 3 life for each of the bot's
// chumps, and for a third seat's attacker the bot kills, never for an
// attacker of its own controller's.
//
// Not counted: a row that declares no purpose, and a sacrifice the
// attacker makes in response.

// deathTriggerRow is one opposing death_payoff or opponent_creature_dies
// row.
type deathTriggerRow struct {
	src                *protocol.CardView
	pp                 *protocol.PurposeView
	each, target, gain int
	mult               int
}

// deathTriggers is the opposing death rows and life-gain drains of a
// combat the bot is defending.
type deathTriggers struct {
	p    *Policy
	st   *state
	atks []*protocol.CardView
	rows []deathTriggerRow
	// gainEach and gainThatMuch are each seat's life_gain drains: the
	// life each event takes, and the "that much" rows.
	gainEach, gainThatMuch map[string]int
}

// newDeathTriggers reads the opposing death rows off the view. Nil with
// the switch off, when no such row is on the battlefield, or when the bot
// can't lose life.
func (p *Policy) newDeathTriggers(st *state) *deathTriggers {
	if !p.cfg.BlockDeathTriggers || st.view == nil || (st.myEval != nil && st.myEval.CantLoseLife) {
		return nil
	}
	times := st.eachLossOn(st.me, true) // #9573
	t := &deathTriggers{p: p, st: st, gainEach: map[string]int{}, gainThatMuch: map[string]int{}}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if st.atUs(c.AttackingTarget) {
			t.atks = append(t.atks, c)
		}
		if st.sameLife(c.Controller, st.me) || c.Unimplemented {
			continue
		}
		for j := range c.AbilityRows {
			r := &c.AbilityRows[j]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil {
				continue
			}
			if pp.Fires == "life_gain" {
				t.gainEach[c.Controller] += times * pp.LoseLifeEachOpponent
				if pp.LoseLifeThatMuch {
					t.gainThatMuch[c.Controller]++
				}
			}
			if !pp.DeathPayoff && pp.Fires != "opponent_creature_dies" {
				continue
			}
			row := deathTriggerRow{src: c, pp: pp, each: times * (pp.LoseLifeEachOpponent + pp.DamageEachOpponent), gain: pp.LifeGain}
			if e := entryAt(pp, 0); e != nil {
				row.target = e.LifeLoss + e.Damage
			}
			if row.each+row.target+row.gain+pp.TeamCounters+pp.SourceCounters > 0 {
				row.mult = 1 + st.seatDeathExtraTriggers(c.Controller)
				t.rows = append(t.rows, row)
			}
		}
	}
	if len(t.rows) == 0 || len(t.atks) == 0 {
		return nil
	}
	return t
}

// sees reports whether the row fires when d dies.
func (r *deathTriggerRow) sees(d *protocol.CardView) bool {
	if r.pp.Fires == "opponent_creature_dies" {
		return d.Controller != r.src.Controller
	}
	return (d.Controller == r.src.Controller || r.pp.DeathPayoffAnyCreature) &&
		(!r.pp.DeathPayoffOthersOnly || d.InstanceID != r.src.InstanceID)
}

// grows is the counters one firing of the row puts on attacker a.
func (r *deathTriggerRow) grows(a *protocol.CardView) int {
	if a.Controller != r.src.Controller || a.CantHaveCounters || !isCreature(a) {
		return 0
	}
	n := 0
	if r.pp.TeamCounters > 0 && (r.pp.TeamSubtype == "" || hasSubtypeWord(a, strings.ToLower(r.pp.TeamSubtype))) {
		n += r.pp.TeamCounters
	}
	if r.pp.SourceCounters > 0 && a.InstanceID == r.src.InstanceID {
		n += r.pp.SourceCounters
	}
	return n
}

// loss is the life the combat's deaths take from the bot with on(a) in
// front of each attacker a: sure whatever the opposing seats pick, and
// picked if they aim their targeted drains at the bot.
func (t *deathTriggers) loss(on func(a *protocol.CardView) []*protocol.CardView) (sure, picked int) {
	if t == nil {
		return 0, 0
	}
	// Who dies, and who already in the first-strike step.
	dead := map[string]bool{}
	var early, late []*protocol.CardView
	add := func(c *protocol.CardView, first bool) {
		if dead[c.InstanceID] {
			return
		}
		dead[c.InstanceID] = true
		if first {
			early = append(early, c)
		} else {
			late = append(late, c)
		}
	}
	for _, a := range t.atks {
		blockers := on(a)
		if len(blockers) == 0 {
			continue
		}
		for _, b := range t.st.losses(a, blockers) {
			add(b, firstStrikes(a))
		}
		if gangKills(a, blockers) {
			var first []*protocol.CardView
			for _, b := range blockers {
				if firstStrikes(b) {
					first = append(first, b)
				}
			}
			add(a, len(first) > 0 && gangKills(a, first))
		}
	}
	if len(early)+len(late) == 0 {
		return 0, 0
	}
	goneEarly := map[string]bool{}
	for _, d := range early {
		goneEarly[d.InstanceID] = true
	}
	growth := map[string]int{}
	for i := range t.rows {
		r := &t.rows[i]
		first, all := 0, 0
		for _, d := range early {
			if r.sees(d) {
				first++
			}
		}
		all = first
		// A source dead in the first step does not see the second's.
		if !goneEarly[r.src.InstanceID] {
			for _, d := range late {
				if r.sees(d) {
					all++
				}
			}
		}
		first *= r.mult
		all *= r.mult
		seat := r.src.Controller
		only := onlyOpponentIsMe(t.st, seat)
		sure += all * r.each
		aimed := all * r.target
		if r.gain > 0 {
			sure += all * t.gainEach[seat]
			aimed += all * r.gain * t.gainThatMuch[seat]
		}
		if only {
			sure += aimed
		} else {
			picked += aimed
		}
		if first == 0 {
			continue
		}
		for _, a := range t.atks {
			if n := r.grows(a); n > 0 && !goneEarly[a.InstanceID] {
				growth[a.InstanceID] += first * n
			}
		}
	}
	for _, a := range t.atks {
		n := growth[a.InstanceID]
		// Config.BlockEarlyGrowth has put the declared blocks' share of
		// these counters on the attacker already (block_early_growth.go).
		if was := t.st.ungrown[a.InstanceID]; was != nil {
			n -= a.Power - was.Power
		}
		if n <= 0 || (firstStrikes(a) && !hasKeyword(a, "double strike")) {
			continue
		}
		// One hit of the counters: a double striker's first has landed.
		blockers := on(a)
		if hasKeyword(a, "infect") || (len(blockers) > 0 && !hasKeyword(a, "trample")) {
			continue
		}
		grown := *a
		grown.Power += n
		sure += connects(&grown, blockers) - connects(a, blockers)
	}
	return sure, picked
}

// declared is the loss with the blocks already declared.
func (t *deathTriggers) declared() (sure, picked int) {
	if t == nil {
		return 0, 0
	}
	return t.loss(func(a *protocol.CardView) []*protocol.CardView { return blockersOn(t.st, a.InstanceID) })
}

// added is how much more the bot surely loses to the death triggers once
// gang is in front of atk: below zero when the block stops an attacker
// the triggers were growing.
func (t *deathTriggers) added(atk *protocol.CardView, gang []*protocol.CardView, base int) int {
	if t == nil {
		return 0
	}
	n, _ := t.loss(func(a *protocol.CardView) []*protocol.CardView {
		if a.InstanceID == atk.InstanceID {
			return gang
		}
		return blockersOn(t.st, a.InstanceID)
	})
	return n - base
}

// netOfDeaths is the life a block saves less what the deaths it adds
// cost. When finishing now kills the bot, a block that saves damage never
// nets nothing: dying to a trigger after the damage is no worse than
// dying to the damage (judged-121f1b29-1315-s0, at 3 facing three Goblins
// with Syr Konrad across the table).
func netOfDeaths(saved, cost int, lethalNow bool) int {
	if lethalNow && saved > 0 {
		return max(saved-cost, 1)
	}
	return saved - cost
}
