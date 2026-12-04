package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Providence of Night — Legendary Creature — Spirit Avatar
// {W/U}{U/B}{B/R}{R/G}{G/W}, 5/5 (Alchemy: Innistrad, S82 GAP7 f095, #6479):
//
//	"Protection from monocolored
//	 Whenever you cast a spell with hybrid mana in its mana cost, copy it. You
//	 may choose new targets for the copy."
//
// A spell has hybrid mana in its cost when one of its symbols is a hybrid
// one (CR 107.4e: {W/U}, {2/W}, {G/W/P} but not the Phyrexian-only {W/P});
// the copy is made by the cast trigger as Double Vision's is, with the
// new-targets choice its controller is owed (CR 707.10c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "005354c1-7ee5-498d-87b7-b12cfb9ec12c",
		Name:            "Providence of Night",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"protection from monocolored"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.YouCast(effects.HybridManaSpell),
				"Providence of Night — copy that spell; you may choose new targets for the copy", effects.CopyTheTriggeringSpellWithNewTargets),
		},
	})
}
