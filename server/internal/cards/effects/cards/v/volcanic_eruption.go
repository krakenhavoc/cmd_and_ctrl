package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Volcanic Eruption — Sorcery {X}{U}{U}{U} (Limited Edition Alpha, S82 OLD b900, #5642):
//
//	"Destroy X target Mountains. Volcanic Eruption deals damage to each
//	 creature and each player equal to the number of Mountains put into a
//	 graveyard this way."
//
// By Force's X targets (CountFromX), destroyed as one event; the damage is a
// Pyrohemia-style sweep of every creature and every player at the number of
// Mountains that actually reached a graveyard (CR 701.8a), so an indestructible
// or regenerated Mountain adds nothing.
//
// No simplification.
func init() {
	spec := effects.TargetPermanent("X target Mountains", effects.And(effects.Land(), effects.Subtype("Mountain")))
	spec.CountFromX = true
	effects.Register(effects.Spec{
		OracleID:     "4c15889e-3172-413b-b805-a2b7ad05f636",
		Name:         "Volcanic Eruption",
		Completeness: effects.CompletenessFull,
		Targets:      spec,
		Purpose:      game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, AmountIsX: true, Partial: true}, DamagesUntargetedPlayer: true},
		OnResolve:    effects.VolcanicEruptionResolve,
	})
}
