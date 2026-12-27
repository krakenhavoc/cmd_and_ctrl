package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Machinist's Dismissal — Instant {4}{U} (Alchemy: Edge of
// Eternities, S82 GAP7 f095, #6479):
//
//	"This spell costs {1} less to cast for each artifact you control and
//	 each artifact card in your hand.
//	 Counter target noncreature spell."
//
// A self cost modifier that counts, as the spell is priced (CR 601.2f), the
// artifacts its caster controls and the other artifact cards in their hand
// (the spell itself is not an artifact card). The reduction takes only
// generic mana. The counter is the stock "counter target noncreature spell".
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "2f2a6a57-6919-405b-93df-a1d4c077da0f",
		Name:              "Machinist's Dismissal",
		Completeness:      effects.CompletenessFull,
		Purpose:           game.Purpose{Answers: game.AnswerRemove, Targets: game.ForTargets(effects.CountersTarget(0))},
		SelfCostModifiers: []game.CostModifier{effects.OldF095MachinistsDismissalDiscount()},
		Targets:           effects.TargetSpell("target noncreature spell", effects.Noncreature()),
		OnResolve:         effects.CounterTheTargetSpell,
	})
}
