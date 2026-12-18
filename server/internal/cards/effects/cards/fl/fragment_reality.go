package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fragment Reality — Instant {W} (Alchemy: Kamigawa, S82 GAP7 f205, #6479):
//
//	"Exile target nontoken artifact, creature, or enchantment an opponent
//	 controls. Its controller puts a random creature card with lesser mana
//	 value from their library onto the battlefield tapped."
//
// The permanent's controller and mana value are read as the spell resolves,
// before the exile (last-known information for the second sentence, CR
// 608.2h). Then that player puts a creature card with a lower mana value,
// chosen at random from their library by the keyed pick stream, onto the
// battlefield tapped under their own control; nothing when none has one.
// The second step waits for the exile's own questions.
//
// No simplification.
const fragmentRealityStep = "fragment-reality/exiled"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "b48f0a55-1110-49c9-bac2-678ca5ef61fb",
		Name:         "Fragment Reality",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove, RemovesByExile: true},
		Targets: effects.TargetPermanent("target nontoken artifact, creature, or enchantment an opponent controls",
			effects.Not(effects.IsTokenPredicate()), effects.Or(effects.Artifact(), effects.Creature(), effects.Enchantment()), effects.OpponentControls()),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				legal := ctx.LegalTargets()
				if len(legal) == 0 {
					return nil
				}
				c, ok := ctx.Game.LookupCardForEffect(legal[0].ID)
				if !ok {
					return nil
				}
				ctx.RecordStep(fragmentRealityStep, []uuid.UUID{c.Controller}, c.ManaValue())
				return effects.ExileTarget{Target: legal[0].ID}.Apply(ctx)
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				rec := ctx.StepRecord(fragmentRealityStep)
				if len(rec.IDs) == 0 || len(rec.Ns) == 0 {
					return nil
				}
				who, mv := rec.IDs[0], rec.Ns[0]
				ids := effects.RandomLibraryCards(ctx, who, func(c game.Card) bool {
					v, ok := c.ParsedManaValue()
					return c.IsCreature() && ok && v < mv
				}, 1)
				if len(ids) == 0 {
					return nil
				}
				return ctx.Game.PutCardsFromLibraryOntoBattlefieldKeyedForEffect(ids, game.LibraryEntryOptions{Controller: who, Tapped: true}, game.KeyedTail{})
			}),
		),
	})
}
