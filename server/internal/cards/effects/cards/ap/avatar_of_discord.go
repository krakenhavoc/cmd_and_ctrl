package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Avatar of Discord — Creature — Avatar {B/R}{B/R}{B/R}, 5/3 (Archenemy, S82
// OLD gap batch c020, #5580):
//
//	"({B/R} can be paid with either {B} or {R}.)
//	 Flying
//	 When this creature enters, sacrifice it unless you discard two cards."
//
// Balduvian Horde's "sacrifice it unless you discard" over two cards chosen by
// the player: "unless you discard two cards" is "you may discard two cards; if
// you don't, sacrifice it" (CR 118.12a), so a player with fewer than two cards
// in hand can't pay and sacrifices it, and declining sacrifices it. The cost is
// all-or-nothing: one card is never discarded on its own.
//
// No simplification.
func init() {
	const label = "Avatar of Discord — sacrifice it unless you discard two cards"
	effects.Register(effects.Spec{
		OracleID:        "3f806353-592e-431c-a7dd-a4c64034f94d",
		Name:            "Avatar of Discord",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(label, func(g *game.Game, item *game.StackItem) error {
				cost, action := effects.DiscardPayment(2).Prompt()
				return effects.UpkeepPayUnless{
					Chooser:  item.Controller,
					Cost:     cost,
					Action:   action,
					Question: label,
					Else:     avatarOfDiscordSacrifice,
				}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}

// avatarOfDiscordSacrifice is the "or else": the Avatar is sacrificed. An
// on-disk key: never renamed, never reused.
var avatarOfDiscordSacrifice = effects.PayUnlessBranches("pay-unless/avatar-of-discord-sacrifice", nil,
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		return effects.SacrificePermanent{Target: r.Source}.Apply(ctx)
	})
