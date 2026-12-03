package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Windmill Slam — Sorcery {7} (Unknown Event, S82 gap7 f080, #6479):
//
//	"Create a 4/4 Windmill artifact creature token with defender. When you do,
//	 it deals damage equal to its power to any target.
//	 Miracle {0} (You may cast this card for its miracle cost when you draw it
//	 if it's the first card you drew this turn.)"
//
// Ajani, Nacatl Avenger's "create a token, when you do" shape: once the token
// has really been created a CR 603.12 reflexive trigger is raised that chooses
// its own "any target" as it goes on the stack (Bolg of the North's body). The
// Windmill is the damage's source and its power is read as it resolves (as
// it last stood if it has left), so a pumped or shrunk Windmill deals what it
// has then. The miracle cost is the engine's own, {0}.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "e2039eee-a124-4ba0-8ec7-869bd2d8fadd",
		Name:             "Windmill Slam",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Miracle("{0}")},
		Purpose:          game.Purpose{Tokens: 1, CreatureTokens: 1},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
				Controller: item.Controller,
				Source:     item.SourceCardID,
				Groups: []game.TokenGroup{{
					Template: ctx.TextToken(effects.F080WindmillToken()),
					Count:    1,
				}},
			}, ctx.ItemTail(windmillSlamTokenMade))
		},
	})
}

// windmillSlamTokenMade is "When you do": once the Windmill exists, the
// reflexive damage trigger, carrying the token. An on-disk key.
var windmillSlamTokenMade = effects.CardTail("windmill-slam/token-made", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return effects.ReflexiveTrigger{
		Label: "Windmill Slam — the Windmill deals damage equal to its power to any target",
		Cards: []uuid.UUID{o.IDs[0]},
		Body:  windmillSlamDamageBody,
	}.Apply(ctx)
})

// windmillSlamDamageBody is the damage: the Windmill's power, any target.
var windmillSlamDamageBody = game.ReflexiveBody("windmill-slam/damage", effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	windmill := ctx.PayloadCards()
	t, ok := effects.FirstLegalTarget(ctx)
	if len(windmill) == 0 || !ok {
		return nil
	}
	return effects.DealDamage{Source: windmill[0], Target: t.ID, Amount: effects.B29PowerAsItLastStood(g, windmill[0])}.Apply(ctx)
}), effects.ConstTargets(effects.TargetAny))
