package cardsap

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Arteeoh, Dread Scavenger — Legendary Artifact Creature — Robot
// {1}{B}{G}{U}, 3/3 (Unknown Event playtest, gap7 f045, #6479):
//
//	"Flying, deathtouch
//	 Whenever Arteeoh deals combat damage to a player, you may exchange
//	 control of two other target artifacts. When you do, create a token
//	 that's a copy of target artifact you don't control, except it's a
//	 1/1 green Squirrel creature token in addition to its other colors and
//	 types."
//
// Two "other" artifact targets are chosen as the trigger goes on the stack
// (CR 603.3d) and re-checked as it resolves; the "may" is asked then. The
// exchange is all or nothing (CR 701.12a); only an exchange that really
// happened creates the reflexive "when you do" (CR 603.12), whose own target
// (an artifact you don't control, read after the exchange) is chosen as it
// goes on the stack. The copy is Soul Separator's token copy: 1/1, the
// Creature type and Squirrel added to its types, green added to its colours
// (CR 707.9b), and every other characteristic copied.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7c0cd1ae-3c13-443e-b9c2-1e26fba29cae",
		Name:            "Arteeoh, Dread Scavenger",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WheneverThisDealsCombatDamageToAPlayer("Arteeoh, Dread Scavenger — you may exchange control of two other target artifacts",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						a, okA := ctx.ClauseTarget(0)
						b, okB := ctx.ClauseTarget(1)
						if !okA || !okB {
							return nil
						}
						return effects.MayChoice{
							Question: "Arteeoh, Dread Scavenger — exchange control of the two target artifacts?",
							YesLabel: "Exchange",
							NoLabel:  "Don't exchange",
							Then:     arteeohExchange,
							Carry:    []uuid.UUID{a.ID, b.ID},
						}.Apply(ctx)
					}),
				effects.Clauses(
					effects.Another(effects.TargetPermanent("another target artifact", effects.Artifact())),
					effects.Distinct(effects.Another(effects.TargetPermanent("another target artifact", effects.Artifact()))))),
		},
	})
}

// arteeohExchange is the "may" and the exchange. An on-disk key: never
// renamed, never reused.
var arteeohExchange = effects.MayYes("confirm/arteeoh-dread-scavenger-exchange", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	if len(r.Carry) < 2 {
		return nil
	}
	did, err := effects.ExchangeControl{A: r.Carry[0], B: r.Carry[1], Label: "Arteeoh, Dread Scavenger — exchange control"}.ApplyAndReport(ctx)
	if err != nil || !did {
		return err
	}
	return effects.WhenYouDo("Arteeoh, Dread Scavenger — create a token that's a copy of target artifact you don't control, except it's a 1/1 green Squirrel creature",
		arteeohCopyBody).Apply(ctx)
})

// arteeohCopyBody is the reflexive trigger. An on-disk key: never renamed,
// never reused.
var arteeohCopyBody = game.ReflexiveBody("arteeoh-dread-scavenger/copy", effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		return effects.CreateTokenCopy{Controller: ctx.Controller(), Copy: t.ID, N: 1, Except: func(tok *game.Card) {
			tok.Power, tok.Toughness = 1, 1
			tok.VariableToughness = false
			tok.PrintedPTKnown = true
			tok.TypeLine = effects.SocB19WithCreatureAndSubtypeInAddition(tok.TypeLine, "Squirrel")
			if !slices.Contains(tok.Colors, "G") {
				tok.Colors = append(tok.Colors, "G")
			}
		}}.Apply(ctx)
	}
	return nil
}), effects.ConstTargets(func() *game.TargetSpec {
	return effects.TargetPermanent("target artifact you don't control", effects.Artifact(), effects.Not(effects.YouControl()))
}))
