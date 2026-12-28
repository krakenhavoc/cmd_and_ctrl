package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vedalken Aethermage — Creature — Vedalken Wizard {1}{U}, 1/2 (Future Sight,
// #5594):
//
//	"Flash
//	 When this creature enters, return target Sliver to its owner's hand.
//	 Wizardcycling {3}"
//
// An enters trigger that bounces a target Sliver, any controller's (Step
// Through's bounce, judged again as it resolves, CR 608.2b), and Wizardcycling
// as typecycling (CR 702.29e) over cards with the Wizard subtype. With no
// Sliver on the battlefield the trigger is removed from the stack (CR 603.3d).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "271b37b6-b60b-4687-bd82-ecacf3b66cb3",
		Name:            "Vedalken Aethermage",
		Purpose:         game.Purpose{Answers: game.AnswerRemove | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.WhenThisEnters("Vedalken Aethermage — return target Sliver to its owner's hand", effects.BounceTheTargetToHand),
				effects.TargetCreature("target Sliver", effects.OfCreatureType("Sliver"))), game.Purpose{RemovesByBounce: true}),
		},
		Activated: []effects.ActivatedAbility{
			effects.Typecycling("Wizardcycling", "{3}", "a Wizard card", effects.LrwB1CardOfType("Wizard")),
		},
	})
}
