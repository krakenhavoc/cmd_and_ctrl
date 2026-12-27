package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Penregon Besieged — Enchantment {1}{B} (Alchemy: The Brothers' War, S82
// GAP7 f118, #6479):
//
//	"At the beginning of your end step, choose a creature with the least
//	 toughness among creatures your opponents control. It perpetually gets
//	 -1/-1.
//	 When your opponents control no creatures, sacrifice Penregon Besieged."
//
// The creature is chosen as the trigger resolves, by you, from the creatures
// opponents control tied for the least toughness; a lone one is not asked.
// The second ability is a state trigger (CR 603.8): it triggers once whenever
// no opponent controls a creature.
//
// No simplification.
var penregonBesiegedPick = effects.Gap7ChooseAmong("choose-cards/gap7-f118-penregon-besieged-shrink",
	"Penregon Besieged — choose a creature with the least toughness among creatures your opponents control; it perpetually gets -1/-1",
	game.ZoneBattlefield,
	func(g *game.Game, item *game.StackItem) []uuid.UUID {
		var ids []uuid.UUID
		least := 0
		for _, c := range g.BattlefieldCardsForEffect() {
			if !c.IsCreature() || !g.IsOpponent(item.Controller, c.Controller) {
				continue
			}
			t := c.CurrentToughness()
			switch {
			case len(ids) == 0 || t < least:
				ids, least = []uuid.UUID{c.InstanceID}, t
			case t == least:
				ids = append(ids, c.InstanceID)
			}
		}
		return ids
	},
	func(g *game.Game, id uuid.UUID) error {
		return g.PerpetuallyModifyForEffect(id, "Penregon Besieged", game.ModifyPTMod(-1, -1))
	})

func init() {
	effects.Register(effects.Spec{
		OracleID:     "2c483e01-7e07-46f3-be41-0dd987b76b5b",
		Name:         "Penregon Besieged",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Penregon Besieged — choose a creature with the least toughness among creatures your opponents control; it perpetually gets -1/-1", penregonBesiegedPick),
			effects.WhenState("Penregon Besieged — sacrifice it when your opponents control no creatures", func(g *game.Game, source *game.Card, controller uuid.UUID) bool {
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.IsCreature() && g.IsOpponent(controller, c.Controller) {
						return false
					}
				}
				return true
			}, effects.SacrificeThisIfStillOnBattlefield),
		},
	})
}
