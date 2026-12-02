package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Faceless Devourer — Creature — Nightmare Horror {2}{B}, 2/1 (Time Spiral, S82
// OLD gap batch d095, #5596):
//
//	"Shadow
//	 When this creature enters, exile another target creature with shadow.
//	 When this creature leaves the battlefield, return the exiled card to the
//	 battlefield under its owner's control."
//
// Faceless Butcher's two linked triggers (CR 607.2a; not Oblivion Ring's
// "until", CR 610.3) with the target limited to creatures with shadow, read
// through the layered keywords. "Another" keeps the Devourer off its own list.
// With no other creature with shadow the trigger has no target and is removed.
//
// No simplification.
func init() {
	const exileLabel = "Faceless Devourer — exile another target creature with shadow"
	effects.Register(effects.Spec{
		OracleID:        "be291913-dd50-4443-ad06-7cfd04a643eb",
		Name:            "Faceless Devourer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"shadow"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters(exileLabel, effects.ExileFirstLegalCardTarget),
				effects.Another(effects.TargetCreature("another target creature with shadow", effects.HasKeyword("shadow")))),
			effects.On(game.EventLTB, effects.Self, "Faceless Devourer — return the exiled card to the battlefield under its owner's control",
				effects.B41ReturnCardsExiledWithToTheBattlefield(exileLabel)),
		},
	})
}
