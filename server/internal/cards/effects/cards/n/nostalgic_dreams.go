package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nostalgic Dreams — Sorcery {G}{G} (Torment, #5612):
//
//	"As an additional cost to cast this spell, discard X cards.
//	 Return X target cards from your graveyard to your hand. Exile
//	 Nostalgic Dreams."
//
// Firestorm's cost (DiscardXCost: the X announced with the cast is the
// number of cards discarded as the spell is cast, CR 601.2f) and its X
// targets, here cards in the caster's graveyard. The targets are chosen
// before the cost is paid, so the discarded cards are not among them
// (CR 601.2c, 601.2h). On resolution each target still in the graveyard returns to hand (CR
// 608.2b), then the spell exiles itself instead of going to the graveyard.
//
// No simplification.
func init() {
	targets := effects.TargetCardInGraveyard("X target cards in your graveyard", effects.YouOwn())
	targets.CountFromX = true
	effects.Register(effects.Spec{
		OracleID:       "fabbc474-682c-4565-861c-d41de05abb8f",
		Name:           "Nostalgic Dreams",
		Completeness:   effects.CompletenessFull,
		AdditionalCost: effects.DiscardXCost(),
		Targets:        targets,
		Purpose:        game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				if err := (effects.ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneHand}).Apply(ctx); err != nil {
					return err
				}
			}
			return effects.ExileTarget{Target: item.SourceCardID}.Apply(ctx)
		},
	})
}
