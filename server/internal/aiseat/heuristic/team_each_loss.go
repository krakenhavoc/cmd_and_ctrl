package heuristic

// team_each_loss.go (#9573): what "each opponent loses N" takes from a
// team's one life total.
//
// At a Two-Headed Giant table the loss happens to each player, and each
// player's loss comes off the team's shared total (CR 810.9), so a team of
// two loses 2N. The kill checks compared N with that total once per
// opponent: the bot held Exsanguinate for X=5 against a team on 8, and
// when it did reach the total it counted the one team as two kills.
//
//   - Config.TeamEachLoss: the bot's own each-opponent loss and damage. A
//     check reads one seat for each life total (oneLifeEach), takes the
//     loss once for each player it reaches there (eachLossOn), adds what is
//     aimed at any of them (sumOnLife), and counts the total as one kill.
//   - Config.TeamEachLossAtUs: the same for what the opponents'
//     each-opponent rows take from the bot's team. A loss aimed at the
//     teammate comes off the bot's life too, a target drain of an
//     opponent's always lands on it, and the teammate's own drains don't.
//
// The switch is chosen by whose life is asked about (readsTeamLife). A
// player already out of the game loses nothing, and neither does one whose
// own life total can't change. "Can't lose the game" and the like cover the
// whole team (CR 810.8a), and the engine puts them on both seats. Both need
// st.teamPlay(), so nothing changes where life isn't shared: free-for-all,
// Emperor and Archenemy.

// readsTeamLife reports whether losses to seat id are read off its team's
// shared total: the switch for the bot's side or for the other.
func (st *state) readsTeamLife(id string) bool {
	if id == "" || !st.teamPlay() {
		return false
	}
	if st.ally(id) {
		return st.teamEachLossAtUs
	}
	return st.teamEachLoss
}

// sameLife reports whether seats a and b lose life off one total: a seat
// and itself, or two teammates the bot reads as one life.
func (st *state) sameLife(a, b string) bool {
	return a == b || (st.readsTeamLife(b) && st.sameTeam(a, b))
}

// playersOnLife is how many players' losses come off seat id's life total
// when each of them loses some: id, and each teammate still in the game
// whose life can change. With damage, one that takes no damage is left out.
func (st *state) playersOnLife(id string, damage bool) int {
	n := 1
	if !st.teamPlay() {
		return n
	}
	for _, e := range st.evals {
		if e != nil && !e.Eliminated && !e.CantLoseLife && !(damage && e.NoDamage) && st.sameTeam(e.ID, id) {
			n++
		}
	}
	return n
}

// eachLossOn is how many times an each-opponent loss that reaches seat id
// comes off its life total. damage is set when some of it is damage.
func (st *state) eachLossOn(id string, damage bool) int {
	if !st.readsTeamLife(id) {
		return 1
	}
	return st.playersOnLife(id, damage)
}

// oneLifeEach is opps with one seat for each life total, in their order:
// for a team, its first seat that can lose life and take damage, or failing
// that its first that can lose life.
func (st *state) oneLifeEach(opps []*SeatEval) []*SeatEval {
	if !st.teamEachLoss || !st.teamPlay() {
		return opps
	}
	open := func(o *SeatEval) int {
		switch {
		case o.CantLoseLife || o.Eliminated:
			return 0
		case o.NoDamage:
			return 1
		}
		return 2
	}
	out := make([]*SeatEval, 0, len(opps))
next:
	for _, o := range opps {
		for i, k := range out {
			if st.sameLife(o.ID, k.ID) {
				if open(o) > open(k) {
					out[i] = o
				}
				continue next
			}
		}
		out = append(out, o)
	}
	return out
}

// sumOnLife is the amounts by seat that come off seat id's life total: its
// own, and its teammates' (a burn spell aimed at either).
func (st *state) sumOnLife(by map[string]int, id string) int {
	n := by[id]
	if len(by) == 0 || !st.readsTeamLife(id) {
		return n
	}
	for seat, d := range by {
		if st.sameTeam(seat, id) {
			n += d
		}
	}
	return n
}

// anyOnLife reports whether is holds for a seat on id's life total.
func (st *state) anyOnLife(id string, is func(string) bool) bool {
	if is(id) {
		return true
	}
	if !st.readsTeamLife(id) {
		return false
	}
	for _, e := range st.evals {
		if e != nil && !e.Eliminated && st.sameTeam(e.ID, id) && is(e.ID) {
			return true
		}
	}
	return false
}

// attackKills reports whether the attack alone, as b counts it, takes the
// life total o is on.
func (b *lethalBoard) attackKills(st *state, o *SeatEval) bool {
	return b.precomb && st.anyOnLife(o.ID, func(id string) bool {
		e := st.evals[id]
		hit, ok := b.baseHits[id]
		return ok && e != nil && hit >= e.Life
	})
}

// attackKillCount is how many life totals the attack alone takes.
func (b *lethalBoard) attackKillCount(st *state) int {
	n := 0
	for _, o := range st.oneLifeEach(b.opps) {
		if b.attackKills(st, o) {
			n++
		}
	}
	return n
}

// giftsTake is what gifts take from the life total seat is on, net of the
// life they give it, and how much of that is damage. first is set for one
// seat of each total, so a kill is counted once.
func (st *state) giftsTake(gifts map[string]*giftAmounts, seat string) (net, damage int, first bool) {
	first = true
	for id, g := range gifts {
		if g == nil || !st.sameLife(id, seat) {
			continue
		}
		if id != seat {
			e := st.evals[id]
			if e == nil || e.Eliminated || e.CantLoseLife {
				continue
			}
			first = first && seat < id
		}
		net += g.damage + g.lifeLoss - g.lifeGain
		damage += g.damage
	}
	return net, damage, first
}

// giftsKill reports whether what gifts take from the life total e is on is
// all of it.
// Not behind either switch: the attack-punisher checks that ask it count
// plain life loss beside the damage at every table.
func (st *state) giftsKill(gifts map[string]*giftAmounts, e *SeatEval) bool {
	net, _, _ := st.giftsTake(gifts, e.ID)
	return net >= e.Life
}
