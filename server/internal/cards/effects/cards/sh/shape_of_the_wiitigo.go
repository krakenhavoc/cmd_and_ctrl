package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shape of the Wiitigo — Enchantment — Aura {3}{G}{G}{G} (Coldsnap, S82
// OLD batch 568, #5597):
//
//	"Enchant creature
//	 When this Aura enters, put six +1/+1 counters on enchanted creature.
//	 At beginning of your upkeep, put a +1/+1 counter on enchanted creature
//	 if it attacked or blocked since your last upkeep. Otherwise, remove a
//	 +1/+1 counter from it."
//
// "Enchanted creature" is the creature the Aura is attached to as each
// ability resolves (EnchantedCreatureAsItResolves); with the Aura gone or
// unattached nothing happens. "Since your last upkeep" is read off the event
// log as the upkeep ability resolves (AttackedOrBlockedSinceYourLastUpkeep):
// it spans the other players' turns, counts only that creature's own
// attacks and blocks since it last entered (CR 400.7), and does not care
// whether this Aura was on it at the time. The choice between the halves is
// one instruction, not an intervening "if" (CR 603.4 names only "When/
// Whenever/At ..., if"). A creature with no +1/+1 counter loses none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "16950554-0e39-4705-aab4-7a8734771844",
		Name:         "Shape of the Wiitigo",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Shape of the Wiitigo — put six +1/+1 counters on enchanted creature", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				host, ok := effects.EnchantedCreatureAsItResolves(ctx)
				if !ok {
					return nil
				}
				return effects.AddCounter{Target: host, Kind: game.CounterPlusOne, N: 6}.Apply(ctx)
			}),
			effects.AtYourUpkeep("Shape of the Wiitigo — put a +1/+1 counter on enchanted creature if it attacked or blocked since your last upkeep, otherwise remove one", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				host, ok := effects.EnchantedCreatureAsItResolves(ctx)
				if !ok {
					return nil
				}
				if effects.AttackedOrBlockedSinceYourLastUpkeep(g, host, item.Controller) {
					return effects.AddCounter{Target: host, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
				}
				if effects.CounterCountOn(g, host, game.CounterPlusOne) <= 0 {
					return nil
				}
				return effects.AddCounter{Target: host, Kind: game.CounterPlusOne, N: -1}.Apply(ctx)
			}),
		},
	})
}
