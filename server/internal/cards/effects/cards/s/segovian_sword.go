package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Segovian Sword — {3} Artifact — Equipment (Unknown Event, S82 gap7 f069,
// #6479):
//
//	"For Segovia! (When this Equipment enters the battlefield, create a -1/-1
//	 blue Squid creature token, then attach this to it. Yes, it's a -1/-1
//	 creature.)
//	 Equipped creature gets +2/+2 and has skulk.
//	 Equip {3}"
//
// ForMirrodin's shape (CreateTokenAndAttachSource) with the card's own
// token: the attach is part of the same resolution, so the +2/+2 is on the
// Squid before any state check sees a -1/-1 creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1f3b89b7-aeb2-4d9f-85a3-f33a1d6a65e8",
		Name:         "Segovian Sword",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(2, 2), effects.GrantToAttached("skulk")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Segovian Sword — For Segovia!: create a -1/-1 blue Squid and attach this to it",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateTokenAndAttachSource(g, item, "-1/-1 blue Squid", true)
				}),
		},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{3}")},
	})
}
