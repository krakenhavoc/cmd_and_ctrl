package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Conductive Machete — Artifact — Equipment {4}:
//
//	"When this Equipment enters, manifest dread, then attach this
//	 Equipment to that creature.
//	 Equipped creature gets +2/+1.
//	 Equip {4}"
//
// "Attach this Equipment to that creature" is the continuation of the
// manifest dread, so it names the permanent that entered face down
// rather than the top of the library.
//
// The attach is skipped quietly when the Equipment is no longer the
// permanent that asked by the time the manifest settles (CR 701.3b),
// and when nothing was manifested (an empty library).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "513dbf8a-a250-4fd9-a5ae-2fb9c4810ecc",
		Name:         "Conductive Machete",
		Purpose:      game.Purpose{FaceDown: 1},
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(2, 1)},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.Self, "Conductive Machete — manifest dread, then attach this Equipment to that creature",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.ManifestDread{ThenTail: effects.AttachSourceToManifested(ctx)}.Apply(ctx)
				}),
		},
		Activated: []effects.ActivatedAbility{
			effects.EquipAbility("{4}"),
		},
	})
}
