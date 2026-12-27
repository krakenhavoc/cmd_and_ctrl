package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Walk the Aeons — Sorcery {4}{U}{U} (Time Spiral, #5596):
//
//	"Buyback—Sacrifice three Islands. (You may sacrifice three Islands in
//	 addition to any other costs as you cast this spell. If you do, put this
//	 card into your hand as it resolves.)
//	 Target player takes an extra turn after this one."
//
// Constant Mists' non-mana buyback with its clause raised to exactly three
// permanents (Bog Down's kicker shape): the caster names three Islands and
// they leave together as the spell is cast (CR 601.2h); the engine returns the
// card to hand as it resolves (CR 702.27a). "Island" is a land type, read as
// the clause prints it.
//
// No simplification.
func init() {
	buyback := effects.BuybackSacrifice("three Islands", effects.Land(), effects.Subtype("Island"))
	buyback.Sacrifice = buyback.Sacrifice.WithCount(3, 3)
	effects.Register(effects.Spec{
		OracleID:      "0ec36301-6282-49d4-85ea-6a46708e2f60",
		Name:          "Walk the Aeons",
		Completeness:  effects.CompletenessFull,
		Targets:       effects.TargetPlayer("target player"),
		Purpose:       effects.ForTargets(game.TargetPurpose{Slot: 0, ExtraTurns: 1}),
		OptionalCosts: []game.AdditionalCost{buyback},
		OnResolve:     effects.TargetPlayerTakesExtraTurns(1),
	})
}
