package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spirit Loop — Enchantment — Aura {1}{W} (Time Spiral, #5596):
//
//	"Enchant creature you control
//	 Whenever enchanted creature deals damage, you gain that much life.
//	 When this Aura is put into a graveyard from the battlefield, return it to
//	 its owner's hand."
//
// Spirit Link's trigger (any damage the enchanted creature deals, combat or not,
// to anyone, "that much" being the damage actually dealt) on an Aura that can be
// put only on your own creature, and Brilliant Halo's return: the trigger watches
// the Aura's own move from the battlefield to a graveyard however it got there
// (its creature died, it was destroyed, it fell off as a state-based action). A
// Loop that has left the graveyard before the trigger resolves stays where it is.
// The life goes to the Aura's controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6edf5767-10d3-40b0-bfce-daa8633888f6",
		Name:         "Spirit Loop",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(effects.YouControl()),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{
			{
				Watches: []game.EventKind{game.EventDealDamage},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return ev.Amount > 0 && source.IsAttachedTo(ev.Source)
				},
				Key:        "Spirit Loop — gain that much life",
				AtBatchEnd: effects.ThatMuchDamageDealtAtLeast(1),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.GainLife{Player: item.Controller, Amount: item.Trigger.Event.Amount}.Apply(effects.NewContext(g, item))
				},
			},
			effects.WhenThisDies("Spirit Loop — return it to its owner's hand", effects.ReturnThisCardFromYourGraveyardToHand),
		},
	})
}
