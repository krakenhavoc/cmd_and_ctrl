package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Werefox Bodyguard — Creature — Elf Fox Knight {1}{W}{W}, 2/2 (Wilds of
// Eldraine, #4471):
//
//	"Flash
//	 When this creature enters, exile up to one other target non-Fox
//	 creature until this creature leaves the battlefield.
//	 {1}{W}, Sacrifice this creature: You gain 2 life."
//
// The entry is All-Fates Stalker's exile (exileChosenTargetUntilThisLeaves,
// CR 610.3) over any creature that is neither a Fox nor the Bodyguard
// itself, whoever controls it; "up to one" lets it enter with no target.
// If the Bodyguard has left before the trigger resolves, nothing is exiled
// (CR 610.3c), and sacrificing it later returns the exiled creature. The
// sacrifice is Gingerbrute's life row without the tap. Flash rides
// PrintedKeywords.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d5ee2ced-29f4-430f-962e-2f930b92624c",
		Name:            "Werefox Bodyguard",
		Purpose:         game.Purpose{Answers: game.AnswerRemove | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.WhenThisEnters("Werefox Bodyguard — exile up to one other target non-Fox creature until this creature leaves the battlefield",
				effects.ExileChosenTargetUntilThisLeaves("Werefox Bodyguard — the exiled creature returns when Werefox Bodyguard leaves the battlefield")),
				effects.Another(effects.TargetCreature("up to one other target non-Fox creature", effects.Not(effects.OfSubtype("Fox"))).WithCount(0, 1))), game.Purpose{ExilesUntilLeaves: true}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{W}, Sacrifice this creature: You gain 2 life.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{1}{W}"), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.GainLife{Player: item.Controller, Amount: 2}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
