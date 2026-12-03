package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f141_helpers.go — shared pieces for GAP7 batch f141, the Lukamina
// and Rasaad cards of Alchemy Horizons: Baldur's Gate (S82, #6479, seam
// S7-07).

// LukaminaDiesUnspecializes is the last ability of every Lukamina form:
// "When this creature dies, it unspecializes. If it unspecializes this way,
// return it to the battlefield tapped." The card must still be in the
// graveyard it died into; it becomes Lukamina, Moon Druid again (the card
// can specialize anew), and comes back tapped.
func LukaminaDiesUnspecializes(g *game.Game, item *game.StackItem) error {
	id := item.SourceCardID
	if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	if !g.UnspecializeForEffect(id) {
		return nil
	}
	return ReturnFromGraveyard{Target: id, Dest: game.ZoneBattlefield, Tapped: true}.Apply(NewContext(g, item))
}

// LukaminaDies is the dies trigger a Lukamina form registers.
func LukaminaDies(name string) game.TriggeredAbility {
	return WhenThisDies(name+" — it unspecializes; if it does, return it to the battlefield tapped", LukaminaDiesUnspecializes)
}

// LukaminaSeekBasicTypedLand is "seek a land card with a basic land type".
func LukaminaSeekBasicTypedLand(g *game.Game, item *game.StackItem) error {
	return Seek{N: 1, Match: HasABasicLandType}.Apply(NewContext(g, item))
}

// LukaminaWildShape is Lukamina, Moon Druid's "Wild Shape — Specialize {3}.
// Activate only if you control six or more lands."
func LukaminaWildShape() ActivatedAbility {
	ab := Specialize("{3}")
	ab.Label = "Wild Shape — Specialize {3}. Activate only if you control six or more lands."
	ab.Condition = ControlsAtLeast(6, func(c game.Card) bool { return c.IsLand() })
	return ab
}

// LukaminaCrocodileHold is "tap target nonland permanent an opponent
// controls. That permanent doesn't untap during its controller's untap step
// for as long as you control Lukamina, Crocodile Form."
func LukaminaCrocodileHold(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	return TapAndHoldWhileYouControlThis(ctx, HoldTargetIDs(ctx))
}

// LukaminaWolfToken is "create a 2/2 green Wolf creature token."
var LukaminaWolfToken = Do(CreateToken{Template: TokenCard("2/2 green Wolf"), N: 1})

// LaezelWrathfulSoldiers is "create two 1/1 white Soldier creature tokens."
var LaezelWrathfulSoldiers = Do(CreateToken{Template: TokenCard("1/1 white Soldier"), N: 2})

// LukaminaWolfTrigger is Lukamina, Wolf Form's "Whenever this creature
// specializes or attacks, create a 2/2 green Wolf creature token": one
// ability, two conditions.
func LukaminaWolfTrigger(name string) game.TriggeredAbility {
	return OnAny([]game.EventKind{game.EventSpecialize, game.EventAttack}, Self,
		name+" — create a 2/2 green Wolf creature token", LukaminaWolfToken)
}
