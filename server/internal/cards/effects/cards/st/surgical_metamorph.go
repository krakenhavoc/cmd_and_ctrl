package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Surgical Metamorph — Artifact Creature — Phyrexian Shapeshifter {3}{U}, 0/0
// (Alchemy: Phyrexia, S82 GAP7 f099, #6479):
//
//	"This spell costs {1} less to cast if you weren't the starting player.
//	 You may have Surgical Metamorph enter as a copy of any permanent on the
//	 battlefield, except it's an artifact in addition to its other types."
//
// The discount is a self cost modifier read for the caster (g.StartingSeat is
// the seat that took the first turn). The copy is the shared EntersAsCopyOf
// replacement (CR 707.2 and CR 614.1c) over every permanent on the battlefield
// but this one, any controller's; the except clause adds the artifact type to
// the copiable values (CR 707.9b). Declined, or with nothing to copy, it is a
// 0/0 that dies as printed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4f328996-f9dd-4c7a-9548-bc4b9d0d943f",
		Name:         "Surgical Metamorph",
		Completeness: effects.CompletenessFull,
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLess(1, "This spell costs {1} less to cast if you weren't the starting player.",
				func(q game.CostQuery) bool {
					return q.Game != nil && surgicalMetamorphNotStarting(q.Game, q.Controller)
				}),
		},
		Replacements: []game.ReplacementEffect{
			effects.EntersAsCopyOf("Surgical Metamorph",
				func(g *game.Game, _ uuid.UUID, self uuid.UUID) []uuid.UUID {
					return effects.CopyCandidates(g, self, func(game.Card) bool { return true })
				},
				func(_ *game.ReplacementEvent, v *game.PrintedValues, _ *game.Game, _ *game.Card) {
					v.AddCardType("artifact")
				}),
		},
	})
}

// surgicalMetamorphNotStarting is "you weren't the starting player".
func surgicalMetamorphNotStarting(g *game.Game, you uuid.UUID) bool {
	if g.StartingSeat < 0 || g.StartingSeat >= len(g.Seats) {
		return true
	}
	return g.Seats[g.StartingSeat].ID != you
}
