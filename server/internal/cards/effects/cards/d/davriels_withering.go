package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Davriel's Withering — Instant {B} (Alchemy: Jumpstart 2021, S82 GAP7
// f115, #6479):
//
//	"Target creature an opponent controls perpetually gets -1/-2."
//
// A perpetual layer 7c change to the target's card (S7-04): -1/-2 in every
// zone. A creature that dies of it keeps the change in the graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5b4215b2-d473-4521-846d-6d63e93faebe",
		Name:         "Davriel's Withering",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.PerpetuallyModify{Target: 0, Mods: []game.Mod{game.ModifyPTMod(-1, -2)}}.Apply(ctx)
		},
	})
}
