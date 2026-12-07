package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tainted Monkey — Creature — Monkey {1}{B}, 1/1 (Unhinged):
//
//	"{T}: Choose a word. Target player mills a card. If a card with the
//	 chosen word in its text box was milled this way, they lose 3 life."
//
// S82 seam S8-35 (#6479, Q17 (a)): the word is letters only, any length,
// and is matched case-insensitively and as a whole word against the milled
// card's Oracle text (game.RulesTextHasWord), as the owner chose for "text
// box". The word is chosen as the ability resolves; "milled this way" is
// the card the mill took, wherever a replacement sent it (CR 701.17c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c223712b-2aa0-4ed5-9f75-ac33ccd87a2a",
		Name:         "Tainted Monkey",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Choose a word. Target player mills a card. If a card with the chosen word in its text box was milled this way, they lose 3 life.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetPlayer("target player"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				victim := effects.TargetedPlayer(ctx)
				if victim == uuid.Nil {
					return nil
				}
				effects.ChooseWordThen(ctx, "Tainted Monkey — choose a word", 0, effects.WithCarry(ctx.Tail(taintedMonkeyWordChosen), victim))
				return nil
			},
		}},
	})
}

// taintedMonkeyWordChosen mills the target's top card. An on-disk key.
var taintedMonkeyWordChosen = effects.CardTail("then/tainted-monkey-word-chosen", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 || o.Tail.Word == "" {
		return nil
	}
	victim := o.Tail.Carry[0]
	then := effects.WithCarry(ctx.Tail(taintedMonkeyMilled), victim)
	then.Word = o.Tail.Word
	return ctx.Game.MillToZoneKeyedMovedForEffect(victim, 1, game.ZoneGraveyard, then)
})

// taintedMonkeyMilled drains 3 when the milled card has the word. An
// on-disk key.
var taintedMonkeyMilled = effects.CardTail("then/tainted-monkey-milled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 || o.Tail.Word == "" {
		return nil
	}
	for _, id := range o.IDs {
		if c, ok := ctx.Game.LookupCardForEffect(id); ok && game.RulesTextHasWord(&c, o.Tail.Word) {
			return ctx.Game.LoseLifeEachKeyedForEffect(ctx.Source(), []uuid.UUID{o.Tail.Carry[0]}, 3, game.KeyedTail{})
		}
	}
	return nil
})
