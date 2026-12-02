package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// magicConsecratedSphinxLabel is the trigger's stack label, and with it the
// key its "hasn't been chosen" memory is kept under.
const magicConsecratedSphinxLabel = "MagicConsecrated Sphinx — an opponent drew a card"

// MagicConsecrated Sphinx — Creature — Sphinx {4}{U}{U}, 4/6 (Unknown Event
// playtest):
//
//	"Flying
//	 Whenever an opponent draws a card, choose one that hasn't been
//	 chosen —
//	 • Make Friends — Create a 1/1 colorless Gamer creature token.
//	 • Find Cards — Investigate.
//	 • Win Prize Tickets — Create a Treasure token.
//	 • Go to Sleep — Exile this creature, then return it to the
//	 battlefield under its owner's control."
//
// ChooseOneNotChosen (ADR 0097): each bullet once for this object. Going to
// sleep returns the Sphinx as a NEW object (CR 400.7), which starts with no
// memory and may choose all four again. The trigger fires once per card an
// opponent draws; a fifth draw triggers and is removed with no effect (CR
// 700.2b). The return is under the owner's control, so a Sphinx that was
// stolen goes home.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c4206b91-1426-49d1-af3c-f4ca6f47bf28",
		Name:            "MagicConsecrated Sphinx",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered:       []game.TriggeredAbility{magicConsecratedSphinxTrigger()},
	})
}

func magicConsecratedSphinxTrigger() game.TriggeredAbility {
	t := effects.WheneverAnOpponentDraws(magicConsecratedSphinxLabel, func(_ *game.Game, _ *game.StackItem) error { return nil })
	t.Modes = effects.ChooseOneNotChosen(
		effects.ModeDoing("Make Friends — Create a 1/1 colorless Gamer creature token.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.CreateToken{Controller: item.Controller, Template: effects.TokenCard("1/1 colorless Gamer"), N: 1}.Apply(ctx)
			}),
		effects.ModeDoing("Find Cards — Investigate.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.Investigate{N: 1}.Apply(ctx)
			}),
		effects.ModeDoing("Win Prize Tickets — Create a Treasure token.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.CreateToken{Controller: item.Controller, Template: effects.TreasureToken(), N: 1}.Apply(ctx)
			}),
		effects.ModeDoing("Go to Sleep — Exile this creature, then return it to the battlefield under its owner's control.", nil,
			func(item *game.StackItem, ctx *effects.Context, _ int) error {
				if !effects.SourceIsStillThisPermanent(ctx.Game, item) {
					return nil
				}
				c, ok := ctx.Game.LookupCardForEffect(item.SourceCardID)
				if !ok {
					return nil
				}
				return effects.Flicker{Target: item.SourceCardID, Controller: c.Owner}.Apply(ctx)
			}),
	)
	return t
}
