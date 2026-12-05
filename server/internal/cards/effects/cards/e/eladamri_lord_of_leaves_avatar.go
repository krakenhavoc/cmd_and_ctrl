package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Eladamri, Lord of Leaves Avatar — Vanguard (MTGO Vanguard, hand -1,
// life +2):
//
//	"At the beginning of each player's first main phase, that player adds
//	 {G}{G}."
//
// Magus of the Vineyard's trigger, from the command zone (CR 902.7, ADR
// 0232): the first main phase is the precombat main phase (CR 505.1a),
// and the mana is the player's whose phase it is. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dcd8b9d4-c76a-4cad-8d43-13e42fb65bd6",
		Name:         "Eladamri, Lord of Leaves Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginPrecombatMain, effects.AnyPlayer,
				"Eladamri, Lord of Leaves Avatar — that player adds {G}{G}",
				effects.ThatPlayerAddsAtTheirFirstMain("{G}{G}")),
		},
	})
}
