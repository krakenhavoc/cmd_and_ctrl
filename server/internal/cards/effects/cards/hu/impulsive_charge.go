package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Impulsive Charge — Sorcery, no mana cost (Xenagos boss deck, tdag, #6479):
//
//	"At the beginning of combat this turn, all Revelers gain haste until end of
//	 turn and attack this combat if able."
//
// A delayed trigger with the stated duration "this turn" (CR 603.7b). As it
// resolves every Reveler on the battlefield, whoever controls it, gains haste
// until end of turn and an attack requirement (CR 508.1d) that lasts until the
// end of that combat only (CR 511.3).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "58d40557-159b-4633-bc7b-294299c0aef3",
		Name:         "Impulsive Charge",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.ScheduleDelayedTrigger{
				At:           game.StepBeginCombat,
				Label:        "Impulsive Charge — all Revelers gain haste and attack this combat if able",
				EachThisTurn: true,
				Body:         effects.S82OldE006ImpulsiveCharge,
			}.Apply(ctx)
		},
	})
}
