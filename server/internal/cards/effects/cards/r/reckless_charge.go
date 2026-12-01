package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Reckless Charge — Sorcery {R} (Modern Horizons, S82 older-set gap c008, #5519):
//
//	"Target creature gets +3/+0 and gains haste until end of turn.
//	 Flashback {2}{R} (You may cast this card from your graveyard for its flashback
//	 cost. Then exile it.)"
//
// Beast Attack's flashback (graveyard cast, price, and the exile as the spell
// leaves the stack) over Wild Ride's pump and haste grant on the target until end
// of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "45bee121-0beb-4901-9473-20e4704ba6dc",
		Name:             "Reckless Charge",
		Completeness:     effects.CompletenessFull,
		Purpose:          effects.ForTargets(effects.BenefitUntilEOT(0, 3, 0, "haste")),
		Targets:          effects.TargetCreature("target creature"),
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{2}{R}")},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.FirstTargetGainsUntilEndOfTurn(3, "Reckless Charge — +3/+0 and haste", "haste")(ctx.Game, item)
		},
	})
}
