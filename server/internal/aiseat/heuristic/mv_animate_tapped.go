package heuristic

// mv_animate_tapped.go is data78's Config.ManaValueAnimateTappedOwn
// (#8037): Karn, the Great Creator's +1 went at the bot's own tapped Sol
// Ring (+1.10) over the +1 with no target (+0.70) in 4 of its 6
// activations (seeds 7878300 and 7878303). Made a 1/1 until the bot's next
// turn, a tapped artifact can't attack this turn and can't block until it
// untaps, so all the change does is put a mana rock in reach of creature
// removal and wipes; in seed 7878303 the animated Sol Ring later chumped
// a 2/1 at 28 life and died. With the switch, such a pick is priced as
// the body it exposes, below no pick. An untapped own pick keeps the
// ordinary price: it can attack or block.

// animatesOwnTapped reports whether a pick is the bot's own tapped
// noncreature artifact, which the change leaves unable to attack or block.
func (st *state) animatesOwnTapped(t targetRef) bool {
	if t.Kind == "player" {
		return false
	}
	c := st.bf[t.ID]
	return c != nil && c.Controller == st.me && c.Tapped && !isCreature(c)
}
