package heuristic

import "slices"

// locked_life.go is #6762's Config.ReadLockedLife.
//
// Teferi's Protection gives its caster, until their next turn, a life
// total that can't change and protection from everything: every point of
// damage dealt to them is prevented. The view says both on the seat
// (PlayerView.LifeTotalLocked, and "protection from everything" in
// PlayerView.Keywords), but SeatEval.CantLoseLife came only from
// cant_lose, so the bot kept attacking the seat: in the round-11
// self-play scan seven declarations in 160 games, four of them "all-in
// for the kill" (B 13106 round 8: Dragonlord Atarka and Jegantha at a
// protected seat on 12, while an open seat on 18 took nothing).
//
// With the switch on, a seat whose life total is locked counts as one
// that can't lose to life (ADR 0057 Decision 6's CantLoseLife: no push,
// finish or danger premium at it), and a seat with protection from
// everything takes no damage at all (SeatEval.NoDamage): no attacker is
// sent at it and no kill, commander damage included, is counted there.
// Two attack reads that ignored CantLoseLife now honour it for any seat
// that has it, a cant_lose seat (Platinum Angel) included: the two-turn
// race does not end at it, and an unblockable attacker that reaches its
// life is not "lethal".

// protectionFromEverything is the player keyword the engine projects
// for Teferi's Protection and The One Ring.
const protectionFromEverything = "protection from everything"

// markLockedSeats sets CantLoseLife and NoDamage from the view's seats.
func (p *Policy) markLockedSeats(st *state) {
	if !p.cfg.ReadLockedLife {
		return
	}
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		e := st.evals[s.ID]
		if e == nil {
			continue
		}
		if s.LifeTotalLocked {
			e.CantLoseLife = true
		}
		if slices.Contains(s.Keywords, protectionFromEverything) {
			e.NoDamage = true
		}
	}
}
