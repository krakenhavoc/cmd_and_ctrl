package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Trickery Charm — Instant {U} (Onslaught, #5610):
//
//	"Choose one —
//	 • Target creature gains flying until end of turn.
//	 • Target creature becomes the creature type of your choice until end of
//	   turn.
//	 • Look at the top four cards of your library, then put them back in any
//	   order."
//
// Three bullets, each its own target clause (Abzan Charm's shape). The second
// asks for the type as the spell resolves (#2382, Tribal Unity's prompt) and
// the target keeps only that creature type until end of turn, Wild Shape's
// layer-4 set (CR 205.1a; its other card types stay). The third is Aven
// Fateshaper's look-and-reorder of four.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bb97f7c6-6a75-4f4e-b74e-c57ce98a08fc",
		Name:         "Trickery Charm",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeWithPurpose(effects.ModeDoing("Target creature gains flying until end of turn.",
				effects.TargetCreature("target creature"),
				effects.RfCreatureBModeTargetDoes(func(ctx *effects.Context, id uuid.UUID) error {
					return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"flying"}, Label: "Trickery Charm — flying until end of turn"}.Apply(ctx)
				})), effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "flying"))),
			effects.ModeDoing("Target creature becomes the creature type of your choice until end of turn.",
				effects.TargetCreature("target creature"),
				func(item *game.StackItem, ctx *effects.Context, occ int) error {
					if _, ok := effects.ModeTarget(ctx, occ); !ok {
						return nil
					}
					effects.ChooseCreatureTypeTail(ctx.Game, item.Controller, item.SourceCardID, "Trickery Charm — choose a creature type",
						ctx.ItemTail(trickeryCharmTypeChosen))
					return nil
				}),
			effects.ModeWithPurpose(effects.ModeDoing("Look at the top four cards of your library, then put them back in any order.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.LookAtTop{N: 4}.Apply(ctx)
				}), game.Purpose{Answers: game.AnswerValue}),
		),
	})
}

// trickeryCharmTypeChosen makes the spell's target that creature type until
// end of turn. An on-disk key.
var trickeryCharmTypeChosen = effects.CreatureTypeChosen("then/trickery-charm-type-chosen", func(ctx *effects.Context, t string, _ game.TailOutcome) error {
	id, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return effects.UntilEndOfTurn(ctx, id, nil, "Trickery Charm — becomes a "+t, game.SetCreatureTypesMod(t))
})
