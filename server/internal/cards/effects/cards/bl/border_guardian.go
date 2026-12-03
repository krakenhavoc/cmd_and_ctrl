package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Border Guardian — Artifact Creature — Knight {4}, 1/1 (Unstable, S82 gap7
// f167, #6479):
//
//	"Whenever you cast a silver-bordered spell, put a +1/+1 counter on this
//	 creature.
//	 Whenever you cast a black-bordered spell, this creature can't be blocked
//	 this turn.
//	 Whenever you cast a white-bordered spell, this creature gains double
//	 strike until end of turn."
//
// The border is a fact of the spell's printing (game.PrintedFacts.BorderColor,
// S7-10), read as the spell is cast. A spell with no printing (a copy, a
// token's ability is no spell at all) has no border, so it triggers none of the
// three. Three printed abilities are three triggers.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3d19561e-521f-417e-bd6b-963fc261f6d1",
		Name:         "Border Guardian",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.SilverBordered(),
				"Border Guardian — put a +1/+1 counter on this creature",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
			effects.WheneverYouCast(effects.F167Bordered("black"),
				"Border Guardian — this creature can't be blocked this turn",
				effects.F167ThisCantBeBlockedThisTurn),
			effects.WheneverYouCast(effects.F167Bordered("white"),
				"Border Guardian — this creature gains double strike until end of turn",
				effects.ThisGainsKeywordUntilEndOfTurn("double strike", "Border Guardian")),
		},
	})
}
