package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cosmic Sovereign — Creature — Dragon {3}{R}{R}, 3/4 (Alchemy: Edge of
// Eternities remix, S82 GAP7 f204, #6479):
//
//	"Flying, haste
//	 {R}: This creature gets +1/+0 until end of turn.
//	 At the beginning of combat on your turn, conjure a random creature card
//	 with mana value X onto the battlefield, where X is this creature's power.
//	 That creature gains haste. Exile it at the beginning of the next end step."
//
// X is this creature's power as the trigger resolves, or as it last existed
// (CR 608.2h) if it has gone. The creature is a random card of the C2 catalog
// (S7-17, game/random_catalog_card.go); it gains haste for the turn, which is as
// long as it stays, since it is exiled at the beginning of the next end step
// (this turn's), a delayed trigger naming it. With no catalog creature of that
// mana value nothing is conjured.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "eb3fe794-b763-4121-b165-25e33f316ec6",
		Name:            "Cosmic Sovereign",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "haste"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}: This creature gets +1/+0 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1}},
			Cost:    effects.ManaCost("{R}"),
			Effect:  effects.ThisGetsUntilEndOfTurn(1, 0, "Cosmic Sovereign — +1/+0 until end of turn"),
		}},
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfYourCombat("Cosmic Sovereign — conjure a random creature card with mana value X onto the battlefield, where X is this creature's power; it gains haste; exile it at the beginning of the next end step",
				cosmicSovereignConjure),
		},
	})
}

func cosmicSovereignConjure(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	info, ok := g.PermanentForEffect(ref)
	if !ok {
		return nil
	}
	ids, err := effects.ConjureRandomCardFor(ctx, ctx.Controller(), game.ZoneBattlefield, false, effects.RandomCreatureWithManaValue(info.Power))
	if err != nil || len(ids) == 0 {
		return err
	}
	for _, id := range ids {
		if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"haste"}, Label: "Cosmic Sovereign — haste"}).Apply(ctx); err != nil {
			return err
		}
	}
	return effects.ScheduleDelayedTrigger{
		Label: "Cosmic Sovereign — exile the conjured creature",
		Cards: ids,
		Body:  effects.ExileListedCardsBody,
	}.Apply(ctx)
}
