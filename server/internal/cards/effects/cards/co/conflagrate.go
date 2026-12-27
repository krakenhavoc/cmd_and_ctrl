package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Conflagrate — Sorcery {X}{X}{R} (Time Spiral, #5596):
//
//	"Conflagrate deals X damage divided as you choose among any number of
//	 targets.
//	 Flashback—{R}{R}, Discard X cards."
//
// Rolling Thunder's division (CR 601.2d), with X paid twice in mana from the
// hand. The flashback cost is an alternative cost that includes X (CR
// 107.3a), so cast that way the caster announces X by discarding exactly X
// cards (FlashbackDiscardX); X = 0 discards nothing and deals no damage.
// Cast from the graveyard it is exiled as it leaves the stack (CR 702.34a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "0de0bc10-9699-47f9-bb98-b5bac2063756",
		Name:             "Conflagrate",
		Purpose:          game.Purpose{EmptyWhen: game.EmptyWithoutTargets},
		Completeness:     effects.CompletenessFull,
		XMatters:         true,
		Targets:          effects.TargetAny().WithCount(0, 0).Dividing(effects.DivideX()),
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.FlashbackDiscardX("{R}{R}")},
		OnResolve:        effects.ResolveSteps(effects.Instruction(effects.DealDividedDamage)),
	})
}
