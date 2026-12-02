package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Master, Multiplied — Legendary Creature — Time Lord Rogue {4}{B}{R},
// 4/3 (Doctor Who, #6099):
//
//	"Myriad
//	 The "legend rule" doesn't apply to creature tokens you control.
//	 Triggered abilities you control can't cause you to sacrifice or exile
//	 creature tokens you control."
//
// Myriad is the shared trigger (myriad.go, CR 702.116). Its token copies are
// legendary, and the legend rule leaves them alone
// (LegendRuleExemptYourCreatureTokens); a nontoken legend sharing a name with
// one is alone in its group, so it stays too. Myriad's "exile the tokens at
// end of combat" is a delayed triggered ability, so the last static keeps the
// copies, and each copy has myriad of its own. The bar covers every
// triggered ability its controller controls (a delayed "sacrifice it", an
// upkeep "sacrifice a creature", exploit, "unless you sacrifice"), never a
// cost, a spell, an activated ability or an opponent's trigger
// (game/trigger_token_protection.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                "0741e5b5-35c8-4f4d-b49f-c53e960240b9",
		Name:                    "The Master, Multiplied",
		Completeness:            effects.CompletenessFull,
		Triggered:               []game.TriggeredAbility{effects.GrantedMyriad("The Master, Multiplied")},
		LegendRuleExemptions:    effects.LegendRuleDoesntApplyToYourCreatureTokens(),
		TriggerTokenProtections: effects.TriggersCantSacrificeOrExileYourCreatureTokens(),
	})
}
