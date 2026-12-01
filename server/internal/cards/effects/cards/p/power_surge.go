package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Power Surge — Enchantment {R}{R} (Limited Edition Alpha, S82 OLD b900, #5642):
//
//	"At the beginning of each player's upkeep, this enchantment deals X damage
//	 to that player, where X is the number of untapped lands they controlled
//	 at the beginning of this turn."
//
// Copper Tablet's upkeep trigger with an amount read from the turn's record
// of each player's untapped lands as the turn began, before its untap step
// (Game.UntappedLandsAsTurnBeganForEffect). Zero damage when they had none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "156b2228-f7b2-4816-b894-c4953a32c05f",
		Name:         "Power Surge",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OldB900EachPlayersUpkeepDamageFor("Power Surge", func(g *game.Game, player uuid.UUID) int {
				return g.UntappedLandsAsTurnBeganForEffect(player)
			}),
		},
	})
}
