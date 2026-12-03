package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grenzo, Crooked Jailer — Legendary Creature — Goblin Rogue {4}{B}{R}, 6/4
// (Alchemy: Outlaws of Thunder Junction):
//
//	"When Grenzo enters and at the beginning of your upkeep, heist target
//	 opponent's library.
//	 Once each turn, you may pay {0} rather than pay the mana cost for a
//	 spell you cast that you don't own with mana value 3 or less."
//
// One printed trigger with two events (ThisEntersOrYourUpkeep), the heist
// (heist.go, S7-05). The static is a granted alternative cost, once each
// turn per Grenzo, reaching only a spell its caster does not own.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d257eb29-2a47-47f1-a6fa-21eaaf1540b1",
		Name:         "Grenzo, Crooked Jailer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.OnAny([]game.EventKind{game.EventETB, game.EventBeginUpkeep}, effects.ThisEntersOrYourUpkeep,
					"Grenzo, Crooked Jailer — heist target opponent's library", effects.Do(effects.Heist{})),
				effects.HeistTargetOpponent(),
			),
		},
		GrantedAlternativeCosts: []game.GrantedAlternativeCost{effects.PayZeroForASpellYouDontOwnMV3OnceEachTurn()},
	})
}
