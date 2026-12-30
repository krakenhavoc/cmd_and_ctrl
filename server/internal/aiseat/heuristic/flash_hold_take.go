package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// flash_hold_take.go is Config.TakeKeepsFlashMana (#8268).
//
// HoldFlashCreatures (flash_hold.go) keeps a flash creature for the end
// step before the bot's turn, and #7084's takeSpendsHeld keeps held
// removal's mana from a take at instant speed. It left the flash card
// out on the premise that "the next window still makes" its cast. That
// holds only while its mana stays: no land untaps between the bot's own
// combat and that end step. In judged79's seed 7979207 the bot held
// Ancient Stone Idol (+16.12, {10}) with ten lands, then at begin combat
// activated Cemetery Reaper ({2}{B}, +6.10 and +4.65) or Phyrexian
// Reclamation, and spent the rest in its second main phase. The Idol was
// offered 45 times and never cast (judged-4c1ca250-2147-s2,
// judged-4c1ca250-2505-s2). With the switch on, in the bot's own turn
// such a take waits as it does for held removal: when it would leave the
// held card uncastable and holdRemovalShare of the held card's price is
// worth more than it. On an opponent's turn the take stands: an end-step
// wipe (counted-sweep-1d55e848-1303-s3, counted-sweep-5b90cd0c-1019-s1)
// is worth casting there even when the flash creature then waits a
// round, which is why #7084 left the flash card out.

// takeSpendsFlashHold reports whether take leaves the flash card this
// window holds (moves[held], priced heldVal) uncastable when the hold is
// worth more.
func (p *Policy) takeSpendsFlashHold(st *state, moves []legal.Move, take int, takeVal float64, held int, heldVal float64) bool {
	if !p.cfg.TakeKeepsFlashMana || held < 0 || !st.myTurn {
		return false
	}
	return p.takeSpendsHeld(st, moves, take, takeVal, []int{held}, []float64{heldVal})
}

// cheaperCastKeepsFlash is Config.TakeCheaperKeepsFlash (#10298): on an
// opponent's turn, where takeSpendsFlashHold lets a take stand, a take
// that would leave the held flash creature uncastable gives way to a
// cheaper cast of the same card at the same targets and modes (a pitch or
// another alternative cost) that keeps it castable. Seed 15350803, round
// 8, seq 1453: with Hullbreaker Horror held (+9.11), azorius-counters
// hard-cast Force of Negation for {1}{U}{U} (+3.70) at a Ghirapur Orrery
// while its pitch casts were on offer for {0}, and four lands were left,
// so the Horror waited all round. The cheaper cast is taken when it
// clears PassThreshold; otherwise the take waits and the hold stands.
// An end-step wipe with no such cast (counted-sweep-1d55e848-1303-s3)
// still goes, as #8268 left it.
func (p *Policy) cheaperCastKeepsFlash(st *state, moves []legal.Move, vals []float64, take int, takeVal float64, held int, heldVal float64) (int, bool) {
	if !p.cfg.TakeCheaperKeepsFlash || !p.cfg.TakeKeepsFlashMana || st.myTurn || take < 0 || held < 0 || moves[take].Kind != legal.KindCast {
		return -1, false
	}
	if !p.takeSpendsHeld(st, moves, take, takeVal, []int{held}, []float64{heldVal}) {
		return -1, false
	}
	hc, ok := p.heldCastOf(st, moves, held, heldVal)
	if !ok {
		return -1, false
	}
	tc, ok := p.moveCost(st, moves[take])
	if !ok {
		return -1, false
	}
	tp := decode[castParams](moves[take].Params)
	base := st.manaAvailable(p.manaModel(st))
	best := -1
	for j := range moves {
		if j == take || j == held || castID(moves[j]) != tp.InstanceID {
			continue
		}
		jp := decode[castParams](moves[j].Params)
		if !sameCastChoice(tp, jp) {
			continue
		}
		jc, ok := p.moveCost(st, moves[j])
		if !ok || jc.total() >= tc.total() || costLeavesHeld(base, jc, hc.cost) {
			continue
		}
		if best < 0 || vals[j] > vals[best] {
			best = j
		}
	}
	if best < 0 {
		return -1, false
	}
	if vals[best] > p.cfg.PassThreshold {
		return best, true
	}
	return -1, true
}

// sameCastChoice reports whether two casts of one card choose the same
// face, targets, modes and X: they differ only in how they are paid.
func sameCastChoice(a, b castParams) bool {
	if a.Face != b.Face || a.XValue != b.XValue || len(a.Targets) != len(b.Targets) || len(a.Modes) != len(b.Modes) {
		return false
	}
	for i := range a.Targets {
		if a.Targets[i].Kind != b.Targets[i].Kind || a.Targets[i].ID != b.Targets[i].ID || a.Targets[i].Slot != b.Targets[i].Slot {
			return false
		}
	}
	for i := range a.Modes {
		if a.Modes[i] != b.Modes[i] {
			return false
		}
	}
	return true
}
