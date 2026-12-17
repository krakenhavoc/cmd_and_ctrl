package heuristic

// push_least.go is #6773's Config.PushLeastPower: the all-in push sends
// the least power that makes the kill.
//
// trimLethalPush keeps one seat in the push, the one that needs the
// least, so that what it does not need is left for a second kill: "a
// second kill in the same turn is still found, from what the first one
// did not need". But pushAttackValue priced each attacker by all the
// damage it adds, and the focus bonus grows with the attacker's power,
// so the biggest attacker went first, at the seat that needed the least.
// In D 13338 round 9 Yahenni (15/13) went alone at a seat on 2. Either
// 2/2 Vampire killed it, and the other 25 power killed the open seat on
// 24; Yahenni's swing killed one seat and sent the rest at a seat on 30.
//
// With the switch on, an attacker at the push seat is credited only with
// the damage the seat still needs past the attackers already there, and
// charged PushOverkill for each point beyond it; the focus bonus is not
// added (the push already outbids every other attack). The attacker that
// just makes the kill is chosen, and lethalPush finds the second kill in
// what is left. A kill that commander damage or poison makes
// (kill_tracks.go) is not a count of life, so it keeps the old price.

// pushNeed is the damage seat still needs once the attackers already
// declared at it connect for `base`. False for a seat the push kills by
// commander damage or poison rather than by life.
func pushNeed(st *state, seat string, base int) (int, bool) {
	def := st.evals[seat]
	if def == nil || def.CantLoseLife || def.Life <= 0 {
		return 0, false
	}
	return max(def.Life-base, 0), true
}
