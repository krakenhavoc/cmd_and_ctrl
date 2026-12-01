package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Admonition Angel — Creature — Angel {3}{W}{W}{W}, 6/6 (Secret Lair Drop):
//
//	"Flying
//	 Landfall — Whenever a land you control enters, you may exile target nonland
//	 permanent other than this creature.
//	 When this creature leaves the battlefield, return all cards exiled with it
//	 to the battlefield under their owners' control."
//
// Flying is printed. The landfall trigger is a may-trigger with a target (the
// target is chosen as it goes on the stack, the choice to exile is made as it
// resolves); the exile is linked to this object (CR 607.2a), so any number of
// landfalls pile up cards under it. The leaves-the-battlefield trigger reads the
// cards linked to the object it came from, by last-known information, and brings
// them back together under their owners' control (CR 610.3 does not apply: this
// is not a duration). Tokens cease to exist in exile and do not return, and a
// card something else moved out of exile is no longer one of them (CR 400.7).
//
// No simplification.
func init() {
	const label = "Admonition Angel — you may exile target nonland permanent other than this creature"
	t := effects.Targeting(effects.Landfall(label, effects.MeasureOfAManExile),
		effects.Another(effects.TargetPermanent("target nonland permanent other than this creature", effects.Nonland())))
	t.OptionalPrompt = &game.TriggerOptionalPrompt{Question: "Admonition Angel — exile target nonland permanent other than this creature?"}
	effects.Register(effects.Spec{
		OracleID:        "78a7bb30-fc60-410c-b086-862b5521c1aa",
		Name:            "Admonition Angel",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			t,
			effects.On(game.EventLTB, effects.Self, "Admonition Angel — return all cards exiled with it to the battlefield under their owners' control", effects.ReturnAllCardsExiledWithToTheBattlefield),
		},
	})
}
