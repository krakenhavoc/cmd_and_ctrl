package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Garruk's Lost Wolf // Hey, Has Anyone Seen Garruk? — an Adventure card (CR 715),
// oracle dec4cf13-8ac9-4eda-adae-f851b01180fe (Unknown Event, S82 gap7 batch f058,
// #6479):
//
//	Garruk's Lost Wolf — Creature — Wolf {3}{G}, 2/2
//	  "When Garruk's Lost Wolf enters the battlefield, create a Huntsman Role token
//	   attached to another target creature you control. (Enchanted creature gets
//	   +1/+1 and has "{T}: Add {G}")"
//	Hey, Has Anyone Seen Garruk? — Sorcery — Adventure {1}{G}
//	  "Mill the top four cards of your library. Return a creature or planeswalker
//	   card milled this way to your hand."
//
// The Huntsman Role is a new Role template (RoleHuntsman, role_tokens.go), created
// attached to the other creature picked as the trigger goes on the stack. The
// Adventure is a spell registered under "#1"; its pick is over the creature and
// planeswalker cards that reached the graveyard (F058MillFourReturnCreatureOrPlaneswalker).
//
// No simplification.
const garruksLostWolfOracleID = "dec4cf13-8ac9-4eda-adae-f851b01180fe"

func init() {
	effects.Register(effects.Spec{
		OracleID:     garruksLostWolfOracleID,
		Name:         "Garruk's Lost Wolf",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Garruk's Lost Wolf — create a Huntsman Role token attached to another target creature you control",
				effects.CreateRoleOnFirstTarget(effects.RoleHuntsman)),
				effects.Another(effects.TargetCreature("another target creature you control", effects.YouControl()))),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     garruksLostWolfOracleID + "#1",
		Name:         "Hey, Has Anyone Seen Garruk?",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue, SelfMillTutor: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.F058MillFourReturnCreatureOrPlaneswalker(ctx)
		},
	})
}
