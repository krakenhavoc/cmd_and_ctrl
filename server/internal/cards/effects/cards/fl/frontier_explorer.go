package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Frontier Explorer — Creature {W} — Cat Scout 2/1 (Mystery Booster 2
// playtest, S82 #6479, batch f282):
//
//	"{3}, {T}: Until end of turn, you may play one basic Plains card from
//	 outside the game."
//
// Wish's standing, one-use, until-end-of-turn right over the player's
// cards outside the game (ADR 0191, ADR 0198), narrowed as Sovereign's
// Realm's is to basic land cards, and further to the Plains type
// (game.OutsidePlayOneBasicLandOfTypePermission). With a sideboard the
// player plays a basic Plains from it; with the card database as the
// pool the naming pick offers only basic Plains. Playing it is the turn's
// land drop (CR 305.2), at a land's own timing.
//
// The planner filed it under S7-30 (other games); it needs none: "outside
// the game" is the sideboard seam develop already has.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2224de7b-6717-41fc-b360-00af879075a1",
		Name:         "Frontier Explorer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, {T}: Until end of turn, you may play one basic Plains card from outside the game.",
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect: func(g *game.Game, item *game.StackItem) error {
				g.GrantOutsidePlayOneBasicLandOfTypeForEffect(item.Controller, item.SourceCardID, "Frontier Explorer", "Plains")
				return nil
			},
		}},
	})
}
