package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Living Artifact — Enchantment — Aura {G} (Limited Edition Alpha, S82 OLD batch 895, #5642):
//
//	"Enchant artifact
//	 Whenever you're dealt damage, put that many vitality counters on this Aura.
//	 At the beginning of your upkeep, you may remove a vitality counter from this Aura. If you do,
//	 you gain 1 life."
//
// "You" is the Aura's controller, not the artifact's. Each time they are dealt damage (combat or
// not) is one trigger, putting the total from every source on the Aura. The upkeep trigger asks as it resolves;
// removing the counter is the doing, so an Aura with none, or one that has gone, gains nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4ff9af56-ac18-4966-9e48-183e1ca1c2d0",
		Name:         "Living Artifact",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPermanent(effects.Artifact()),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{
			effects.WithAtBatchEnd(effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Amount > 0 && ev.Target == source.Controller
			}, "Living Artifact — put that many vitality counters on it",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil || !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					return effects.AddCounter{Target: item.SourceCardID, Kind: "vitality", N: item.Trigger.Event.Amount}.Apply(effects.NewContext(g, item))
				}), effects.ThatMuchDamage()),
			effects.Optional(effects.AtYourUpkeep("Living Artifact — you may remove a vitality counter from it; if you do, you gain 1 life",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					if c, ok := effects.BattlefieldCardForEffect(g, item.SourceCardID); !ok || c.Counters["vitality"] <= 0 {
						return nil
					}
					ctx := effects.NewContext(g, item)
					if err := (effects.AddCounter{Target: item.SourceCardID, Kind: "vitality", N: -1}).Apply(ctx); err != nil {
						return err
					}
					return effects.GainLife{Player: item.Controller, Amount: 1}.Apply(ctx)
				}), "Living Artifact — remove a vitality counter to gain 1 life?"),
		},
	})
}
