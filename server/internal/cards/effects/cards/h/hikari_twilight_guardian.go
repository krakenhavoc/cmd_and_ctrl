package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hikari, Twilight Guardian — Legendary Creature — Spirit {3}{W}{W}, 4/4
// (Champions of Kamigawa, #5603):
//
//	"Flying
//	 Whenever you cast a Spirit or Arcane spell, you may exile Hikari. If you
//	 do, return it to the battlefield under its owner's control at the
//	 beginning of the next end step."
//
// The ki cycle's cast trigger (ChkB1SpiritOrArcane), optional, asked as it
// resolves. Hikari goes to exile and a delayed trigger returns it at the next
// end step as a new object under its owner's control (CR 400.7, CR 603.7),
// the same one exile and delayed return every blink uses. A Hikari that has
// already left the battlefield when the trigger resolves is not exiled.
//
// No simplification.
func init() {
	const label = "Hikari, Twilight Guardian — you may exile Hikari; if you do, return it at the beginning of the next end step"
	effects.Register(effects.Spec{
		OracleID:        "98a89d5c-871c-4da6-a502-9fdb7bdfccff",
		Name:            "Hikari, Twilight Guardian",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.WheneverYouCast(effects.ChkB1SpiritOrArcane(), label, func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				return effects.ExileCardsThenScheduleReturn(effects.NewContext(g, item), []uuid.UUID{item.SourceCardID}, "Hikari, Twilight Guardian — return it to the battlefield")
			}), "Hikari, Twilight Guardian — exile Hikari?"),
		},
	})
}
