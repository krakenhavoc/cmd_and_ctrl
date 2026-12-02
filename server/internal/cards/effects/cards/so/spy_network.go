package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spy Network — Instant {U} (Onslaught, S82, #5610):
//
//	"Look at target player's hand, the top card of that player's library, and
//	 any face-down creatures they control. Look at the top four cards of your
//	 library, then put them back in any order."
//
// Only the caster learns anything. The hand is Glasses of Urza's look (each card
// marks the caster as a knower), the face-down creatures are marked the same way
// (the caster becomes a knower of each one the target controls as it resolves, a
// one-time look and not Found Footage's standing one), the top card is Mishra's
// Bauble's look-and-put-back on the target's library, and the second look is
// Aven Fateshaper's top-four reorder on the caster's own, asked after the first
// has been answered so the clauses stay in the printed order.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "81a5893a-764c-41ea-ba81-346b3c7558a4",
		Name:         "Spy Network",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			victim := effects.TargetedPlayer(ctx)
			if victim == uuid.Nil {
				return nil
			}
			effects.LookAtTargetPlayersHand(item, ctx)
			me := ctx.Controller()
			for i := range ctx.Game.Battlefield.Cards {
				if c := &ctx.Game.Battlefield.Cards[i]; c.FaceDown && c.Controller == victim {
					c.AddKnower(me)
				}
			}
			return effects.LookAtLibraryThenPlace{
				Owner:     victim,
				N:         1,
				Placement: game.LibraryPlaceTop,
				Label:     "Spy Network — put the top card back on top",
				ThenTail:  ctx.ItemTail(spyNetworkLookAtYourTopFour),
			}.Apply(ctx)
		},
	})
}

// spyNetworkLookAtYourTopFour is the second sentence: the caster looks at the
// top four cards of their own library and puts them back in any order. An
// on-disk key: never renamed, never reused.
var spyNetworkLookAtYourTopFour = effects.CardTail("spy-network/look-at-your-top-four", func(ctx *effects.Context, _ game.TailOutcome) error {
	return effects.LookAtTop{N: 4}.Apply(ctx)
})
