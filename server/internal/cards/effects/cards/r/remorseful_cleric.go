package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Remorseful Cleric — Creature — Spirit Cleric {1}{W}, 2/1 (Secrets of
// Strixhaven Commander, #4834):
//
//	"Flying
//	 Sacrifice this creature: Exile target player's graveyard."
//
// Angel of Finality's body (exileTargetPlayersGraveyard) behind a
// sacrifice-this cost. The target is a player, chosen as the ability goes
// on the stack, so the graveyard exiled is the one that exists as it
// resolves; the sacrifice is a cost, so the Cleric is gone before anyone
// can respond.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c40bc9f6-2b72-4ae1-b912-50075af59628",
		Name:            "Remorseful Cleric",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this creature: Exile target player's graveyard.",
			Cost:    effects.SacrificeThis(),
			Targets: effects.TargetPlayer("target player"),
			Purpose: game.Purpose{ExilesTargetGraveyard: true},
			Effect:  effects.ExileTargetPlayersGraveyard,
		}},
	})
}
