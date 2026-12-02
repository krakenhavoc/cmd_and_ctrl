package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Curse of the Cabal — Sorcery {9}{B} (Time Spiral, S82 OLD gap batch d094,
// #5596):
//
//	"Target player sacrifices half the permanents they control of their choice,
//	 rounded down.
//	 Suspend 2—{2}{B}{B}
//	 At the beginning of each player's upkeep, if this card is suspended, that
//	 player may sacrifice a permanent of their choice. If the player does, put
//	 two time counters on this card."
//
// The spell is Pox Plague's last step for one player. Suspend is the keyword's
// special action (CR 702.62a). The upkeep ability works from exile, where a
// suspended card sits, on every player's upkeep: that player is asked
// (MayPay with a sacrifice payment), and only a paid sacrifice adds the two
// counters, to the same card (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "cafede0d-aa14-4266-b619-321ac756262d",
		Name:           "Curse of the Cabal",
		Completeness:   effects.CompletenessFull,
		Targets:        effects.TargetPlayer("target player"),
		Purpose:        game.Purpose{Answers: game.AnswerRemove},
		SpecialActions: []game.SpecialAction{effects.Suspend(2, "{2}{B}{B}")},
		OnResolve:      effects.OldD094SacrificeHalfOfTargetPlayersPermanents,
		Triggered: []game.TriggeredAbility{
			effects.InExile(effects.On(game.EventBeginUpkeep, effects.OldD094SuspendedAtAnUpkeep,
				"Curse of the Cabal — that player may sacrifice a permanent to put two time counters on it",
				effects.OldD094CurseOfTheCabalUpkeep)),
		},
	})
}
