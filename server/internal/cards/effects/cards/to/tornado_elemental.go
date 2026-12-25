package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tornado Elemental — Creature — Elemental {5}{G}{G}, 6/6 (Duel Decks: Ajani vs.
// Nicol Bolas, S82 gap batch c014, #5555):
//
//	"When this creature enters, it deals 6 damage to each creature with flying.
//	 You may have this creature assign its combat damage as though it weren't
//	 blocked."
//
// The trigger is Spitting Spider's each-creature-with-flying sweep for 6, flying
// read as it resolves, so it can hit itself if it has gained flying; the static
// is Thorn Elemental's (CR 510.1c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "822cecd9-f93e-4fd4-a496-9bec653b4099",
		Name:         "Tornado Elemental",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Layer: game.Layer6Ability,
			Label: "You may have this creature assign its combat damage as though it weren't blocked.",
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.AssignsAsThoughUnblocked = true
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(
				effects.WhenThisEnters("Tornado Elemental — it deals 6 damage to each creature with flying", func(g *game.Game, item *game.StackItem) error {
					return effects.DamageEachMatching(effects.NewContext(g, item), effects.And(effects.Creature(), effects.HasKeyword("flying")), 6)
				}),
				game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 6, Partial: true, OnlyKeyword: "flying"}}),
		},
	})
}
