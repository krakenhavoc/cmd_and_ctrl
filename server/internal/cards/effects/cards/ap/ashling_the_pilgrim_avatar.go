package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ashling the Pilgrim Avatar — Vanguard (MTGO Vanguard, hand -1, life +6):
//
//	"{2}: Ashling the Pilgrim Avatar deals 1 damage to each creature and
//	 each player."
//
// An activated ability of a vanguard, from its owner's command zone (CR
// 902.7, ADR 0232). One damage instance to every creature and every
// player at once (CR 120.3). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f6c3facb-84ac-4dd9-bce9-6d2779c7f14e",
		Name:         "Ashling the Pilgrim Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}: Ashling the Pilgrim Avatar deals 1 damage to each creature and each player.",
			Zones:   effects.VanguardZone,
			Purpose: game.Purpose{Answers: game.AnswerRemove, Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 1}},
			Cost:    effects.ManaCost("{2}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.B23DamageEachCreatureAndEachPlayer(effects.NewContext(g, item), 1)
			},
		}},
	})
}
