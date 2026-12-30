package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// burn_pair_kill.go is #10217's extension of Config.ReleaseMarkedKills
// (#6771, marked_damage.go): in the bot's own main phase, two damage
// spells that kill an opposing creature together, where neither kills it
// alone, are cast at it.
//
// Each cast is priced by itself (damageCardValue, target_purpose.go), so
// a burn spell at a creature it can't kill is chip damage, a fraction of
// the creature's worth. In judged147's Oathbreaker game 14710803 (round 5,
// seq 178) heuristic1 had 4 untapped lands, Wild Slash (2 damage) and
// Incinerate (3) in hand and its signature Lightning Bolt (3) in the
// command zone, across from a fresh Kalonian Hydra 4/4. Bolt at the Hydra
// was priced +1.30 and Wild Slash -1.20, so the bot cast Hellrider
// (+4.00). The Hydra attacked as an 8/8 that turn and as a 16/16 trampler
// the next, and the seat died with both burn spells in hand.
//
// Once the first spell resolves, its damage is marked on the creature
// (CR 120.3e, 120.6), the second spell's pick is priced as the kill, and
// ReleaseMarkedKills casts it now rather than holding it (marked damage
// leaves in the cleanup step, CR 514.2). So only the first cast needs a
// reason, and this file gives it. With the switch on, when the decision
// d in the bot's own main phase with an empty stack is a cast or an
// activation, the first cast of the best pair is taken in its place when
//   - the bot is in a duel: the creature's controller is its only
//     opponent left. At a table of several, two cards for one creature
//     are two cards fewer against the others, and judged-ab63eb92-611-s1
//     (four seats, 34 life, round 4) holds Lightning Bolt and Chain
//     Lightning over a 5/6 Voracious Hydra to cast Arcane Signet;
//   - both are casts of different cards, each with one pick, the same
//     opposing creature, and a declared fixed damage there (not X);
//   - neither kills the creature alone and the two do together (the
//     damage marked on it counts, and protection or indestructible from
//     either spell means no kill);
//   - the mana available pays both, one after the other;
//   - and the kill's price (damageCardValue with the two amounts), less
//     the best the second spell could do anywhere else, clears the line
//     d starts (d, or this turn's casts of its plan) by more than the
//     window's bar, and the first cast's own price.
// The spell with the larger damage goes first, so the one that finishes
// the kill is the cheaper to hold back if the first is answered. The
// rule adds no Config field: config_* is the pricing lane's.

type burnPick struct {
	index  int
	card   *protocol.CardView
	target *protocol.CardView
	damage int
	cost   manaCost
}

// burnPairFirst returns the first cast of a two-spell kill to make in d's
// place, and true, or false to keep d.
func (p *Policy) burnPairFirst(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	vals := st.generalVals
	if !p.cfg.ReleaseMarkedKills || !st.sorcerySpeed || !st.myTurn || len(st.view.StackItems) > 0 ||
		len(vals) != len(moves) || d.Index < 0 || d.Index >= len(moves) {
		return d, false
	}
	if k := moves[d.Index].Kind; k != legal.KindCast && k != legal.KindActivate {
		return d, false
	}
	burns := p.burnPicks(st, moves)
	if len(burns) < 2 {
		return d, false
	}
	line := []int{d.Index}
	if len(plan) > 0 {
		line = line[:0]
		for _, pm := range plan {
			if !pm.Held && pm.Index >= 0 && pm.Index < len(moves) {
				line = append(line, pm.Index)
			}
		}
	}
	lineVal := 0.0
	for _, i := range line {
		lineVal += vals[i]
	}
	base := st.manaAvailable(p.manaModel(st))
	best, bestV := [2]int{-1, -1}, 0.0
	for a := range burns {
		for b := a + 1; b < len(burns); b++ {
			x, y := burns[a], burns[b]
			if x.target.InstanceID != y.target.InstanceID || x.card.InstanceID == y.card.InstanceID {
				continue
			}
			if x.damage < y.damage || (x.damage == y.damage && vals[x.index] < vals[y.index]) {
				x, y = y, x
			}
			c := x.target
			total := st.pickDamageTo(c, x.damage+y.damage)
			if !damageKills(x.card, c, total) || !damageKills(y.card, c, total) {
				continue
			}
			rest, ok := payMana(append([]manaUnit(nil), base...), x.cost, nil)
			if !ok || !canPay(rest, y.cost) {
				continue
			}
			kill, ok := p.damageCardValue(st, c.InstanceID, x.damage+y.damage, y.card)
			if !ok {
				continue
			}
			v := kill - max(0, bestElsewhere(moves, vals, y.card.InstanceID, c.InstanceID))
			if v <= lineVal+p.cfg.PassThreshold || v <= vals[x.index] || v <= bestV {
				continue
			}
			best, bestV = [2]int{x.index, y.index}, v
		}
	}
	if best[0] < 0 {
		return d, false
	}
	first, second := moves[best[0]], moves[best[1]]
	return aiseat.Decision{Index: best[0], Reason: fmt.Sprintf("two-spell kill: %s, then %s (+%.2f) over %s", first.Label, second.Label, bestV, d.Reason)}, true
}

// burnPicks are the window's casts of one fixed damage amount at one
// opposing creature that the cast does not kill by itself.
func (p *Policy) burnPicks(st *state, moves []legal.Move) []burnPick {
	var out []burnPick
	for i, m := range moves {
		if m.Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](m.Params)
		card := st.castSource(cp.InstanceID)
		if card == nil {
			continue
		}
		ts := spellTargets(card, cp)
		if len(ts) != 1 || ts[0].Kind != "card" {
			continue
		}
		c := st.bf[ts[0].ID]
		if c == nil || !isCreature(c) || c.Controller == st.me || st.countsAsMine(c) || p.teamLossCard(st, c) || !st.headsUpWith(c.Controller) {
			continue
		}
		e := castEntryFor(card, cp, ts[0])
		if e == nil || e.Damage <= 0 || e.DamageIsX {
			continue
		}
		if damageKills(card, c, st.pickDamageTo(c, e.Damage)) {
			continue
		}
		cost, ok := st.planCastCost(m, card, cp)
		if !ok {
			continue
		}
		out = append(out, burnPick{index: i, card: card, target: c, damage: e.Damage, cost: cost})
	}
	return out
}

// bestElsewhere is the best price among the window's moves that cast
// card source at anything but target: what the second spell of a pair
// gives up.
func bestElsewhere(moves []legal.Move, vals []float64, source, target string) float64 {
	best := 0.0
	for i, m := range moves {
		if m.Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](m.Params)
		if cp.InstanceID != source {
			continue
		}
		at := false
		for _, t := range cp.Targets {
			if t.ID == target {
				at = true
			}
		}
		if !at && vals[i] > best {
			best = vals[i]
		}
	}
	return best
}
