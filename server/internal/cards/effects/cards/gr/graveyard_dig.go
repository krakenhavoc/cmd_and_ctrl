package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Graveyard Dig — Sorcery {1}{B/G} (Commander Legends: Battle for Baldur's
// Gate Mystery Booster playtest set, S82 #6479):
//
//	"Return up to two target [black or green] creature cards from your
//	 graveyard to your hand.
//	 You may cast this spell for {2}{B/G}{B/G}. If you do, ignore the
//	 bracketed text."
//
// Cleave's shape without the word: paying the alternative cost swaps the
// target clause for the unbracketed one, so the announce check and the
// CR 608.2b re-check at resolution both read the clause that was paid for.
// Hard-cast it returns only black or green creature cards; the {2}{B/G}{B/G}
// cast returns any creature cards.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "12e1237d-acb0-4d2e-9696-82e3e847e31f",
		Name:         "Graveyard Dig",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{EmptyWhen: game.EmptyWithoutTargets, Answers: game.AnswerValue},
		Targets: effects.TargetCardInGraveyard("up to two target black or green creature cards from your graveyard",
			effects.YouOwn(), effects.Creature(), effects.Or(effects.OfColor("B"), effects.OfColor("G"))).WithCount(0, 2),
		AlternativeCosts: []game.AlternativeCost{{
			Key:      "graveyard_dig_unbracketed",
			Label:    "Cast for {2}{B/G}{B/G}, ignoring the bracketed text",
			ManaCost: "{2}{B/G}{B/G}",
			Targets:  effects.TargetCardInGraveyard("up to two target creature cards from your graveyard", effects.YouOwn(), effects.Creature()).WithCount(0, 2),
		}},
		OnResolve: effects.ResolveSteps(effects.Instruction(effects.ReturnLegalGraveyardTargetsToHand)),
	})
}
