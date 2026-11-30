package effects

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// exile_mana_value_x_cost.go — #5458 (S82): "Exile a <kind> card with mana
// value X from your graveyard" as a CR 602 ability's cost beside an {X}.
// Osgir, the Reconstructor:
//
//	"{X}, {T}, Exile an artifact card with mana value X from your
//	 graveyard: Create two tokens that are copies of the exiled card.
//	 Activate only as a sorcery."
//
// X is announced with the activation (CR 107.3a, CR 602.2b) and the one
// card named must have that mana value (CR 202.3), so the card IS the
// announcement: the engine reads X off it (game.ExileCost.ManaValueX) and
// the {X} is paid at that value. The effect reads the exiled card with
// ctx.Exiled().

// ExileCardWithManaValueXFromGraveyard is that cost component, one card of
// the activator's own graveyard matching `match`:
//
//	Plus(ManaCost("{X}"), TapCost(), ExileCardWithManaValueXFromGraveyard("an artifact card with mana value X", artifactCard))
func ExileCardWithManaValueXFromGraveyard(label string, match func(game.Card) bool) game.AbilityCost {
	return game.AbilityCost{ExileCards: &game.ExileCost{
		N:          1,
		Label:      label,
		From:       game.ZoneGraveyard,
		Match:      match,
		ManaValueX: true,
	}}
}

// checkExileManaValueX is Register's rule for ExileCost.ManaValueX: a CR
// 602 ability's one-card graveyard clause and no other count or floor,
// beside an {X} in the same cost (the X it announces). Anywhere else the
// flag would be read by no payer.
func checkExileManaValueX(name, where string, cost game.AbilityCost) {
	ec := cost.ExileCards
	if !game.ExileManaValueX(ec) {
		return
	}
	switch {
	case !strings.HasPrefix(where, "ability "):
		panic(fmt.Sprintf("effects.Register: %q %s exiles a card with mana value X — a CR 602 ability's cost only (#5458)", name, where))
	case ec.Zone() != game.ZoneGraveyard || ec.N != 1 || ec.AnyNumber || ec.CountFromX || ec.CountIsX || ec.CountOpponents ||
		ec.TopOnly || ec.ToLibraryBottom || ec.Processes() || ec.SymbolTotal != nil || ec.ManaValueAtLeast != 0:
		panic(fmt.Sprintf("effects.Register: %q %s exiles a card with mana value X but is not a one-card graveyard clause — build it with ExileCardWithManaValueXFromGraveyard (#5458)", name, where))
	case cost.XSlots() == 0:
		panic(fmt.Sprintf("effects.Register: %q %s exiles a card with mana value X but prints no {X} for it (#5458)", name, where))
	}
}
