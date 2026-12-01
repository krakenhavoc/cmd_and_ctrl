package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Daru Encampment — Land (Duel Decks: Elspeth vs. Tezzeret, S82 OLD gap batch
// c019, #5578):
//
//	"{T}: Add {C}.
//	 {W}, {T}: Target Soldier creature gets +1/+1 until end of turn."
//
// A colourless tap for mana (Mouth of Ronom's) and Kithkin Shielddare's
// pump on a Soldier of any player's. It enters untapped. A creature with
// changeling is a Soldier. The target is chosen as the ability goes on the
// stack and judged again as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "29f27482-724d-4c15-b177-13337246d007",
		Name:          "Daru Encampment",
		Completeness:  effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{effects.TapForColorless()},
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}, {T}: Target Soldier creature gets +1/+1 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Targets: game.ForTargets(game.TargetPurpose{Slot: 0, UntilEndOfTurn: game.TargetBenefit, Pump: &game.Pump{Power: 1, Toughness: 1}})},
			Cost:    game.AbilityCost{Mana: "{W}", Tap: true},
			Targets: effects.TargetCreature("target Soldier creature", effects.OfCreatureType("Soldier")),
			Effect:  effects.BoostTargetUntilEOT("Daru Encampment — +1/+1 until end of turn", 1, 1),
		}},
	})
}
