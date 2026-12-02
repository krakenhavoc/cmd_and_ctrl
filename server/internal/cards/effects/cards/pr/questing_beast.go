package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Questing Beast — Legendary Creature — Beast {2}{G}{G}, 4/4:
//
//	"Vigilance, deathtouch, haste
//	 Questing Beast can't be blocked by creatures with power 2 or less.
//	 Combat damage that would be dealt by creatures you control can't be
//	 prevented.
//	 Whenever Questing Beast deals combat damage to an opponent, it
//	 deals that much damage to target planeswalker that player
//	 controls."
//
// The block restriction is the shared CantBeBlockedBy (#750). The third
// line is ADR 0107 §5's battlefield static, judged against each combat
// damage source as it was when the damage was dealt (CR 608.2h). The
// trigger's target clause is built from the trigger's own event
// (TargetsFrom, CR 603.3d): a planeswalker controlled by the opponent it
// damaged. With none, the trigger has no target and is removed. "That
// much" is the damage actually dealt, off the event. The damage to the
// planeswalker is not combat damage, so the static does not cover it.
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "b685757b-521e-4353-a233-97052359723d",
		Name:                  "Questing Beast",
		Completeness:          effects.CompletenessFull,
		PrintedKeywords:       effects.QuestingBeastKeywords,
		BlockRules:            []game.BlockRule{effects.QuestingBeastBlockRule()},
		DamageCantBePrevented: effects.CombatDamageByYourCreaturesCantBePrevented(),
		Triggered:             []game.TriggeredAbility{effects.QuestingBeastTrigger()},
	})
}
