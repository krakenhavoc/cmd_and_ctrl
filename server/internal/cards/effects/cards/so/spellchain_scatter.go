package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spellchain Scatter — Instant {R} (Alchemy: Dominaria United, set ydmu; S82
// GAP7 batch f184, #6479):
//
//	"Kicker {U}
//	 When you next cast an instant or sorcery spell this turn, conjure a
//	 duplicate of that spell into your hand. If this spell wasn't kicked,
//	 discard the duplicate at the beginning of your next end step."
//
// A CR 603.7 delayed trigger (WhenYouNextCast's shape) that fires on the first
// instant or sorcery its controller casts this turn. It conjures a duplicate
// (S7-13) of that spell's card into the hand; an unkicked Scatter schedules the
// discard of the duplicate (if it is still in the hand) at the beginning of the
// controller's next end step, a kicked one lets it stay. Whether the Scatter was
// kicked is read as it resolves and rides the delayed trigger as data.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "aae9c4e3-8816-4998-8f36-18f0c669f5cb",
		Name:          "Spellchain Scatter",
		Completeness:  effects.CompletenessFull,
		Purpose:       game.Purpose{Answers: game.AnswerValue},
		OptionalCosts: []game.AdditionalCost{effects.Kicker("{U}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			kicked := 0
			if ctx.WasKicked() {
				kicked = 1
			}
			return effects.DelayedOnEvent{
				Label:      "Spellchain Scatter — conjure a duplicate of that spell into your hand",
				On:         []game.EventKind{game.EventCast},
				Condition:  effects.YouNextCastCondition,
				CondParams: game.EffectParams{Filter: game.CastFilter{Types: []string{"Instant", "Sorcery"}}},
				Body:       spellchainScatterBody,
				Params:     game.EffectParams{Amount: kicked},
			}.Apply(ctx)
		},
	})
}

// spellchainScatterBody conjures the duplicate of the spell that was cast
// (the delayed trigger's payload); N is 1 when the Scatter was kicked. An
// on-disk key.
var spellchainScatterBody = game.SimpleDelayedBody("s82-gap7-f184/spellchain-scatter-duplicate", func(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	spells := ctx.PayloadCards()
	if len(spells) == 0 {
		return nil
	}
	n := 1
	if item.Params.Amount == 1 {
		n = 0
	}
	_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneHand, effects.WithN(ctx.Tail(spellchainScatterScheduled), n), spells[0])
	return err
})

// spellchainScatterScheduled schedules the discard of the duplicate when the
// Scatter wasn't kicked (N is 1). An on-disk key.
var spellchainScatterScheduled = effects.CardTail("s82-gap7-f184/spellchain-scatter-scheduled", func(ctx *effects.Context, o game.TailOutcome) error {
	if o.Tail.N != 1 || len(o.IDs) == 0 {
		return nil
	}
	return effects.ScheduleDelayedTrigger{
		Label:              "Spellchain Scatter — discard the duplicate",
		ControllerTurnOnly: true,
		Cards:              o.IDs,
		Body:               spellchainScatterDiscard,
	}.Apply(ctx)
})

// spellchainScatterDiscard discards the listed duplicate if it is still in
// its controller's hand. An on-disk key.
var spellchainScatterDiscard = game.SimpleDelayedBody("s82-gap7-f184/spellchain-scatter-discard", func(g *game.Game, item *game.StackItem) error {
	inHand := map[uuid.UUID]bool{}
	for _, id := range effects.AllHandCardIDs(g, item.Controller) {
		inHand[id] = true
	}
	var ids []uuid.UUID
	for _, ref := range item.Targets {
		if ref.Kind == game.TargetCard && inHand[ref.ID] {
			ids = append(ids, ref.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return g.DiscardCardsKeyedForEffect(item.Controller, ids, item.SourceCardID, game.KeyedTail{})
})
