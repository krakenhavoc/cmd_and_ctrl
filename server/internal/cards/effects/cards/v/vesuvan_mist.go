package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vesuvan Mist — Instant {1}{U} (Alchemy: Dominaria; S82 GAP8 batch g061,
// seam S8-34, #6479):
//
//	"Kicker {1}{B}
//	 Return target nontoken, nonland permanent to its owner's hand. If this
//	 spell was kicked, conjure a duplicate of that card into your hand. It
//	 perpetually gains prismatic."
//
// The return is a keyed bounce, and a kicked spell (CR 702.33d) hangs the
// duplicate on its tail. "That card" is the card the permanent was, wherever
// the return left it (a commander its owner sent to the command zone is
// still that card); its duplicate (S7-13) carries prismatic (S8-34). A
// spell whose target is illegal as it resolves does nothing (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:      "994342ec-9e03-4b67-aa62-ef67d08b12ce",
		Name:          "Vesuvan Mist",
		Completeness:  effects.CompletenessFull,
		OptionalCosts: []game.AdditionalCost{effects.Kicker("{1}{B}")},
		Targets:       effects.TargetPermanent("target nontoken, nonland permanent", effects.Not(effects.IsTokenPredicate()), effects.Nonland()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				// The kicker is read here, off the resolving spell; the
				// keyed tail runs only for a kicked one.
				if !ctx.WasKicked() {
					return effects.BounceToHand{Target: t.ID}.Apply(ctx)
				}
				return effects.BounceToHand{Target: t.ID, ThenTail: effects.WithCarry(ctx.ItemTail(vesuvanMistKicked), t.ID)}.Apply(ctx)
			}
			return nil
		},
	})
}

// vesuvanMistKicked is "If this spell was kicked, conjure a duplicate of
// that card into your hand. It perpetually gains prismatic.", queued only
// for a kicked spell. An on-disk key.
var vesuvanMistKicked = effects.CardTail("s82-gap8-g061/vesuvan-mist-kicked", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	_, err := effects.ConjureDuplicatesWithPrismatic(ctx, ctx.Controller(), game.ZoneHand, o.Tail.Carry[0])
	return err
})
