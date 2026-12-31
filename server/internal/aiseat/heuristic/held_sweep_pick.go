package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// held_sweep_pick.go is #10369's Config.HeldSweepKeepsCard: the best-pick
// swap (#6767, held_pick.go) does not move a cast onto a sweep that the
// sweep hold keeps (#9818, sweep_hold.go). A weak pick of that card that
// the swap would have moved waits too, so the card is kept for its sweep.
//
// KeepBestPick spends a removal card at its best held pick once the window
// casts the card at a weaker one: the card is spent now either way. For
// Cyclonic Rift the best held cast is often the overload, which #9818
// holds for the end step before the bot's turn. So a single-target Rift
// that got through its own hold turned into the overload in a main phase,
// the cast the sweep hold is there to stop. look48 saw 3 of 6 overloads in
// 32 games go this way:
//
//   - seed 484801204, round 8: izzet on 11 overloaded the Rift in
//     mono-red's precombat main. The pick at Firebrand Archer was let go by
//     #8506's firing punisher (+10.00), then moved to the overload (+32.50).
//     Mono-red had no card to cast, so the overload gave it its board back
//     to recast.
//   - seed 484801402, round 11: esper, in its own main with its own Wrath of
//     God on the stack, overloaded the Rift over two boards of noncreature
//     permanents. The pick at Tezzeret (+3.96) is a noncreature one that no
//     hold covers, and the overload's +11.31 is above KeepAnswerThreat, so
//     #7631's weakPickWaits let it go.
//   - seed 484801105, round 13: esper on 101 overloaded the Rift in its
//     own main, as holdup's first cast before Pull from Tomorrow.
//
// The sweep hold's own windows (the end step before the bot's turn, a
// significant attack, a tapped-out counter seat, a kill it opens) let the
// overload go; it is then not held, and the swap works as before. A pick
// worth more than the sweep, less HeldPickMargin, is cast as before.
//
// #10369's second part is in cast_punisher_hold.go: a punisher whose
// controller has nothing left to cast lets no hold go.

// heldSweepCast reports whether m, a held cast, is an untargeted sweep: the
// overload or other no-pick mode the sweep hold keeps.
func (st *state) heldSweepCast(m legal.Move) bool {
	if m.Kind != legal.KindCast {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil || isPermanentSpell(card) || len(spellTargets(card, cp)) > 0 {
		return false
	}
	return len(castPurpose(card, cp).sweeps) > 0
}

// heldSweepWaits reports whether m, priced v, is a cast of a card whose best
// held cast is a sweep, at a pick the best-pick swap would have moved onto
// it (Config.HeldSweepKeepsCard): it waits with the sweep.
func (p *Policy) heldSweepWaits(st *state, m legal.Move, v float64) bool {
	if !p.cfg.HeldSweepKeepsCard || m.Kind != legal.KindCast {
		return false
	}
	best, ok := st.heldPickBest[decode[castParams](m.Params).InstanceID]
	if !ok || !best.sweep {
		return false
	}
	_, swaps := p.bestPickAny(st, m, v)
	return swaps
}

// hasCastsLeft reports whether the seat id has a card in hand or in the
// command zone: something it can still cast this turn
// (Config.PunisherNeedsCasts, #10369).
func (st *state) hasCastsLeft(id string) bool {
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID == id {
			return s.Hand.Count > 0 || s.Command.Count > 0 || len(s.Command.Cards) > 0
		}
	}
	return true
}
