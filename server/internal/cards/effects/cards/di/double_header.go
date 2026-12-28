package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Double Header — Creature — Drake {3}{U}{U}, 2/3 (Unhinged, S82 f161, #6479):
//
//	"Flying
//	 When this creature enters, you may return target permanent with a
//	 two-word name to its owner's hand."
//
// A word is a run of characters between spaces, so "Double Header" itself is
// a legal target. The name is the one the permanent has now. The "you may" is
// asked as the trigger resolves, after the target is chosen.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "993c7b64-b30b-444b-a957-01e7ab242676",
		Name:            "Double Header",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Optional(effects.Targeting(
				effects.WhenThisEnters("Double Header — return target permanent with a two-word name to its owner's hand", effects.BounceTheTargetToHand),
				effects.TargetPermanent("target permanent with a two-word name", effects.PermanentNameHasWords(2))),
				"Double Header — return that permanent to its owner's hand?"), game.Purpose{RemovesByBounce: true}),
		},
	})
}
