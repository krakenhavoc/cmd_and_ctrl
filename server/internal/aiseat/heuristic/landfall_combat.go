package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_combat.go is Config.LandfallCombatPayoffFirst (#8300): a
// landfall row that adds a combat phase is a landfall payoff the bot casts
// before its land drop.
//
// Moraug, Fury of Akoum's "Landfall — Whenever a land you control enters,
// if it's your main phase, there's an additional combat phase after this
// phase. At the beginning of that combat, untap all creatures you
// control" declared no landfall_payoff, so landfallPayoffFirst did not
// count it. In judged117's seed 11710103, round 9, the jund-landfall seat
// had ten lands up and Moraug castable, played two Forests from its
// graveyard first (+8.02 each) and cast Moraug after (+9.73): both lands'
// combats were lost.
//
// The row now declares ExtraCombat 1 with every creature untapped as that
// combat begins (ExtraCombatUntapped), and the server marks it as a
// landfall row (ability_rows[i].landfall). With the switch on,
// paysOnLandfall and landfallFiresFor read such a row as a payoff that
// costs nothing and fires for any land, so the cast goes first under
// landfallPayoffFirst's usual guards (the turn's biggest other cast still
// paid for). The land drop itself is priced as before: a land is already
// played before any cast, and the combat changes nothing about that.
// Off, the row is no payoff, as before.

// landfallCombatRow reports whether r is a landfall row that adds a combat
// phase and declares who attacks in it, read under
// Config.LandfallCombatPayoffFirst.
func landfallCombatRow(cfg Config, r *protocol.AbilityRowView) bool {
	return cfg.LandfallCombatPayoffFirst && r.Kind == "triggered" && r.Landfall && r.Purpose != nil &&
		r.Purpose.ExtraCombat > 0 && r.Purpose.ExtraCombatAttackers != ""
}

// landfallCombatHoldsLand is Config.LandfallCombatHoldsLand (#8300): with
// a landfall row that adds a combat on the bot's board (Moraug), the land
// drop waits for the postcombat main phase.
//
// A land played in the precombat main adds a combat before the turn's own,
// and its untap is at that combat's beginning: the team attacks in it and
// is then tapped for the turn's own combat, so the first such land adds no
// attack (each one more adds one). Played after combat, the land adds a
// combat with every creature untapped, one attack more for each creature
// that can swing. In the branch's replay of judged117's seed 11710103 the
// jund-landfall seat cast Moraug and then played Command Tower and a
// Forest from its graveyard in the precombat main, two combats where the
// postcombat main gives three.
//
// With the switch on, in the bot's own precombat main with an empty stack,
// when the decision plays a land, the bot controls such a row, and the
// added combat's attacks (extraCombatAttacks over the creatures that can
// attack, readied) clear the pass threshold, the decision becomes the best
// other move above the threshold, or the pass to combat. A cast with X
// keeps the land first, since X would count it. The land is played in the
// postcombat main as before.
func (p *Policy) landfallCombatHoldsLand(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LandfallCombatPayoffFirst || !p.cfg.LandfallCombatHoldsLand || !st.sorcerySpeed || !st.myTurn ||
		st.step != "precombat_main" || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindLand ||
		len(st.generalVals) != len(moves) || st.view == nil || !st.controlsLandfallCombat(p.cfg) {
		return d, false
	}
	attackers := st.landfallCombatAttackers()
	if len(attackers) == 0 {
		return d, false
	}
	worth := p.extraCombatAttacks(st, attackers, 1, false)
	if worth <= p.cfg.PassThreshold {
		return d, false
	}
	best, bestVal, pass := -1, p.cfg.PassThreshold, -1
	for i := range moves {
		switch moves[i].Kind {
		case legal.KindPass:
			if pass < 0 {
				pass = i
			}
		case legal.KindLand:
		default:
			if st.generalVals[i] > bestVal {
				best, bestVal = i, st.generalVals[i]
			}
		}
	}
	if best >= 0 {
		if moves[best].Kind == legal.KindCast && decode[castParams](moves[best].Params).XValue > 0 {
			return d, false
		}
		return aiseat.Decision{Index: best, Reason: fmt.Sprintf("land drop waits for the postcombat combat (+%.2f): %s (+%.2f)", worth, moves[best].Label, bestVal)}, true
	}
	if pass < 0 {
		return d, false
	}
	return aiseat.Decision{Index: pass, Reason: fmt.Sprintf("land drop waits for the postcombat combat (+%.2f)", worth)}, true
}

// landfallCombatAttackers is the bot's creatures that can attack in a
// combat whose beginning untaps them all, readied.
func (st *state) landfallCombatAttackers() []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) && (!c.SummoningSick || hasKeyword(c, "haste")) &&
			!hasKeyword(c, "defender") && combatPower(c) > 0 {
			out = append(out, readied(c))
		}
	}
	return out
}

// landfallCombatValue is Config.LandfallCombatPricesLands (#8300): what n
// lands the bot puts onto the battlefield now add through its landfall
// rows that add a combat (landfallValue, so Lord Windgrace's -3, Harrow
// and a fetch read it). Only in a main phase of its own turn, which the
// row's "if it's your main phase" asks: in the postcombat main each land
// adds a combat with the team untapped; in the precombat main the first
// adds no attack (the team is tapped for the turn's own combat after
// it), so n lands add n-1. Each row counts each land, times the
// landfall doublers (landfallTriggers).
func (p *Policy) landfallCombatValue(st *state, n int) float64 {
	if !p.cfg.LandfallCombatPayoffFirst || !p.cfg.LandfallCombatPricesLands || n <= 0 || st.view == nil || !st.myTurn ||
		(st.step != "precombat_main" && st.step != "postcombat_main") {
		return 0
	}
	rows := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.FaceDown {
			continue
		}
		for j := range c.AbilityRows {
			if landfallCombatRow(p.cfg, &c.AbilityRows[j]) {
				rows++
			}
		}
	}
	adds := n * rows * st.landfallTriggers(p.cfg)
	if st.step == "precombat_main" {
		adds--
	}
	if adds <= 0 {
		return 0
	}
	attackers := st.landfallCombatAttackers()
	if len(attackers) == 0 {
		return 0
	}
	return p.extraCombatAttacks(st, attackers, adds, false)
}

// controlsLandfallCombat reports whether a permanent the bot controls has
// a landfall row that adds a combat (landfallCombatRow).
func (st *state) controlsLandfallCombat(cfg Config) bool {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.FaceDown {
			continue
		}
		for j := range c.AbilityRows {
			if landfallCombatRow(cfg, &c.AbilityRows[j]) {
				return true
			}
		}
	}
	return false
}
