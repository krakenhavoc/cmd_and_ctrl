package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// S.N.E.A.K. Dispatcher — Creature — Human Spy {1}{U}, 2/1 (Unstable, S82 gap7
// f169, #6479):
//
//	"{2}{U}, {T}: Look at the top card of target player's library. If it has an
//	 Agents of S.N.E.A.K. watermark, you may reveal it and put it into your
//	 hand. Otherwise, put it on your choice of the top or bottom of its owner's
//	 library."
//
// A LOOK, so only you see the card (CR 701.20). The watermark is a fact of the
// card's printing (game.PrintedFacts.Watermark "agentsofsneak", S7-10). With the
// watermark the card is offered to you, revealed if you take it; a card you take
// from another player's library goes to its OWNER's hand (CR 400.3), the way every
// library-to-hand move here does. A card without the watermark is put back on
// your choice of the top or bottom of its owner's library; one with it that you
// leave stays on top ("otherwise" is the card without it).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4f2155dd-f694-45a0-9a68-6c5998a556d8",
		Name:         "S.N.E.A.K. Dispatcher",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{U}, {T}: Look at the top card of target player's library. If it has an Agents of S.N.E.A.K. watermark, you may reveal it and put it into your hand. Otherwise, put it on your choice of the top or bottom of its owner's library.",
			Cost:    effects.Plus(effects.ManaCost("{2}{U}"), effects.TapCost()),
			Targets: effects.TargetPlayer("target player"),
			Effect:  effects.F169LookAtTheTopCard,
		}},
	})
}
