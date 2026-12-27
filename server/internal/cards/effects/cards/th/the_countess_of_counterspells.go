package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Countess of Counterspells — Legendary Creature — Faerie Artist {1}{U}, 1/3
// (Unknown Event playtest, gap7 f180, #6479):
//
//	"Flying
//	 Whenever you cast a permanent spell, you may counter it. If you do, create a
//	 token that's a copy of it, except the token is a Nail artifact. (The token
//	 isn't any of the spell's other types.)
//	 {U}{U}: Counter target spell. Activate this ability only if you control ten or
//	 more Nails."
//
// "You may counter it" is a yes/no asked as the trigger resolves, and "if you do"
// is the keyed counter's continuation, told only when the spell WAS countered
// (CR 701.6a): a spell that can't be countered gets no token. The token copies the
// spell's copiable values as it last existed on the stack (CR 707.10) with its
// type line replaced by "Artifact — Nail", so it keeps no other card type or
// subtype (CR 707.9b). A Nail is any permanent with that subtype, whoever made it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "46927894-eb96-4bb4-bc3d-56f698c4706a",
		Name:            "The Countess of Counterspells",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Permanent(), "The Countess of Counterspells — you may counter it; if you do, create a token that's a copy of it, except it's a Nail artifact",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayChoice{
						Question: "The Countess of Counterspells — counter that spell and make a Nail copy of it?",
						YesLabel: "Counter it",
						NoLabel:  "Let it resolve",
						Then:     countessCounterAnswer,
					}.Apply(effects.NewContext(g, item))
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}{U}: Counter target spell. Activate this ability only if you control ten or more Nails.",
			Cost:    effects.ManaCost("{U}{U}"),
			Purpose: game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
			Targets: effects.TargetSpell("target spell"),
			Condition: func(g *game.Game, controller, _ uuid.UUID) bool {
				return effects.CountControlled(g, controller, countessIsNail) >= 10
			},
			Effect: effects.CounterTheChosenSpell,
		}},
	})
}

// countessIsNail is "a Nail": a permanent with the subtype Nail.
func countessIsNail(c game.Card) bool { return c.HasSubtype("Nail") }

// countessCounterAnswer is the "yes": counter the spell that was cast, then, if it
// was countered, make the Nail copy. An on-disk key: never renamed, never reused.
var countessCounterAnswer = effects.MayYes("confirm/the-countess-of-counterspells-counter", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
	return ctx.Game.CounterKeyedForEffect(ctx.Item.Trigger.Event.CardID, ctx.ItemTail(countessNailCopy))
})

// countessNailCopy is "create a token that's a copy of it, except the token is a
// Nail artifact": told the countered spell as TailOutcome.IDs.
var countessNailCopy = effects.CardTail("then/gap7-f180-countess-nail-copy", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return effects.CreateTokenCopy{
		Controller: ctx.Controller(),
		Copy:       o.IDs[0],
		N:          1,
		Except:     func(t *game.Card) { t.TypeLine = "Token Artifact — Nail" },
	}.Apply(ctx)
})
