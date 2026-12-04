package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Brokers' Safeguard — Instant {W}{U} (Alchemy: Streets of New Capenna, S82
// GAP7 f129, #6479):
//
//	"Exile target nonartifact creature you control. It perpetually gains
//	 'This creature enters with an additional shield counter on it.' Then
//	 return that card to the battlefield under its owner's control. (If it
//	 would be dealt damage or destroyed, remove a shield counter from it
//	 instead.)"
//
// The gained clause is an entry replacement in a bundle this card registers
// (ADR 0093), granted perpetually (S7-04) after the exile and before the
// return; the entry pipeline reads an entering card's perpetual grants as its
// own entry clauses (game/perpetual_entry.go), so the card returns with a
// shield counter, and every time it enters after that. The return waits for
// the exile (it can pause on a commander's CR 903.9 choice) and happens only
// for a card that reached exile.
//
// No simplification.
func init() {
	const key = "brokers-safeguard/enters-with-shield"
	tail := effects.CardTail("brokers-safeguard/grant-and-return", func(ctx *effects.Context, o game.TailOutcome) error {
		for _, id := range o.IDs {
			if err := effects.PerpetuallyModifyCard(ctx, id, game.GrantAbilitiesMod(key)); err != nil {
				return err
			}
			if err := (effects.ReturnFromExile{Target: id}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
	effects.Register(effects.Spec{
		OracleID:     "23eea077-90fc-4b91-93d6-736bb5ae8f13",
		Name:         "Brokers' Safeguard",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect | game.AnswerSurvive},
		Targets:      effects.TargetCreature("target nonartifact creature you control", effects.Not(effects.Artifact()), effects.YouControl()),
		Grants: []effects.AbilityGrant{{
			Key:          key,
			Replacements: []game.ReplacementEffect{effects.B10EntersWithCounters(game.CounterShield, 1, "This creature enters with an additional shield counter on it.")},
			Text:         "This creature enters with an additional shield counter on it.",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			return effects.ExileTarget{Target: t.ID, ThenTail: ctx.ItemTail(tail)}.Apply(ctx)
		},
	})
}
