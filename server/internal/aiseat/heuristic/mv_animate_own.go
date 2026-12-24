package heuristic

// mv_animate_own.go is judged50's Config.ManaValueAnimateSparesOwn
// (#7583): judged32's mv_animate.go priced an opponent's pick of Karn,
// the Great Creator's +1 by what the change does, and left a pick of the
// bot's own artifact at the ordinary price, a bonus over no pick. An own
// noncreature artifact of mana value 0 dies as a 0/0 the same way an
// opponent's does (CR 704.5f): judged-d21cdc1a-1190-s3 animated the
// bot's own Treasure (+1.30) over the +1 with no target (+0.90), and the
// Treasure that paid for Alchemist's Talent's level 3 went to the
// graveyard. With the switch, that pick is the permanent lost.

// manaValueAnimateOwnLoss is what an own artifact the change kills costs
// the bot: a permanent of its own gone for nothing, below no pick.
const manaValueAnimateOwnLoss = 0.5

// killsOwnManaValueZero reports whether a pick is the bot's own
// noncreature artifact of mana value 0, which the change kills.
func (st *state) killsOwnManaValueZero(t targetRef) bool {
	if t.Kind == "player" {
		return false
	}
	c := st.bf[t.ID]
	return c != nil && c.Controller == st.me && !isCreature(c) && manaValueOnBattlefield(c) == 0
}
