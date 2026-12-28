package cardsbl

import (
	"unicode"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bloodletter — Creature — Zombie {2}{B}, 2/3 (Unhinged, S82 f161, #6479):
//
//	"When the names of three or more nonland permanents begin with the same
//	 letter, sacrifice this creature. If you do, it deals 2 damage to each
//	 creature and each player."
//
// A CR 603.8 state trigger over the whole battlefield: any three nonland
// permanents, whoever controls them, whose names start with the same letter
// (case ignored; the first letter of the name, CR 123.6d). It goes on the
// stack once while the state holds and again only after it has resolved and
// the state still holds. The damage is the Bloodletter's, read as it last
// existed, and happens only if the sacrifice did.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4a1e67ff-344b-4d58-88d1-bdd4bf1a611b",
		Name:         "Bloodletter",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 2, Partial: true}},
		Triggered: []game.TriggeredAbility{
			effects.WhenState("Bloodletter — sacrifice this creature; if you do, it deals 2 damage to each creature and each player",
				func(g *game.Game, _ *game.Card, controller uuid.UUID) bool {
					first := map[rune]int{}
					for i := range g.Battlefield.Cards {
						c := &g.Battlefield.Cards[i]
						if !g.SeesForEffect(controller, c) {
							continue
						}
						if c.IsLand() {
							continue
						}
						for _, r := range c.Effective().Name {
							if unicode.IsLetter(r) {
								first[unicode.ToLower(r)]++
								if first[unicode.ToLower(r)] >= 3 {
									return true
								}
								break
							}
						}
					}
					return false
				},
				effects.SacrificeThisThen("then/bloodletter-damage", func(ctx *effects.Context) error {
					return effects.ThisDealsDamageToEachCreatureMatchingAndEachPlayer(effects.Creature(), 2)(ctx.Game, ctx.Item)
				})),
		},
	})
}
