package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sosuke, Son of Seshiro — Legendary Creature — Snake Warrior {2}{G}{G}, 3/4
// (Champions of Kamigawa, #5603):
//
//	"Other Snake creatures you control get +1/+0.
//	 Whenever a Warrior you control deals combat damage to a creature, destroy
//	 that creature at end of combat."
//
// The anthem is Seshiro's tribal row. The trigger fires once per Warrior and
// creature damaged, records the creature as the object it was and destroys it
// in the end of combat step (Rock Basilisk's delayed destruction); a creature
// that has left, or come back as a new object, is not destroyed (CR 400.7).
// "Warrior" reads through a text change (CR 612.2).
func init() {
	const label = "Sosuke, Son of Seshiro — destroy that creature at end of combat"
	effects.Register(effects.Spec{
		OracleID:     "54856e0f-3264-4f56-a7e0-0160a7b07e3d",
		Name:         "Sosuke, Son of Seshiro",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Snake"}, Others: true, YoursOnly: true}, 1, 0),
		},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Amount <= 0 {
					return false
				}
				dealer, ok := g.LookupCardForEffect(ev.Source)
				if !ok || dealer.Controller != source.Controller || !dealer.IsCreature() ||
					!dealer.HasSubtypeWord(source.TextSubtype("Warrior")) {
					return false
				}
				victim, ok := g.LookupCardForEffect(ev.Target)
				return ok && victim.IsCreature()
			},
			Key: label,
			Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
				item := game.NewTriggeredItem(source, label)
				item.Params.Object = effects.DamagedCreatureRef(g, ev.Target)
				return item
			},
			Effect: effects.ScheduleDestroyRecordedObjectAtEndOfCombat(label),
		}},
	})
}
