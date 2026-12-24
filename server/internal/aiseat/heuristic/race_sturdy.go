package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// race_sturdy.go — #6724: how much a two-turn race can lose and still be
// a race.
//
// planRace takes a race when this turn's damage and next turn's add up to
// the seat's life against the creatures it has now. The defender has a
// whole turn before the second swing. One creature it casts, or one it
// kills, takes the biggest attacker out of that swing, and a race with
// nothing to spare is then no race. A race is sturdy when it is still a
// kill without the damage of the bot's biggest attacker.
//
// Two rules read it.
//
// Config.RaceSturdySeat: between seats whose races end as soon, a sturdy
// race is sent before one that is not. RaceBestSeat ranked them by the
// damage the defender cannot avoid now. In judged-6574b032-1382-s1 that
// sent The Ur-Dragon at an open seat on 35, "10 now + 27 next turn", 2 to
// spare, and not at a seat on 12, "10 now + 22 next turn", 20 to spare.
//
// Config.RaceBeforeUltimate: against the last opponent, a sturdy race is
// sent before an attack that only delays a planeswalker's ultimate, when
// that ultimate cannot be used on the turn between: the game is over
// before it matters. In judged-70a39372-2341-s3 the last opponent was on
// 11 with no creature, and the bot sent its attackers at Tezzeret,
// Betrayer of Flesh, one loyalty short of its ultimate, though 6 now
// leaves the seat on 5 to 11 power next turn.

// sturdyRace reports whether e's race at def is still a kill without the
// biggest attacker the bot could send next turn.
func (st *state) sturdyRace(def *SeatEval, e raceEval) bool {
	if e.now >= def.Life {
		return true
	}
	biggest := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isCreature(c) && !hasKeyword(c, "defender") {
			biggest = max(biggest, combatDamage(c))
		}
	}
	return e.now+e.next-biggest >= def.Life
}

// raceOverUltimate reports whether plan is a race that ends the game
// before any planeswalker of the last opponent can use its ultimate.
func (p *Policy) raceOverUltimate(st *state, plan *racePlan) bool {
	if !p.cfg.RaceBeforeUltimate || plan == nil || !plan.sturdy || plan.now <= 0 {
		return false
	}
	for _, o := range st.opps {
		if !o.Eliminated && o.ID != plan.target {
			return false
		}
	}
	for i := range st.view.Battlefield.Cards {
		w := &st.view.Battlefield.Cards[i]
		if w.Controller != plan.target || !isType(w, "planeswalker") {
			continue
		}
		if turns, ok := turnsToUltimate(w, loyaltyLeft(st, w)); ok && turns < 1 {
			return false
		}
	}
	return true
}

// loyaltyLeft is w's loyalty less the power the bot has already sent at
// it.
func loyaltyLeft(st *state, w *protocol.CardView) int {
	left := w.Counters["loyalty"]
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == st.me && c.AttackingTarget == w.InstanceID {
			left -= combatPower(c)
		}
	}
	return left
}
