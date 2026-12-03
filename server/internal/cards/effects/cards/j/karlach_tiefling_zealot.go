package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Karlach, Tiefling Zealot — Legendary Creature — Tiefling Barbarian {1}{R}{W}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f140, #6479), a specialized
// Karlach, Raging Tiefling (S7-07):
//
//	"First strike, haste
//	 When this card specializes from your graveyard, return it from your
//	 graveyard to the battlefield. It perpetually gains "This creature can't
//	 block."
//	 When this card specializes from any zone, create a 2/2 white Knight
//	 creature token. Creatures you control get +1/+1 and gain haste until end
//	 of turn."
//
// The graveyard trigger is Karlach, Tiefling Spellrager's. The second trigger
// creates the Knight and then pumps the creatures you control as it resolves,
// so the token gets +1/+1 and haste too (CR 611.2c).
func init() {
	effects.Register(effects.Spec{
		OracleID:        "bffd6043-6bc6-4125-8df0-1c49e1a189cd",
		Name:            "Karlach, Tiefling Zealot",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike", "haste"},
		Grants:          []effects.AbilityGrant{effects.KarlachCantBlockBundle("karlach-tiefling-zealot/cant-block")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisCardSpecializesFromYourGraveyard("Karlach, Tiefling Zealot — return it from your graveyard to the battlefield; it perpetually gains \"This creature can't block.\"", effects.KarlachReturnFromYourGraveyard("karlach-tiefling-zealot/cant-block")),
			effects.WhenThisCardSpecializesFromAnyZone("Karlach, Tiefling Zealot — create a 2/2 white Knight token; creatures you control get +1/+1 and gain haste until end of turn", effects.KarlachZealotTokenAndTeam),
		},
	})
}
