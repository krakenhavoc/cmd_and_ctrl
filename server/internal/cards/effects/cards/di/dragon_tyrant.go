package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dragon Tyrant — Creature — Dragon {8}{R}{R}, 6/6 (Scourge, S82 older-set gap
// d027, #5608):
//
//	"Flying, trample
//	 Double strike (This creature deals both first-strike and regular combat
//	 damage.)
//	 At the beginning of your upkeep, sacrifice this creature unless you pay
//	 {R}{R}{R}{R}.
//	 {R}: This creature gets +1/+0 until end of turn."
//
// Darba's upkeep payment (the payment is asked as the trigger resolves,
// CR 118.12) and Bellows Lizard's firebreathing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6288865d-7f64-411f-a044-ca350cf6fb8d",
		Name:            "Dragon Tyrant",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "trample", "double strike"},
		Activated:       []effects.ActivatedAbility{effects.SelfPumpRow("Dragon Tyrant", "{R}", 1, 0)},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Dragon Tyrant — sacrifice this creature unless you pay {R}{R}{R}{R}",
				func(g *game.Game, item *game.StackItem) error {
					return effects.UpkeepPayUnless{
						Chooser:  item.Controller,
						Cost:     "{R}{R}{R}{R}",
						Question: "Dragon Tyrant — pay {R}{R}{R}{R} or sacrifice Dragon Tyrant?",
						Else:     effects.UpkeepSacrificeSource,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
