package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mantle of Leadership — Enchantment — Aura {1}{W} (Time Spiral, #5595, S82 gap
// batch d083):
//
//	"Flash
//	 Enchant creature
//	 Whenever a creature enters, enchanted creature gets +2/+2 until end of turn."
//
// An Aura with flash. Blasting Station's watcher of any creature entering, from
// any player, and the Aura's own "enchanted creature" read as the ability
// resolves (CR 608.2h), which gets +2/+2 until end of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "65c0d59b-3a94-49af-94cd-2ab4820a51f3",
		Name:            "Mantle of Leadership",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Targets:         effects.EnchantCreature(),
		Purpose:         game.Purpose{Aura: game.AuraBenefit, Answers: game.AnswerPump},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B33AnyCreatureEntered(ev, g)
			}, "Mantle of Leadership — enchanted creature gets +2/+2 until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					host, ok := effects.EnchantedCreatureAsItResolves(ctx)
					if !ok || !effects.OnBattlefield(g, host) {
						return nil
					}
					return effects.BoostUntilEOT{Target: host, Power: 2, Toughness: 2, Label: "Mantle of Leadership — +2/+2 until end of turn"}.Apply(ctx)
				}),
		},
	})
}
