package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Miirym, Sentinel Wyrm — Legendary Creature — Dragon Spirit
// {3}{G}{U}{R}:
//
//	"Flying, ward {2}
//	 Whenever another nontoken Dragon you control enters, create a
//	 token that's a copy of it, except the token isn't legendary."
//
// The copy is made from the Dragon that entered, read off the
// trigger's own event, so a Dragon that dies in response is still
// copied from its last-known values. The token is a real copy, so it
// brings the Dragon's oracle ID — and with it every ability the
// catalog has for it. Being a token, it does not trigger Miirym
// again, and a second Miirym watching the same event gets its own
// copy (each Miirym is an independent trigger).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "880fcf86-e6a9-482c-b91d-750f293127b2",
		Name:            "Miirym, Sentinel Wyrm",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Miirym, Sentinel Wyrm — ward {2}"),
			// #9992: the copy is a declared step, and the row declares what it
			// sees enter (a nontoken Dragon of yours), so the trigger-order
			// check can compare it and set it aside beside tokens.
			effects.WithEntryNontoken(effects.WithEntrySubtypes(
				effects.On(game.EventETB, effects.AnotherNontokenCreatureOfTypeEnteredUnderYourControl("Dragon"),
					"Miirym, Sentinel Wyrm — create a token that's a copy of that Dragon, except it isn't legendary",
					effects.Do(effects.CreateTokenCopyOfTheEntered{NotLegendary: true})),
				true, "Dragon")),
		},
	})
}
