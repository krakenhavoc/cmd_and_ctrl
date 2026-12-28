package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Foul Renewal — Instant {3}{B} (Dragons of Tarkir):
//
//	"Return target creature card from your graveyard to your hand. Target
//	 creature gets -X/-X until end of turn, where X is the toughness of the card
//	 returned this way."
//
// X is the toughness the card has in the graveyard (a * by its own ability, CR 208.2a)
// and only counts when the card really reached the hand: with the first target
// gone nothing is returned and the second target gets -0/-0. The two targets are
// separate clauses (CR 115.1); the creature may be any creature, the returned
// card is in the graveyard when it is chosen so it is never that one.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6beaf310-c623-4ab6-a0d3-f4c8221f255b",
		Name:         "Foul Renewal",
		Completeness: effects.CompletenessFull,
		Targets: effects.Clauses(
			effects.TargetCardInGraveyard("target creature card from your graveyard", effects.YouOwn(), effects.Creature()),
			effects.TargetCreature("target creature"),
		),
		Purpose:   effects.WithAnswers(effects.ForTargets(effects.HarmUntilEOT(1, 0, 0)), game.AnswerRemove),
		OnResolve: foulRenewalResolve,
	})
}

func foulRenewalResolve(_ *game.StackItem, ctx *effects.Context) error {
	toughness := 0
	var ids []uuid.UUID
	if t, ok := ctx.ClauseTarget(0); ok && t.Kind == game.TargetCard {
		if card, found := ctx.Game.LookupCardForEffect(t.ID); found {
			toughness = max(ctx.Game.ToughnessAnywhereForEffect(card), 0)
			ids = append(ids, t.ID)
		}
	}
	return effects.ReturnToHandThen(ctx.Game, ids, effects.WithN(ctx.ItemTail(foulRenewalReturned), toughness))
}

// foulRenewalReturned is the -X/-X, X the toughness of a card that reached a
// hand. An on-disk key: never renamed, never reused.
var foulRenewalReturned = effects.CardTail("foul-renewal/returned", func(ctx *effects.Context, o game.TailOutcome) error {
	x := 0
	if len(o.IDs) > 0 {
		x = o.Tail.N
	}
	t, ok := ctx.ClauseTarget(1)
	if !ok || t.Kind != game.TargetCard {
		return nil
	}
	return effects.BoostUntilEOT{Target: t.ID, Power: -x, Toughness: -x, Label: "Foul Renewal — -X/-X until end of turn"}.Apply(ctx)
})
