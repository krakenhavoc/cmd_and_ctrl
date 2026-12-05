package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jaheira, Heroic Harper — Legendary Creature — Human Elf Druid {1}{G}{W},
// 3/4 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f139, #6479), a specialized Jaheira,
// Harper Emissary (S7-07):
//
//	"Hexproof from artifacts and enchantments
//	 When this creature specializes, destroy up to one target artifact or
//	 enchantment. Put a +1/+1 counter on each of up to two other target
//	 creatures."
//
// The trigger watches the specialization (WhenThisSpecializes): it is
// put on the stack when the card specializes, whichever zone it was in, with
// its targets chosen then (CR 603.3d). Each other creature picked (any
// controller) that is still legal as it resolves gets a +1/+1 counter
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2ec14744-e633-4939-8047-7db447059fe8",
		Name:            "Jaheira, Heroic Harper",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"hexproof from artifacts", "hexproof from enchantments"},
		Triggered: []game.TriggeredAbility{
			effects.Gap7SpecializedJaheira("Jaheira, Heroic Harper — destroy up to one target artifact or enchantment; put a +1/+1 counter on each of up to two other target creatures",
				effects.Clauses(effects.Gap7UpToOneArtifactOrEnchantment(),
					effects.Another(effects.TargetCreature("up to two other target creatures").WithCount(0, 2))),
				func(ctx *effects.Context) error {
					for _, t := range ctx.ClauseTargets(1) {
						if !ctx.IsTargetLegal(t) {
							continue
						}
						if err := (effects.AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
