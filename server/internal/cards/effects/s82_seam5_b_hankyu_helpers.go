package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// RemoveAllCountersFromGrantor is "Remove all <kind> counters from <the
// permanent that grants this ability>" as a cost: Hankyu's equipped creature
// has "{T}, Remove all aim counters from Hankyu: …". RemoveAllCountersFromThis
// with the counters taken off the row's grantor (game.CounterRemovalCost.
// Grantor) rather than the creature, and the number removed is the paid-cost
// record (Context.CountersRemoved). Only in an AbilityGrant bundle: on a row
// nothing granted the cost can never be paid.
func RemoveAllCountersFromGrantor(kind string) game.AbilityCost {
	c := RemoveAllCountersFromThis(kind)
	c.RemoveCounters.Grantor = true
	return c
}
