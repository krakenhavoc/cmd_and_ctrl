package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Copy Catchers — Creature — Faerie {1}{U}, 2/1:
//
//	"Flying
//	 Whenever you surveil, you may pay {1}{U}. If you do, create a token
//	 that's a copy of this creature."
//
// The surveil trigger asks for the payment as it resolves (MayPay): the
// token is made only once the mana is paid, as a copy of the source's
// copiable values, or its last-known ones if it has left the battlefield
// (CreateTokenCopyOfThis, CR 707.2, 608.2h). Each copy has the trigger too.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d8e276a8-1234-4b61-84cf-4bf231ea3129",
		Name:            "Copy Catchers",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Cmdr2B27WheneverYouSurveil("Copy Catchers — you may pay {1}{U} to create a token that's a copy of this creature",
				effects.Do(effects.MayPay{
					Cost:     "{1}{U}",
					Question: "Copy Catchers — pay {1}{U} to create a token that's a copy of this creature?",
					Then:     copyCatchersPaid,
				})),
		},
	})
}

// copyCatchersPaid is "create a token that's a copy of this creature", once
// {1}{U} is paid. An on-disk key: never renamed, never reused.
var copyCatchersPaid = effects.MayPayStep("pay-unless/copy-catchers-copy", effects.CreateTokenCopyOfThis{})
