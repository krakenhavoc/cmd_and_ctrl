package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_spend.go is Config.BlockSpendsCheapest (#7140, blocks2): a
// declaration that spends the costlier creature.
//
// decideBlock declares one block at a time, each the best single move,
// so the declaration as a whole could lose more than it needed to. Two
// of blocks1's blind windows, each re-derived to the same life and the
// same kills for less:
//
//   - t09w03 (seed 141907, round 15, seat 0): a menace pair on The Lord
//     of Pain (5/5). losses() lets the attacker kill the most combat
//     value it can, and Trostani (2/5, the commander) is worth less in
//     combat than the deathtouch Wurm, so Trostani and the Wurm read as
//     losing the Wurm, while the block was then charged by card value
//     (blockerLoss), which puts the commander first. An attacker kills
//     what costs the defender most. With the switch on, the blockers
//     the attacker's damage kills are chosen by blockerLoss, the price
//     the block is charged; Trostani and the Wurm then lose Trostani,
//     and the Wurm with a Soldier token is the cheaper pair.
//   - t05w03 (seed 141503, round 8, seat 0): at 17, Kessig Flamebreather
//     (1/3) chumped Adeline, which left three 2/2 Humans to two 1/3s and
//     Veyran (2/2, the commander), which traded. Veyran on Adeline and
//     the three 1/3s each on a Human is the same 16 damage stopped for
//     one creature, not two. With the switch on, a chump (the blockers
//     die and the attacker lives) is charged the damage its blockers
//     would stop elsewhere and live: the other unblocked attackers'
//     power a matching of the free creatures' surviving blocks covers
//     with them and leaves through without them, priced as the block's
//     own saved damage is, after it. Only when another free creature
//     could make the same chump: a lone blocker is not charged. Kessig's chump then costs a Human's 2, and
//     Veyran's, which lives through no block, nothing.

// blockLosses is the blockers atk's damage kills, chosen by blockerLoss
// with the switch on, by combat value (losses) with it off.
func (p *Policy) blockLosses(st *state, atk *protocol.CardView, blockers []*protocol.CardView) []*protocol.CardView {
	val := st.w.CombatValue
	if p.cfg.BlockSpendsCheapest && p.cfg.BlockTradesByCard {
		val = func(c *protocol.CardView) float64 {
			// #7850 (Config.BlockOwnDeathTokensFull): a blocker whose death
			// pays for all of it still dies to the damage, so what dies
			// with it (a clamp's draws) is still read.
			if p.cfg.BlockOwnDeathTokensFull {
				return max(p.blockerLoss(st, c), freeLossFloor)
			}
			return p.blockerLoss(st, c)
		}
	}
	lost := st.lossesBy(atk, blockers, val)
	// #8167 (Config.BlockLordShrink): a lord killed first takes its
	// bonus off the blockers beside it (block_lord_shrink.go).
	if p.cfg.BlockLordShrink {
		lost = st.lordShrunkLosses(atk, blockers, lost, val)
	}
	return lost
}

// freeLossFloor is the least a killable blocker is worth to the attacker
// assigning damage, so a blocker that costs the bot nothing to lose is
// still counted among the losses.
const freeLossFloor = 1e-6

// neededElsewhere is what a chump of atk by adding costs in the other
// attackers' damage that adding's creatures would stop and live through:
// price of the power a matching of surviving single blocks leaves
// through without them, less what it leaves through with them. Zero
// unless the block is a chump, another free creature could make it, and
// the switch is on.
func (p *Policy) neededElsewhere(st *state, moves []legal.Move, atk *protocol.CardView, adding, gang []*protocol.CardView, price func(int) float64) float64 {
	if !p.cfg.BlockSpendsCheapest || gangKills(atk, gang) {
		return 0
	}
	lost := p.blockLosses(st, atk, gang)
	for _, b := range adding {
		if !containsCard(lost, b) {
			return 0
		}
	}
	// Only when another free creature could make the same chump: the
	// lone blocker of a lethal attacker is not spent elsewhere.
	if !p.otherChump(st, moves, atk, adding, gang) {
		return 0
	}
	type edge struct{ a, b string }
	safe := map[edge]bool{}
	var atks, free []*protocol.CardView
	seenA, seenB := map[string]bool{}, map[string]bool{}
	for i := range moves {
		if moves[i].Kind != legal.KindBlock || moves[i].Type == legal.TypeDeclareBlockers {
			continue
		}
		a, bs := st.blockMove(moves[i])
		if a == nil || len(bs) != 1 || a.InstanceID == atk.InstanceID || len(blockersOn(st, a.InstanceID)) > 0 {
			continue
		}
		b := bs[0]
		if b.BlockingTarget != "" || len(b.BlockingTargets) > 0 {
			continue
		}
		one := []*protocol.CardView{b}
		if containsCard(p.blockLosses(st, a, one), b) || p.blockConnects(a, one) >= p.blockConnects(a, nil) {
			continue
		}
		safe[edge{a.InstanceID, b.InstanceID}] = true
		if !seenA[a.InstanceID] {
			seenA[a.InstanceID] = true
			atks = append(atks, a)
		}
		if !seenB[b.InstanceID] {
			seenB[b.InstanceID] = true
			free = append(free, b)
		}
	}
	if len(atks) == 0 {
		return 0
	}
	var without []*protocol.CardView
	for _, b := range free {
		if !containsCard(adding, b) {
			without = append(without, b)
		}
	}
	if len(without) == len(free) {
		return 0
	}
	can := func(a, b *protocol.CardView) bool { return safe[edge{a.InstanceID, b.InstanceID}] }
	with, _ := matchBlocks(false, atks, free, can)
	wo, _ := matchBlocks(false, atks, without, can)
	if wo <= with {
		return 0
	}
	return price(wo - with)
}

// otherChump reports whether a free creature outside adding is offered a
// one-creature block of atk that stops at least what gang does.
func (p *Policy) otherChump(st *state, moves []legal.Move, atk *protocol.CardView, adding, gang []*protocol.CardView) bool {
	want := p.blockConnects(atk, gang)
	for i := range moves {
		if moves[i].Kind != legal.KindBlock || moves[i].Type == legal.TypeDeclareBlockers {
			continue
		}
		a, bs := st.blockMove(moves[i])
		if a == nil || a.InstanceID != atk.InstanceID || len(bs) != 1 || containsCard(adding, bs[0]) {
			continue
		}
		if q := bs[0]; q.BlockingTarget == "" && len(q.BlockingTargets) == 0 && p.blockConnects(atk, append(blockersOn(st, atk.InstanceID), q)) <= want {
			return true
		}
	}
	return false
}
