package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Zombie Assassin — Creature — Zombie Assassin {4}{B}, 3/2 (Odyssey, #5613):
//
//	"{T}, Exile two cards from your graveyard and this creature: Destroy target
//	 nonblack creature. It can't be regenerated."
//
// Stronghold Assassin's tap and Doom Blade's nonblack clause, with the exile of
// two graveyard cards and of the creature itself as costs paid as it is activated
// (Bearscape's pick of graveyard cards). The destruction ignores regeneration
// (CR 701.19c); a target gone in response is skipped (CR 608.2b), the costs stay
// paid.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7d8af783-e73f-49ce-bcdb-ba55e1650481",
		Name:         "Zombie Assassin",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Exile two cards from your graveyard and this creature: Destroy target nonblack creature. It can't be regenerated.",
			Purpose: game.Purpose{Answers: game.AnswerRemove | game.AnswerSacOutlet, DestroysTarget: true},
			Cost:    effects.Plus(effects.TapCost(), effects.ExileFromGraveyard(2, "two cards", nil), effects.ExileThis()),
			Targets: effects.TargetCreature("target nonblack creature", effects.NonBlack()),
			Effect:  effects.DestroyFirstLegalTargetNoRegen,
		}},
	})
}
