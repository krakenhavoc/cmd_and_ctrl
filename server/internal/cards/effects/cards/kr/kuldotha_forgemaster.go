package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kuldotha Forgemaster — Artifact Creature — Construct {5}, 3/5
// (EDHREC rank 3068):
//
//	"{T}, Sacrifice three artifacts: Search your library for an
//	 artifact card, put it onto the battlefield, then shuffle."
//
// The artifact deck's Birthing Pod for Blightsteel. The cost is a tap
// plus a sacrifice clause with a count of three (#747, SacrificeN).
// The clause says "artifacts", not "other artifacts", and the
// Forgemaster is itself an artifact, so it may be one of the three —
// tapping and sacrificing the same permanent is one legal payment,
// as on paper. The enumerator and the "Choose for me" button both
// follow the shared payment order (ADR 0020 addendum §15), where the
// source only breaks ties after mana value: it goes last among the
// permanents with its mana value (5), so a nontoken artifact of mana
// value 6 or more still sorts after it. It is a creature with {T} in its cost, so summoning
// sickness applies (CR 302.6).
//
// The search is the shared library search straight onto the
// battlefield; the searcher picks the artifact. The row declares it as
// one tutor that goes onto the battlefield (#6665), which the bot prices
// above a tutor to hand.
//
// No simplification. Declared skipped on #387 until #747 gave the cost
// a shape.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b0f99367-4313-4bb1-a9fd-7711bc4ce40e",
		Name:         "Kuldotha Forgemaster",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice three artifacts: Search your library for an artifact card, put it onto the battlefield, then shuffle.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Tutors: 1, TutorsOntoBattlefield: 1},
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeN(3, "three artifacts", effects.Artifact())),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.SearchLibrary{
					Player:    item.Controller,
					Predicate: effects.B03IsArtifactCard,
					Dest:      game.ZoneBattlefield,
					Limit:     1,
					Shuffle:   true,
					Source:    item.SourceCardID,
					Reason:    "Kuldotha Forgemaster — an artifact card, onto the battlefield",
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
