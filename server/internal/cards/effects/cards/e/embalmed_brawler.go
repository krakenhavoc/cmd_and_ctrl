package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Embalmed Brawler — Creature — Zombie {2}{B}, 2/2 (Legions, S82 gap batch
// d032, #5609):
//
//	"Amplify 1 (As this creature enters, put a +1/+1 counter on it for each
//	 Zombie card you reveal in your hand.)
//	 Whenever this creature attacks or blocks, you lose 1 life for each +1/+1
//	 counter on it."
//
// The count is read as the ability resolves from the Brawler as it last existed
// (CR 608.2h). Blocking triggers once however many creatures it blocks (CR
// 509.3a, SelfBlocksOnce).
//
// No simplification.
func init() {
	const label = "Embalmed Brawler — you lose 1 life for each +1/+1 counter on it"
	effects.Register(effects.Spec{
		OracleID:     "42e95ad5-c10a-46fe-ab97-c7a734138586",
		Name:         "Embalmed Brawler",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.Amplify("Embalmed Brawler", 1, "Zombie")},
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventAttack, game.EventBlock}, effects.ThisAttacksOrBlocks, label,
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					info, ok := ctx.SourcePermanent()
					if !ok {
						return nil
					}
					return effects.GainLife{Player: item.Controller, Amount: -info.Counters[game.CounterPlusOne]}.Apply(ctx)
				}),
		},
	})
}
