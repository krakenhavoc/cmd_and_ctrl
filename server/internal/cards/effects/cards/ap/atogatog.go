package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Atogatog — Legendary Creature — Atog {W}{U}{B}{R}{G}, 5/5 (Odyssey, S82 gap
// batch d009, #5613):
//
//	"Sacrifice an Atog creature: Atogatog gets +X/+X until end of turn, where X
//	 is the sacrificed creature's power."
//
// Atogatog may sacrifice itself; the pump then finds nothing to pump
// (SourceIsStillThisPermanent). X is the sacrificed creature's power as it last
// existed (CR 608.2h), floored at zero.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b9fdb740-e5d7-4464-b378-2e0514ca28d8",
		Name:         "Atogatog",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice an Atog creature: Atogatog gets +X/+X until end of turn, where X is the sacrificed creature's power.",
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
			Cost:    effects.SacrificeN(1, "an Atog creature", effects.OfCreatureType("Atog")),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				ctx := effects.NewContext(g, item)
				x := ctx.SacrificedPower()
				return effects.BoostUntilEOT{Target: item.SourceCardID, Power: x, Toughness: x, Label: "Atogatog — +X/+X until end of turn"}.Apply(ctx)
			},
		}},
	})
}
