package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// God-Eternal Kefnet — Legendary Creature — Zombie God {2}{U}{U}, 4/5 (War of the Spark, #5520):
//
//	"Flying
//	 You may reveal the first card you draw each turn as you draw it.
//	 Whenever you reveal an instant or sorcery card this way, copy that card
//	 and you may cast the copy. That copy costs {2} less to cast.
//	 When God-Eternal Kefnet dies or is put into exile from the battlefield,
//	 you may put it into its owner's library third from the top."
//
// The reveal and its trigger are one step, as on Inquisitor Eisenhorn: when
// the first card you draw each turn is an instant or sorcery you are asked
// whether to reveal it, and a yes copies it in your hand (CR 707.12) and
// offers the cast of the copy for {2} less (CopyAndCast CostLess/InHand,
// #6231; CR 601.2f, never below {0}). Revealing any other first card does
// nothing but show it, so it has no prompt. The return is God-Eternal
// Oketra's: one ability for dying or exile from the battlefield, with a "you
// may".
//
// No simplification.
var kefnetReveal = effects.MayYes("confirm/god-eternal-kefnet-reveal", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
	return effects.CopyAndCast{
		Cards:    []uuid.UUID{ctx.Item.Trigger.Event.CardID},
		InHand:   true,
		CostLess: 2,
	}.Apply(ctx)
})

func init() {
	effects.Register(effects.Spec{
		OracleID:        "41d11144-32fc-4e45-a8db-3edb9dc0ce80",
		Name:            "God-Eternal Kefnet",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDrawCard, effects.FirstCardDrawnIsAnInstantOrSorcery, "God-Eternal Kefnet — you may reveal the first card you draw each turn", effects.MayRevealFirstDrawPrompt("God-Eternal Kefnet — reveal the instant or sorcery card you drew to copy it?", kefnetReveal)),
			effects.Optional(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.B22SelfDiedOrWasExiledFromBattlefield(ev, source)
			}, "God-Eternal Kefnet — put it into its owner's library third from the top", effects.TuckSelfThirdFromTop), "God-Eternal Kefnet — put it into its owner's library third from the top?"),
		},
	})
}
