package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Samurai of the Pale Curtain — Creature — Fox Samurai {W}{W}, 2/2 (Champions
// of Kamigawa, #5603):
//
//	"Bushido 1
//	 If a permanent would be put into a graveyard, exile it instead."
//
// Rest in Peace's replacement narrowed to the battlefield (FromBattlefield):
// a dying creature or a destroyed permanent, tokens included, is exiled
// rather than put into a graveyard, so it never dies (CR 700.4). A discarded
// or milled card is not a permanent and goes to the graveyard as usual.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6df6e834-1917-4bf4-b0b7-09834bf90fb2",
		Name:         "Samurai of the Pale Curtain",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.Bushido(1, "Samurai of the Pale Curtain")},
		Replacements: []game.ReplacementEffect{
			effects.GraveyardBecomesExile{
				FromBattlefield: true,
				Label:           "Samurai of the Pale Curtain: exile instead of a graveyard",
			}.Build(),
		},
	})
}
