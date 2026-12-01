package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stormfront Riders — Creature — Human Soldier {4}{W}, 4/3 (Duel Decks:
// Elspeth vs. Tezzeret, S82 OLD gap batch c020, #5578):
//
//	"Flying
//	 When this creature enters, return two creatures you control to their
//	 owner's hand.
//	 Whenever this creature or another creature is returned to your hand from
//	 the battlefield, create a 1/1 white Soldier creature token."
//
// The enters trigger is Kor Skyfisher's pick over your own creatures, for two
// (ReturnTwoCreaturesYouControl): the Riders themselves may be one, and with
// fewer than two creatures all of them go. The second ability fires once per
// creature that reaches your hand from the battlefield, however it got there
// (its own enters trigger, an opponent's bounce of a creature you own), the
// Riders included, read as it last existed on the battlefield (CR 603.10a).
// Returning the Riders and another creature together makes two tokens.
//
// No simplification.
func init() {
	const name = "Stormfront Riders"
	effects.Register(effects.Spec{
		OracleID:        "9df318b9-16c6-42f1-9f81-6f73ca01e5c1",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — return two creatures you control to their owner's hand",
				effects.ReturnTwoCreaturesYouControl(name+" — return two creatures you control to their owner's hand")),
			effects.On(game.EventLTB, effects.ACreatureWasReturnedToYourHand,
				name+" — create a 1/1 white Soldier creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 white Soldier"), N: 1})),
		},
	})
}
