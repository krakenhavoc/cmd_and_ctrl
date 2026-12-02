package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Laquatus's Champion — Creature — Nightmare Horror {4}{B}{B}, 6/3 (Torment, S82
// gap d004, #5612):
//
//	"When this creature enters, target player loses 6 life.
//	 When this creature leaves the battlefield, that player gains 6 life.
//	 {B}: Regenerate this creature."
//
// The two triggers are linked (CR 607.2a): the enters ability stores the player on
// the Champion, and the leaves ability reads it from the Champion's last-known
// state (permanent LKI carries the chosen player). A Champion that left before its
// enters ability resolved names nobody, so nobody gains life.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "693ddb18-00d2-4784-90a0-701a64195034",
		Name:         "Laquatus's Champion",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Laquatus's Champion — target player loses 6 life", effects.S82OldD004ChampionEnters),
				effects.TargetPlayer("target player")),
			effects.On(game.EventLTB, effects.Self, "Laquatus's Champion — that player gains 6 life", effects.S82OldD004ChampionLeaves),
		},
		Activated: []effects.ActivatedAbility{
			effects.S82OldB510RegenerateRow("{B}: Regenerate this creature.", effects.ManaCost("{B}")),
		},
	})
}
