package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Locus Cobra — Creature — Phyrexian Snake {1}{G}, 1/1 (Unknown Event playtest,
// gap7 f062, #6479):
//
//	"Landfall — Whenever a land enters the battlefield under your control, add
//	 one mana of any color. If it was a Locus or Sphere land, put a +1/+1
//	 counter on Locus Cobra."
//
// Lotus Cobra's landfall mana, then the counter when the land that entered was a
// Locus or a Sphere. "It was" is the land as it last existed (CR 608.2h): the
// trigger reads the entering land's subtypes at resolution through the lookup
// that falls back to its last-known record, so a Locus that has since left still
// counts. The counter goes on the Cobra only while it is still the same permanent.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "21c66372-8ae8-447c-92df-b56c9ffebd43",
		Name:         "Locus Cobra",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.LandfallPaying("Locus Cobra — add one mana of any color; if it was a Locus or Sphere land, put a +1/+1 counter on this creature",
				game.LandfallPayoff{Mana: 1},
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.AddMana{Produced: "{W|U|B|R|G}"}).Apply(ctx); err != nil {
						return err
					}
					land, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
					if !ok || !(land.HasSubtype("Locus") || land.HasSubtype("Sphere")) {
						return nil
					}
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					return effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
				}),
		},
	})
}
