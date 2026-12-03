package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Blightwing Whelp — Creature — Phyrexian Imp {2}{B}, 2/2 (Alchemy:
// Phyrexia: All Will Be One, S82 GAP7 batch f110, #6479):
//
//	"Flying
//	 Toxic 1
//	 {B}: Blightwing Whelp gains haste until end of turn.
//	 Whenever Blightwing Whelp deals combat damage to a player, seek a
//	 card with mana value equal to the number of poison counters that
//	 player has."
//
// The player's poison counters are counted as the trigger resolves, so the
// toxic counters the same damage gave are already on them (CR 702.164c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a6a5cc17-ceb5-4a65-addd-08d3692d3297",
		Name:            "Blightwing Whelp",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "toxic 1"},
		Purpose:         game.Purpose{Tutors: 1},
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}: Blightwing Whelp gains haste until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost("{B}"),
			Effect:  effects.ThisGainsKeywordUntilEndOfTurn("haste", "Blightwing Whelp — haste until end of turn"),
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Blightwing Whelp — seek a card with mana value equal to the poison counters that player has",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					if ctx.Item.Trigger == nil {
						return nil
					}
					n := effects.S82F110Poison(ctx.Game, ctx.Item.Trigger.Event.Target)
					return effects.Seek{N: 1, Match: effects.S82F110ManaValueIs(n)}.Apply(ctx)
				}))),
		},
	})
}
