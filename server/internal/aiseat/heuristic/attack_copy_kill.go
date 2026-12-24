package heuristic

import (
	"fmt"
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_copy_kill.go is Config.AttackCopyKill (#7381): a creature whose
// attack trigger makes a token copy attacks when the copy's entry kills an
// opponent.
//
// In judged-64736e7c-1923-s1 (#3615 judged42) the bot had Satya, Aetherflux
// Genius ready and a tapped Pyrogoyf 6/7, with heuristic0 on 3 life behind
// five untapped blockers. It sent a 6/6 token at heuristic2 and left Satya
// home, because no combat damage of hers got through anywhere. But her
// attack trigger copies the Pyrogoyf, and each Pyrogoyf deals the copy's
// power to any target as it enters: 6 at the seat on 3, before blocks.
//
// The catalog declares both halves: Satya's row says which creatures it
// copies (Purpose.CopiesCreature), and Pyrogoyf's which entering creatures
// deal their power to any target (Purpose.EntryPowerDamage; Terror of the
// Peaks and Warstorm Surge declare it too). The kill is claimed only when
// ONE firing covers the seat's life, so it does not rest on aiming two
// triggers together. A legendary creature is no candidate (the legend rule,
// CR 704.5j, and the pick in copy_pick.go passes it over), and the copy's
// power is read without counters, which it does not copy (CR 707.2).
//
// The attack goes at the dying seat when it can: the trigger resolves in
// the declare attackers step, so that seat is gone before it could block.
// A seat the combat already kills is left to the all-in.

// copyKillAttack is the attack whose trigger's token copy kills an
// opponent as it enters, if there is one.
func (p *Policy) copyKillAttack(st *state, moves []legal.Move, push, secured map[string]bool) (aiseat.Decision, bool) {
	if !p.cfg.AttackCopyKill {
		return aiseat.Decision{}, false
	}
	best, bestDying, bestTax := -1, false, 0
	reason := ""
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk := st.bf[ap.Attacker]
		if atk == nil || st.evals[ap.Target] == nil {
			continue
		}
		copied, hit := st.copyEntryHit(atk)
		if copied == nil {
			continue
		}
		// The seats that hit kills, and whether this attack is at one.
		kills, dying := false, false
		for _, o := range st.opps {
			if o.Eliminated || o.Life <= 0 || o.Life > hit || o.CantLoseLife || o.NoDamage || push[o.ID] || secured[o.ID] ||
				!st.canTargetSeat(o.ID) {
				continue
			}
			kills = true
			dying = dying || o.ID == ap.Target
		}
		if !kills {
			continue
		}
		tax := attackTaxValue(moves[i])
		if best < 0 || dying && !bestDying || dying == bestDying && tax < bestTax {
			best, bestDying, bestTax = i, dying, tax
			reason = fmt.Sprintf("attack: the copy of %s it makes deals %d for the kill", copied.Name, hit)
		}
	}
	if best < 0 {
		return aiseat.Decision{}, false
	}
	return aiseat.Decision{Index: best, Reason: reason}, true
}

// canTargetSeat reports whether the bot can target the player: an opponent
// with hexproof or shroud (Leyline of Sanctity) can't be (CR 702.11c,
// 702.18a).
func (st *state) canTargetSeat(id string) bool {
	for i := range st.view.Seats {
		if s := &st.view.Seats[i]; s.ID == id {
			return !slices.Contains(s.Keywords, "hexproof") && !slices.Contains(s.Keywords, "shroud")
		}
	}
	return false
}

// copyEntryHit is the most damage one firing deals to any target when the
// token copy atk's attack trigger makes enters, and the creature copied.
// Nil when atk makes no copy, or no copy of it deals anything.
func (st *state) copyEntryHit(atk *protocol.CardView) (*protocol.CardView, int) {
	if atk.Unimplemented {
		return nil, 0
	}
	var best *protocol.CardView
	hit := 0
	for ri := range atk.AbilityRows {
		r := &atk.AbilityRows[ri]
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "self_attacks" || r.Purpose.CopiesCreature == nil {
			continue
		}
		cc := r.Purpose.CopiesCreature
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != st.me || c.InstanceID == atk.InstanceID || !isCreature(c) || isLegendaryLine(c.TypeLine) ||
				cc.Nontoken && c.IsToken || cc.Subtype != "" && !hasSubtypeWord(c, cc.Subtype) {
				continue
			}
			body := copyBody(c)
			if body.Power > hit && body.Toughness > 0 && st.entryDealsPower(c) {
				best, hit = c, body.Power
			}
		}
	}
	return best, hit
}

// entryDealsPower reports whether a token copy of c entering under the
// bot's control fires a row that deals its power to any target: one of a
// permanent the bot controls, or the copy's own.
func (st *state) entryDealsPower(c *protocol.CardView) bool {
	for i := range st.view.Battlefield.Cards {
		src := &st.view.Battlefield.Cards[i]
		if src.Controller != st.me || src.Unimplemented {
			continue
		}
		for ri := range src.AbilityRows {
			r := &src.AbilityRows[ri]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.EntryPowerDamage == nil {
				continue
			}
			e := r.Purpose.EntryPowerDamage
			// The copy has c's rows, and is its own source.
			if src.InstanceID == c.InstanceID && !e.Others {
				return true
			}
			if e.Subtype == "" || hasSubtypeWord(c, e.Subtype) {
				return true
			}
		}
	}
	return false
}
