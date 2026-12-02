package effects

import (
	"fmt"
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// choose_number_cost.go — "As an additional cost to cast this spell,
// choose a number between 0 and N" (Liquid Fire, S82). The number is the
// spell's announced X (CR 601.2b: the caster announces the choices the
// spell asks for as it is cast), so it rides CastSpellParams.XValue as
// "pay X life" does, the client opens its X picker off the cost view's
// `demands_x`, and the spell reads it with ctx.X(). Choosing pays
// nothing. The bound is the card's printed ceiling, Spec.XCeiling =
// XCeilingNumber(N): the announce gate refuses a larger number, the
// legal-move enumerator never offers one and the view's `x_max` stops
// the picker at it.

// ChooseNumberCost is the mandatory "choose a number between 0 and n"
// cost. Pair it with XCeiling: XCeilingNumber(n).
func ChooseNumberCost(n int) *game.AdditionalCost {
	return &game.AdditionalCost{
		ChoosesNumber: true,
		Label:         fmt.Sprintf("Choose a number between 0 and %d", n),
	}
}

// XCeilingNumber is a fixed ceiling n on the announced X: "a number
// between 0 and n".
func XCeilingNumber(n int) *game.XCeiling {
	return &game.XCeiling{
		Label: strconv.Itoa(n),
		Count: func(*game.Game, uuid.UUID) int { return n },
	}
}

// checkChooseNumber is Register's guard for the cost: the mandatory slot
// only, a printed ceiling beside it, and no other component paid with the
// same announced X (CR 107.3a makes X one number).
func checkChooseNumber(spec Spec) {
	for _, oc := range spec.OptionalCosts {
		if oc.ChoosesNumber {
			panic(fmt.Sprintf("effects.Register: %q optional cost %q chooses a number — only the mandatory slot may", spec.Name, oc.Key))
		}
	}
	ac := spec.AdditionalCost
	if ac == nil {
		return
	}
	for _, b := range ac.Either {
		if b.ChoosesNumber {
			panic(fmt.Sprintf("effects.Register: %q branch %q chooses a number — only the mandatory slot may", spec.Name, b.Key))
		}
	}
	if !ac.ChoosesNumber {
		return
	}
	switch {
	case spec.XCeiling == nil:
		panic(fmt.Sprintf("effects.Register: %q chooses a number with no XCeiling to bound it — declare XCeilingNumber(n)", spec.Name))
	case ac.PayLifeX || ac.BlightX || ac.DiscardX || (ac.ExileCards != nil && ac.ExileCards.CountFromX) ||
		game.SacrificeCountFromX(ac.Sacrifice) || game.ReturnToHandCountFromX(ac.ReturnToHand):
		panic(fmt.Sprintf("effects.Register: %q chooses a number beside another cost paid with X — one announced X cannot be both", spec.Name))
	case spec.TapCost != nil && spec.TapCost.DemandsX():
		panic(fmt.Sprintf("effects.Register: %q chooses a number beside a waterbend {X} — one announced X cannot be both", spec.Name))
	}
}
