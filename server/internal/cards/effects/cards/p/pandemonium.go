package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pandemonium — Enchantment {3}{R} (Exodus, S82 OLD b738, #5626):
//
//	"Whenever a creature enters, that creature's controller may have it deal
//	 damage equal to its power to any target of their choice."
//
// The trigger is effects.ThatCreaturesControllerMayHaveItDealDamage, shared with
// Immersturm (seam S8-08): Confusion in the Ranks' watch of every permanent that
// enters, whoever controls it. The ability is Pandemonium's controller's, but
// the entering creature's controller chooses the "any target" and is asked
// whether to have it deal the damage, equal to its power as the ability
// resolves (CR 608.2h if it has left); an illegal target makes the ability do
// nothing (CR 608.2b).
//
// No simplification.
const pandemoniumName = "Pandemonium"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "073551ca-2e84-4d49-8484-9890718cc483",
		Name:         pandemoniumName,
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.ThatCreaturesControllerMayHaveItDealDamage(pandemoniumName)},
	})
}
