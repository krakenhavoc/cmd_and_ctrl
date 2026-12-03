package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Coat of Arms — Artifact for {5}:
//
//	"Each creature gets +1/+1 for each other creature on the
//	 battlefield that shares at least one creature type with it."
//
// EACH creature, not each creature you control — Coat of Arms is
// symmetrical and famously loses games. The bonus is counted per
// creature, so a board of three Goblins gives each of them +2/+2, and
// a Goblin Warrior next to a Goblin Shaman and an Elf Warrior gets
// +2/+2 (one shared Goblin, one shared Warrior, two creatures).
//
// This is quadratic by construction: the Apply walks the battlefield
// once per affected creature, so a board of N creatures costs N²
// shared-type tests per recompute pass. At Commander board sizes that
// is a few thousand map lookups behind a cached resolution, which is
// cheap enough not to optimise and expensive enough to mention.
//
// CHANGELINGS ARE THE TRAP, and SharesCreatureType is where it is
// handled rather than here. A changeling shares a type with every
// creature that has one, INCLUDING another changeling — but not with
// a creature printed with no creature type at all, because there is
// no type for them to share. Counting "does the other creature have
// any subtype" instead would wrongly include Dryad Arbor's Forest;
// counting a raw subtype intersection would wrongly have two Forests
// share a creature type. Both of those are in the shared helper's
// test, not in this file, because the next card to ask the question
// must get the same answer.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5f7f133e-58ea-41ab-b1be-be4b400fac4c",
		Name:         "Coat of Arms",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.EachCreatureGetsPerOtherSharingAType()},
	})
}
