package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stone-Tongue Basilisk — Creature — Basilisk {4}{G}{G}{G}, 4/5 (Odyssey, #5613):
//
//	"Whenever this creature deals combat damage to a creature, destroy that
//	 creature at end of combat.
//	 Threshold — As long as there are seven or more cards in your graveyard, all
//	 creatures able to block this creature do so."
//
// The first ability records the damaged creature as the object it was (CR 400.7)
// and schedules its destruction at the beginning of the end of combat step
// (CR 511.2), only if it is still that object on the battlefield. The second is
// Lure's requirement (CR 509.1c) on this creature alone, applied only while the
// controller's graveyard holds seven or more cards, read live on every recompute.
//
// No simplification.
func init() {
	const label = "Stone-Tongue Basilisk — destroy that creature at end of combat"
	effects.Register(effects.Spec{
		OracleID:     "c38efbe5-7ace-41fa-b874-72e3702a833c",
		Name:         "Stone-Tongue Basilisk",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches:   []game.EventKind{game.EventDealDamage},
			AppliesTo: effects.ThisDealtCombatDamageToACreature,
			Key:       label,
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
				item := game.NewTriggeredItem(source, label)
				item.Params.Object = effects.DamagedCreatureRef(g, ev.Target)
				return item
			},
			Effect: effects.ScheduleDestroyRecordedObjectAtEndOfCombat(label),
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.BlockRequirementWhere(game.BlockRequirementLure,
				func(target *game.Card, g *game.Game, source *game.Card) bool {
					return target.InstanceID == source.InstanceID && effects.FraThresholdMet(g, source.Controller)
				}), "Threshold — All creatures able to block this creature do so while there are seven or more cards in your graveyard."),
		},
	})
}
