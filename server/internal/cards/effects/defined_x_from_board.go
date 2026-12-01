package effects

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// defined_x_from_board.go — #5458 (S82 seam defined-x-from-board): an
// activated ability's {X} that its text defines from the board (CR 107.3c),
// so the activator doesn't choose it and nothing asks for an X
// (game/defined_x_from_board.go):
//
//	Voodoo Doll        "{X}{X}, {T}: … X is the number of pin counters on
//	                    this artifact."
//	Reflecting Mirror  "{X}, {T}: Change the target of target spell … X is
//	                    twice the mana value of that spell."

// XXIsTheNumberOfCountersOnThis is "{X}{X} … X is the number of <kind>
// counters on this": two generic mana per counter of that kind on the source
// as the activation is announced (game.AbilityCost.ManaPerCounter with
// ManaPerCounterTimes 2).
//
//	Cost: Plus(XXIsTheNumberOfCountersOnThis(game.CounterPin), TapCost()),
func XXIsTheNumberOfCountersOnThis(kind string) game.AbilityCost {
	return game.AbilityCost{ManaPerCounter: kind, ManaPerCounterTimes: 2}
}

// XIsTimesTheTargetSpellsManaValue is "{X} … X is <times> times the mana
// value of that spell" over the spell the ability targets: generic mana the
// engine prices off the announced target (CR 602.2b, 601.2c before 601.2f).
//
//	Cost: Plus(XIsTimesTheTargetSpellsManaValue(2), TapCost()),
func XIsTimesTheTargetSpellsManaValue(times int) game.AbilityCost {
	return game.AbilityCost{ManaFromTargetSpellManaValue: times}
}

// checkDefinedXFromBoard is Register's rule for the two components: a
// multiplier needs its per-counter count, and a target-spell price is the
// whole mana component of an ability that targets.
func checkDefinedXFromBoard(name string, i int, ab ActivatedAbility) {
	c := ab.Cost
	if c.ManaPerCounterTimes < 0 || (c.ManaPerCounterTimes != 0 && c.ManaPerCounter == "") {
		panic(fmt.Sprintf("effects.Register: %q ability %d multiplies a per-counter cost it does not have (#5458)", name, i))
	}
	if c.ManaFromTargetSpellManaValue < 0 {
		panic(fmt.Sprintf("effects.Register: %q ability %d has a negative target-spell mana multiplier (#5458)", name, i))
	}
	if c.ManaFromTargetSpellManaValue > 0 && (c.Mana != "" || c.ManaPerCounter != "" || c.ManaValueOfExiledWith ||
		c.ManaFromExiledCard || c.ManaFromAttachedHost || c.DefinedX != nil || ab.Targets == nil) {
		panic(fmt.Sprintf("effects.Register: %q ability %d prices off its targeted spell beside another mana component or without a target (#5458)", name, i))
	}
}
