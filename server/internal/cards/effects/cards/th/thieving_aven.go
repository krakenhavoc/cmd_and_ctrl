package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thieving Aven — Creature — Bird Rogue {2}{U}, 1/4 (Alchemy: Outlaws of
// Thunder Junction):
//
//	"Flying
//	 Whenever Thieving Aven deals combat damage to a player, heist target
//	 opponent's library.
//	 Whenever you cast a spell you don't own, put a +1/+1 counter on
//	 Thieving Aven."
//
// The damage trigger heists (heist.go, S7-05); its target is any opponent,
// not only the player dealt damage. The cast trigger reads the spell's
// owner.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6676e0c5-ae42-47ae-8cb7-78c30db9fbcb",
		Name:            "Thieving Aven",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WheneverThisDealsCombatDamageToAPlayer("Thieving Aven — heist target opponent's library", effects.Do(effects.Heist{})),
				effects.HeistTargetOpponent(),
			),
			effects.WheneverYouCast(effects.HeistSpellYouDontOwn(), "Thieving Aven — put a +1/+1 counter on Thieving Aven",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}
