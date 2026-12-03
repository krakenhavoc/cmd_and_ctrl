package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Niko, Spark of Victory — Legendary Creature — Human Wizard {1}{W}{U},
// 2/4 (Unknown Event playtest, gap7 f046, #6479):
//
//	"When Niko enters, create X Shard tokens, where X is the number of other
//	 creatures you control. (They're enchantments with "{2}, Sacrifice this
//	 token: Scry 1, then draw a card.")
//	 {4}, {T}: Exile another target creature until target Shard leaves the
//	 battlefield. This ability costs {3} less to activate if it targets a
//	 creature you control."
//
// X is counted as the trigger resolves (CR 608.2h). The activated ability
// has two target clauses; it exiles the creature until the Shard, as an
// object (Calix, Destiny's Hand's UntilLeaves), leaves, and does nothing if
// either target is gone by resolution (CR 608.2b). The discount is a
// self cost modifier that reads the announced targets (CR 601.2f).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "82f97388-b3cb-40c5-a3a3-d0d8221fe25b",
		Name:         "Niko, Spark of Victory",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Niko, Spark of Victory — create X Shard tokens, where X is the number of other creatures you control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					n := effects.CountYouControl(ctx, effects.Creature())
					if c, ok := g.LookupCardForEffect(item.SourceCardID); ok && effects.OnBattlefield(g, item.SourceCardID) && c.IsCreature() {
						n--
					}
					return effects.CreateToken{Template: effects.ShardToken(), N: max(n, 0)}.Apply(ctx)
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label: "{4}, {T}: Exile another target creature until target Shard leaves the battlefield. This ability costs {3} less to activate if it targets a creature you control.",
			Cost:  effects.Plus(effects.ManaCost("{4}"), effects.TapCost()),
			CostModifiers: []game.CostModifier{
				effects.CostsLessIfItTargets(3, "This ability costs {3} less to activate if it targets a creature you control.", effects.And(effects.Creature(), effects.YouControl())),
			},
			Targets: effects.Clauses(
				effects.Another(effects.TargetCreature("another target creature")),
				effects.TargetPermanent("target Shard", effects.HasSubtype("Shard"))),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				creature, okA := ctx.ClauseTarget(0)
				shard, okB := ctx.ClauseTarget(1)
				if !okA || !okB {
					return nil
				}
				ref, ok := g.PermanentRefForEffect(shard.ID)
				if !ok {
					return nil
				}
				return effects.ExileUntil{
					Target:      creature.ID,
					UntilLeaves: ref,
					Label:       "Niko, Spark of Victory — returns when the Shard leaves the battlefield",
				}.Apply(ctx)
			},
		}},
	})
}
