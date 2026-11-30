package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Whirling Dervish — Creature — Human Monk {G}{G}, 1/1 (Legends, S82 OLD batch 873, #5639):
//
//	"Protection from black
//	 At the beginning of each end step, if this creature dealt damage to an
//	 opponent this turn, put a +1/+1 counter on it."
//
// An intervening "if" (CR 603.4): checked as each end step begins and again as
// the trigger resolves, against this very object's damage record this turn
// (CR 400.7). "Each end step" is every player's.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "43f89524-4b22-4707-9aba-6eb4c01d75dc",
		Name:            "Whirling Dervish",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"protection from black"},
		Triggered: []game.TriggeredAbility{
			oldB873DervishTrigger(),
		},
	})
}

func oldB873DervishTrigger() game.TriggeredAbility {
	dealt := func(g *game.Game, source *game.Card) bool {
		return effects.OldB873DealtDamageToAnOpponentThisTurn(g, source)
	}
	t := effects.AtEachStep(game.StepEnd, "Whirling Dervish — put a +1/+1 counter on it",
		effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}))
	when := t.AppliesTo
	t.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return dealt(g, source) && (when == nil || when(ev, source, lki, g))
	}
	return effects.InterveningIf(effects.CondBoard{Name: "this creature dealt damage to an opponent this turn", Test: func(ctx *effects.Context) bool {
		src, ok := ctx.Game.LookupCardForEffect(ctx.Source())
		return ok && dealt(ctx.Game, &src)
	}}, t)
}
