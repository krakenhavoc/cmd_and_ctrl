package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Flash Foliage — Instant {2}{G} (Dissension, S82 OLD gap d071, #5598):
//
//	"Cast this spell only during combat after blockers are declared.
//	 Create a 1/1 green Saproling creature token that's blocking target creature
//	 attacking you.
//	 Draw a card."
//
// Mirror Match's blocking token (TokenGroup.Blocking: the token enters blocking
// the target, CR 508.5a/509.1's "enters blocking", and never "blocks" for
// triggers that read the declaration). Castable from the declare blockers step
// until combat ends, which is "during combat after blockers are declared"; the
// target must be an attacking creature that attacks its caster (not a
// planeswalker of theirs). The draw follows the token (the keyed tail), and if
// the target is illegal the whole spell does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ee79b00d-9b2a-454d-a20c-edb073ef69cf",
		Name:         "Flash Foliage",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1, Draws: 1, Answers: game.AnswerMakesBlocker},
		Targets: effects.TargetCreature("target creature attacking you", func(_ *game.Game, caster uuid.UUID, c game.Card) bool {
			return caster != uuid.Nil && c.AttackingTarget == caster
		}),
		CastCondition: func(g *game.Game, caster uuid.UUID, c game.Card) bool {
			return effects.OldB681AfterBlockersAreDeclared(g, caster, c.InstanceID)
		},
		CastConditionLabel: "Cast this spell only during combat after blockers are declared.",
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
				Controller: ctx.Controller(),
				Source:     ctx.Source(),
				Groups:     []game.TokenGroup{{Template: ctx.TextToken(effects.TokenCard("1/1 green Saproling")), Count: 1, Blocking: id}},
			}, ctx.ItemTail(flashFoliageDraw))
		},
	})
}

var flashFoliageDraw = effects.CardTail("then/s82-old-d071-flash-foliage-draw", func(ctx *effects.Context, _ game.TailOutcome) error {
	return effects.DrawCards{Player: ctx.Controller(), N: 1}.Apply(ctx)
})
