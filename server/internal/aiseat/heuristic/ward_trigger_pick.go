package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// ward_trigger_pick.go is #10224 (data175): a trigger of the bot's that
// picks an opposing permanent with a life ward agrees with the confirm
// that ward then asks. #10223 (ward_activate.go) is the activation half
// and Config.CastReadsWardAnswer (ward_agrees.go) the cast's.
//
// In seed 17510203 (round 10) heuristic1, on 27 life, aimed Summon:
// Ixion's chapter I ("exile target creature an opponent controls until
// this Saga leaves the battlefield") at Valgavoth, Harrower of Souls
// ("Ward—Pay 2 life"), then declined the 2 life at -4.14 against the
// decline's 0.5, and the ward countered the exile of the opposing
// commander. Junk Winder's tap (seed 17511306) and Vengeful Ancestor's
// goad (seed 17511309) were aimed at Valgavoth and refused the same way:
// PriceUnpaidWard (ward_targets.go) drops only a ward the bot can't pay.
//
// Two changes, under the switches that already price these:
//
//   - WardPaysForRemoval's confirm (ward_own_removal.go) and
//     WardPaysToSurvive's (ward_survive.go) read a triggered or activated
//     item by its own row as well as by its card: a row that declares
//     `remove` or exiles its target until its source leaves
//     (ExilesUntilLeaves) is the bot's removal, and the life is paid for
//     what the removal does. The Saga's card declares nothing.
//   - With CastReadsWardAnswer, a trigger's pick of a permanent whose
//     ward's life the confirm would decline is no pick, as PriceUnpaidWard
//     prices a ward the bot can't pay, so another target is taken when one
//     is legal. The confirm's price is the cast's (castWardDeclined): the
//     life at the attack coming, or the pick's worth when the trigger's row
//     removes it.

// rowRemoves reports whether a stack item's row declares removal or exiles
// its target until its source leaves.
func rowRemoves(pp *protocol.PurposeView) bool {
	return pp != nil && (pp.Declares("remove") || pp.ExilesUntilLeaves)
}

// dropDeclinedLifeWard is targets without the opposing permanents whose
// ward's life the bot would decline to pay once the trigger asking ch is
// on the stack.
func (p *Policy) dropDeclinedLifeWard(st *state, ch *protocol.PendingChoiceView, targets []targetRef) []targetRef {
	if !p.cfg.CastReadsWardAnswer || st.myEval == nil || st.myEval.CantLoseLife || ch == nil || len(targets) == 0 {
		return targets
	}
	removes := -1
	var out []targetRef
	for _, t := range targets {
		if t.Kind != "player" {
			if c := st.bf[t.ID]; c != nil && st.wardLife(c) > 0 {
				if removes < 0 {
					removes = 0
					if p.cfg.WardPaysForRemoval && st.pickRowRemoves(ch) {
						removes = 1
					}
				}
				if p.lifeWardDeclined(st, c, removes == 1) {
					continue
				}
			}
		}
		out = append(out, t)
	}
	return out
}

// lifeWardDeclined reports whether the bot's confirm declines the life c's
// ward asks, for an item that removes c when removes is set.
func (p *Policy) lifeWardDeclined(st *state, c *protocol.CardView, removes bool) bool {
	n := st.wardLife(c)
	if n <= 0 {
		return false
	}
	life := st.myEval.Life
	if life-n < p.cfg.LifeFloor {
		return true
	}
	accept := 1 + p.cfg.LifePayoff*float64(n) - st.w.LifeCostValue(life, n)
	if removes {
		accept += max(p.wardedPickValue(st, c.InstanceID), 0)
	} else {
		accept += p.confirmLifeAttack(st, n)
	}
	return accept <= wardDecline
}

// pickRowRemoves reports whether the triggered row prompt ch picks for
// removes its pick: the row the prompt's key names, or else the source's
// only targeting trigger.
func (st *state) pickRowRemoves(ch *protocol.PendingChoiceView) bool {
	src := st.bf[ch.Source]
	if src == nil {
		src = st.stack[ch.Source]
	}
	if src == nil {
		src = st.graveyard[ch.Source]
	}
	if src == nil {
		return false
	}
	var only *protocol.AbilityRowView
	n := 0
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind != "triggered" {
			continue
		}
		if keyNamesRow(ch.SharedTargetKey, r.Label) {
			return rowRemoves(r.Purpose)
		}
		if containsLowered(r.Label, "target") {
			only = r
			n++
		}
	}
	return n == 1 && rowRemoves(only.Purpose)
}
