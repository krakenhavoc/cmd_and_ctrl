package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// extra_combat_cast.go is Config.PriceExtraCombatCasts (#8287): a spell
// that adds a combat phase is priced by the attacks that combat adds.
//
// purposeSet never read a cast's declared extra_combat, so Resurgence and
// Overpowering Attack sat at the instant/sorcery proxy or SpellFloor
// (+1.20) whatever the board: beside a vanilla 4/4 (+4.02) the bot cast
// the 4/4 with three 4/4s ready and an opponent on 24, where Resurgence's
// two vigilant swings were lethal.
//
// What the combat adds depends on who can attack in it, which the card
// declares (Purpose.ExtraCombatAttackers):
//
//   - "attacked": the creatures that attacked this turn, untapped by the
//     spell (Overpowering Attack, Fury of the Horde, Own the Day, Waves of
//     Aggression). Before the turn's first combat nothing has attacked, so
//     it is worth nothing and waits for the postcombat main: cast first,
//     the creatures that attack in the added combat are tapped for the
//     turn's own. After combat each one that attacked is one attack more.
//   - "vigilant": the bot's untapped creatures, given vigilance
//     (Resurgence). Each one that can attack gets one attack more: before
//     combat it attacks in both, after combat it was home.
//   - "untapped": every creature the bot controls that can attack, which
//     the effect untaps (#8300: Aggravated Assault's row, priced under
//     Config.PriceExtraCombatRows through extraCombatRowValue). Worth
//     nothing before combat, as "attacked" is; after it, each one is one
//     attack more, whether it attacked or stayed home.
//   - "each_combat": the creatures that attacked this turn are untapped at
//     the beginning of each combat this turn, and the bot's untapped ones
//     can attack too (#8300: Full Throttle's two added combats). Before
//     combat each one that can attack swings in every added combat and in
//     the turn's own; after it, each one that attacked or stayed home
//     swings in every added combat. Priced under
//     Config.PriceEachCombatUntaps; off, the cast keeps the proxy.
//   - "one_target": the bot's untapped creatures and the one creature the
//     cast untaps (#8300: Seize the Day). Worth nothing before combat;
//     after it, the creatures that stayed home and the target swing.
//     Priced under Config.PriceOneTargetUntaps
//     (extra_combat_one_target.go).
//
// An attack is priced as the attack planner prices it (attackValue, the
// attacker untapped), at whichever opponent the added attacks are worth
// most against, with LethalBonus when the power that gets past that
// seat's untapped blockers reaches its life only because of the added
// swings (before combat the turn's own swing comes first). The added
// phases come only from a main phase of the bot's own turn, so anywhere
// else the combat is worth nothing. Off (BaselineConfig), the cast keeps
// the proxy.

// extraCombatCastValue is what ps's added combat phases are worth now, and
// whether the card declares who attacks in them.
func (p *Policy) extraCombatCastValue(st *state, ps purposeSet) (float64, bool) {
	if !p.cfg.PriceExtraCombatCasts {
		return 0, false
	}
	return p.extraCombatValue(st, ps)
}

// extraCombatValue is extraCombatCastValue and extraCombatRowValue without
// their switches.
func (p *Policy) extraCombatValue(st *state, ps purposeSet) (float64, bool) {
	if ps.extraCombat <= 0 || ps.extraCombatAttackers == "" {
		return 0, false
	}
	if !st.myTurn || (st.step != "precombat_main" && st.step != "postcombat_main") {
		return 0, true
	}
	var attackers []*protocol.CardView
	switch ps.extraCombatAttackers {
	case extraCombatAttacked:
		attacked := st.attackedThisTurn()
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if attacked[c.InstanceID] && c.Controller == st.me && isCreature(c) && !hasKeyword(c, "defender") && combatPower(c) > 0 {
				attackers = append(attackers, readied(c))
			}
		}
	case extraCombatUntapped:
		// #8300: before combat the added combat only comes first, and
		// the creatures that attack in it are tapped for the turn's own.
		if st.step == "precombat_main" {
			return 0, true
		}
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller == st.me && isCreature(c) && (!c.SummoningSick || hasKeyword(c, "haste")) &&
				!hasKeyword(c, "defender") && combatPower(c) > 0 {
				attackers = append(attackers, readied(c))
			}
		}
	case extraCombatEachCombat:
		// #8300: off, the declaration is read nowhere, as before.
		if !p.cfg.PriceEachCombatUntaps {
			return 0, false
		}
		attacked := st.attackedThisTurn()
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller == st.me && isCreature(c) && (!c.Tapped || attacked[c.InstanceID]) &&
				(!c.SummoningSick || hasKeyword(c, "haste")) && !hasKeyword(c, "defender") && combatPower(c) > 0 {
				attackers = append(attackers, readied(c))
			}
		}
	case extraCombatOneTarget:
		// #8300: off, the declaration is read nowhere, as before.
		if !p.cfg.PriceOneTargetUntaps {
			return 0, false
		}
		attackers = st.oneTargetAttackers(ps.untapTarget)
		if attackers == nil {
			return 0, true
		}
	case extraCombatVigilant:
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller == st.me && isCreature(c) && !c.Tapped && (!c.SummoningSick || hasKeyword(c, "haste")) &&
				!hasKeyword(c, "defender") && combatPower(c) > 0 {
				attackers = append(attackers, readied(c))
			}
		}
	}
	if len(attackers) == 0 {
		return 0, true
	}
	// The precombat main is followed by the turn's own combat.
	return p.extraCombatAttacks(st, attackers, ps.extraCombat, st.step == "precombat_main"), true
}

// extraCombatAttacks is what extra added combats with attackers, readied,
// are worth at the opponent they are worth most against. combatAhead says
// the turn's own combat still deals its damage first, so a kill it makes
// alone is not the added combats'.
func (p *Policy) extraCombatAttacks(st *state, attackers []*protocol.CardView, extra int, combatAhead bool) float64 {
	best := 0.0
	for _, o := range st.opps {
		if o.Eliminated || o.NoDamage {
			continue
		}
		var v float64
		for _, a := range attackers {
			if av, _ := p.attackValue(st, a, o, 0, 0); av > 0 {
				v += av
			}
		}
		v *= float64(extra)
		// The kill is the added combat's only when the turn's own combat
		// still to come doesn't make it: before combat the vigilant team
		// swings once without the spell.
		through := unblockedPower(st, o.ID, attackers, defenderBlockers(st, o.ID))
		swings := extra
		if combatAhead {
			if through >= o.Life {
				swings = 0
			} else {
				swings++
			}
		}
		if swings > 0 && through*swings >= o.Life {
			v += p.cfg.LethalBonus
		}
		best = max(best, v)
	}
	return best
}

// The declared values of Purpose.ExtraCombatAttackers.
const (
	extraCombatAttacked = "attacked"
	extraCombatVigilant = "vigilant"
	extraCombatUntapped = "untapped"
	// #8300: Full Throttle.
	extraCombatEachCombat = "each_combat"
	// #8300: Seize the Day.
	extraCombatOneTarget = "one_target"
	// #8300: Karlach, Fury of Avernus (attack_untap_trigger.go).
	extraCombatAttacking = "attacking"
)

// readied is c untapped and attacking nobody: how it stands as an added
// combat begins.
func readied(c *protocol.CardView) *protocol.CardView {
	cp := *c
	cp.Tapped = false
	cp.AttackingTarget = ""
	cp.BlockingTarget = ""
	return &cp
}

// attackedThisTurn is the creatures the log shows declared as attackers
// this turn. The log is the view's recent tail, so an attack that has left
// it is not counted.
func (st *state) attackedThisTurn() map[string]bool {
	out := map[string]bool{}
	turn := st.view.Turn.Seq
	for i := len(st.view.Log) - 1; i >= 0; i-- {
		e := &st.view.Log[i]
		if e.Turn != 0 && e.Turn < turn {
			break
		}
		if e.Turn == turn && e.Kind == protocol.LogAttack && e.CardID != "" {
			out[e.CardID] = true
		}
	}
	return out
}

// extraCombatRowValue is extraCombatCastValue for an activated row
// (#8300, Config.PriceExtraCombatRows): Aggravated Assault's
// "{3}{R}{R}: Untap all creatures you control. After this main phase,
// there is an additional combat phase". ok is false with the switch off
// or when the row declares no added combat with its attackers.
func (p *Policy) extraCombatRowValue(st *state, ps purposeSet) (float64, bool) {
	if !p.cfg.PriceExtraCombatRows {
		return 0, false
	}
	return p.extraCombatValue(st, ps)
}

// extraCombatRow reports whether row declares an added combat and who
// attacks in it (#8300).
func extraCombatRow(row *protocol.ActivatedAbilityView) bool {
	return row != nil && row.Purpose != nil && row.Purpose.ExtraCombat > 0 && row.Purpose.ExtraCombatAttackers != ""
}
