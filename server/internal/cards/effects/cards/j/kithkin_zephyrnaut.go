package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kithkin Zephyrnaut — Creature — Kithkin Soldier {2}{W}, 2/2 (Morningtide, #5592):
//
//	"Kinship — At the beginning of your upkeep, you may look at the top card of
//	 your library. If it shares a creature type with this creature, you may
//	 reveal it. If you do, this creature gets +2/+2 and gains flying and
//	 vigilance until end of turn."
//
// Kinship is OldD058Kinship; the reward is the shared "this creature gets +P/+T
// and gains keywords until end of turn" body, which does nothing if the creature
// has left the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f69e9629-a7f7-4241-bf0c-c8def7d19d66",
		Name:         "Kithkin Zephyrnaut",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OldD058Kinship("Kithkin Zephyrnaut", "may/old-d058-kithkin-zephyrnaut-reveal", func(ctx *effects.Context) error {
				return effects.ThisCreatureUntilEOT("Kithkin Zephyrnaut — +2/+2, flying and vigilance", 2, 2, "flying", "vigilance")(ctx.Game, ctx.Item)
			}),
		},
	})
}
