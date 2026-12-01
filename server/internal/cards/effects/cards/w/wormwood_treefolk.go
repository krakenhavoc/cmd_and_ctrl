package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wormwood Treefolk — Creature — Treefolk {3}{G}{G}, 4/4 (The Dark, S82 OLD b857, #5638):
//
//	"{G}{G}: This creature gains forestwalk until end of turn and deals 2 damage to you.
//	 {B}{B}: This creature gains swampwalk until end of turn and deals 2 damage to you."
//
// Two mana-only rows, no {T}, so each can be activated the turn it arrives and as often as
// the controller can pay. The keyword and the damage are both done as the ability resolves; the
// damage is the Treefolk's own, to its controller.
//
// No simplification.
func init() {
	row := func(cost, kw string) effects.ActivatedAbility {
		return effects.ActivatedAbility{
			Label:   cost + ": This creature gains " + kw + " until end of turn and deals 2 damage to you.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost(cost),
			Effect:  effects.OldB857ThisGainsKeywordAndYouTakeDamage(kw, "Wormwood Treefolk — "+kw+" until end of turn", 2),
		}
	}
	effects.Register(effects.Spec{
		OracleID:     "2a014ef1-0450-4485-8a8c-8210a985be4c",
		Name:         "Wormwood Treefolk",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{row("{G}{G}", "forestwalk"), row("{B}{B}", "swampwalk")},
	})
}
