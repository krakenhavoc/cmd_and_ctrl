package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Doubtless One — Creature — Cleric Avatar {3}{W}, */* (Onslaught):
//
//	"Doubtless One's power and toughness are each equal to the number of
//	 Clerics on the battlefield.
//	 Whenever this creature deals damage, you gain that much life."
//
// Soulless One's characteristic-defining static (CR 604.3, layer 7a) over
// the Cleric word, which the Doubtless One itself counts, and Zebra
// Unicorn's damage-for-life trigger.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "23425b11-e40d-4f68-8903-3084ad45319f",
		Name:         "Doubtless One",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:     "Doubtless One's power and toughness are each equal to the number of Clerics on the battlefield.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7A_CDA,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				cleric := source.TextSubtype("Cleric")
				n := effects.CmdrB5CountBattlefield(g, source.Controller, func(x game.Card) bool { return x.HasSubtype(cleric) })
				c.Power, c.Toughness = n, n
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.OldB793ThisDealtDamageGainThatMuch("Doubtless One — you gain that much life"),
		},
	})
}
