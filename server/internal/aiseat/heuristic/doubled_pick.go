package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// doubled_pick.go is #9175: Sawhorn Nemesis doubles damage to the chosen
// player "or a permanent they control", and damage_doubler.go read it for
// combat damage to the player only.
//
// In seed 9200202, turn 31, an opponent's Nemesis had chosen the bot. It
// cast Kozilek's Return, 2 damage to each creature, as a wipe worth +1.21,
// and its own 3/4 Ulalek and two 3/3 Eldrazi Displacers took 4 each.
//
//   - Config.SweepReadsDamageDoublers. A damage sweep's amount is
//     multiplied at each creature by its controller's doublers: the bot's
//     own cast (sweepShare), a sweep on the stack or on offer
//     (sweepRemoves, stackSweepLeaves, damageSweepThreat), and the sweep a
//     copy adds to (copiedSweepValue). A -N/-N sweep deals no damage.
//   - Config.PickReadsDamageDoublers. So is a declared damage pick at a
//     creature or a planeswalker (damageCardValue), and the damage items
//     on the stack deal to one (stackHarmTo).
//
// Not read here: damage a pick or a sweep deals a player, which giftsValue
// and the kill search both price undoubled.

// anyDoubler reports whether a permanent on the battlefield doubles the
// damage dealt to a chosen player.
func anyDoubler(v *protocol.GameView) bool {
	if v == nil {
		return false
	}
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if c.Purpose != nil && c.Purpose.DoublesDamageToChosen && c.ChosenPlayerID != "" {
			return true
		}
	}
	return false
}

// sweepDamageTo is what a sweep's n damage deals permanent c
// (Config.SweepReadsDamageDoublers).
func (st *state) sweepDamageTo(c *protocol.CardView, n int) int {
	if !st.sweepDoublers {
		return n
	}
	return n * st.damageToSeatFactor(c.Controller)
}

// pickDamageTo is what n damage aimed at permanent c deals it
// (Config.PickReadsDamageDoublers).
func (st *state) pickDamageTo(c *protocol.CardView, n int) int {
	if !st.pickDoublers {
		return n
	}
	return n * st.damageToSeatFactor(c.Controller)
}
