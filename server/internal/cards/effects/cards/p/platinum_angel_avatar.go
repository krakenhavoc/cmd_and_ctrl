package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Platinum Angel Avatar — Vanguard (MTGO Vanguard, hand -1, life -2):
//
//	"If you control an artifact, a creature, an enchantment, and a land, you
//	 can't lose the game and your opponents can't win the game."
//
// Platinum Angel's two gates (ADR 0057 Decision 4), declared as
// Spec.GameEndGates, read from the vanguard in its owner's command zone (CR
// 902.7, ADR 0232) at every loss check, and gated While its owner controls
// at least one permanent of each of the four types, read afresh each time:
// one permanent can be two of them (an artifact creature is two), and when
// the set is broken the next check reads life, poison and commander damage
// as they are. A concession still loses (CR 104.3a), and the last player
// standing still wins (CR 104.2a). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a7e888e1-24d8-45bf-8ceb-4a3c3f989376",
		Name:         "Platinum Angel Avatar",
		Completeness: effects.CompletenessFull,
		GameEndGates: []game.GameEndGate{
			{Scope: game.GateYou, CantLose: true, While: platinumAngelAvatarControlsAllFour},
			{Scope: game.GateOpponents, CantWin: true, While: platinumAngelAvatarControlsAllFour},
		},
	})
}

func platinumAngelAvatarControlsAllFour(g *game.Game, source game.Card) bool {
	for _, kind := range []effects.CardPredicate{effects.Artifact(), effects.Creature(), effects.Enchantment(), effects.Land()} {
		if len(effects.PermanentsControlledByMatching(g, source.Controller, kind)) == 0 {
			return false
		}
	}
	return true
}
