package effects

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap11_k014_helpers.go — S82 GAP11 batch k014 (#6479).

// CostsLessColored is "<spells> cost {B} less to cast" (Davriel, Soul
// Broker's offer emblem): a reduction of one fixed amount of mana per
// matching announcement, the reduction twin of CostsMoreColored. A coloured
// symbol takes one mana of its colour off the cost, or one generic mana when
// the cost has none of that colour left (CR 118.7b, 118.7c); nothing goes
// below {0} (CR 601.2f).
func CostsLessColored(unit, label string, when ...CostPredicate) game.CostModifier {
	u, err := game.ParseCost(unit)
	if err != nil || u.XSlots > 0 || u.ManaValue() == 0 {
		panic(fmt.Sprintf("effects.CostsLessColored: %q is not a fixed mana amount (%v)", unit, err))
	}
	return game.CostModifier{
		Kind:      game.CostReduction,
		Label:     label,
		AppliesTo: allOf(when),
		Amount:    func(game.CostQuery) int { return 1 },
		Unit:      &u,
	}
}
