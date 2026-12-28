package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rite of Passage — Enchantment {2}{G} (Secret Lair Drop):
//
//	"Whenever a creature you control is dealt damage, put a +1/+1 counter on it. (It
//	 must survive the damage to get the counter.)"
//
// One trigger per damaged creature and damage instance (the AtBatchEnd of Fungusaur's
// enrage: damage from two sources at once is one trigger, CR 120.3, 510.2, 603.2c), for
// any creature its controller controls as the damage is dealt, noncombat damage
// included. As the ability resolves the counter goes on that creature only if it is
// still on the battlefield as the same object (CR 400.7): a creature that died to the
// damage gets nothing.
//
// No simplification.
func init() {
	const label = "Rite of Passage — put a +1/+1 counter on it"
	effects.Register(effects.Spec{
		OracleID:     "4b8d7d30-a97f-4169-a860-02783ca622ea",
		Name:         "Rite of Passage",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventDealDamage || ev.Amount <= 0 || ev.Target == uuid.Nil {
					return false
				}
				if !effects.OnBattlefield(g, ev.Target) {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.Target)
				return ok && c.IsCreature() && c.Controller == source.Controller
			},
			Key:        label,
			AtBatchEnd: effects.ThatMuchDamage(),
			Build:      effects.BuildPinnedToEventTarget(label),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, here := ctx.EventTargetHere()
				if !here {
					return nil
				}
				return effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
			},
		}},
	})
}
