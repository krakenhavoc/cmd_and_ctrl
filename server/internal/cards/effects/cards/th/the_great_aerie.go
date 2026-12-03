package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Great Aerie — Plane — Tarkir (March of the Machine Commander, S82
// gap7 f004, #6479):
//
//	"When you planeswalk to The Great Aerie and at the beginning of your
//	 upkeep, bolster 3. (Choose a creature with the least toughness among
//	 creatures you control and put three +1/+1 counters on it.)
//	 Whenever chaos ensues, choose up to one target creature you control and
//	 up to one target creature an opponent controls. Each of those creatures
//	 deals damage equal to its toughness to the other."
//
// A plane (ADR 0216 §6). The first ability is one trigger with two
// conditions (bolster, CR 701.39). The chaos ability (CR 311.7) has two
// "up to one" target clauses; with both chosen and still legal each deals
// damage equal to its toughness to the other at once (Grim Contest's
// exchange), and with either missing nothing is dealt.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "00f00001-bd84-4dbf-a707-f4b1549100d4",
		Name:         "The Great Aerie",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("The Great Aerie — bolster 3", effects.Do(effects.Bolster{N: 3})),
			effects.Targeting(effects.WheneverChaosEnsues("The Great Aerie — each of up to one target creature you control and up to one target creature an opponent controls deals damage equal to its toughness to the other",
				effects.F004EachDealsToughnessToTheOther),
				effects.Clauses(
					effects.TargetCreature("up to one target creature you control", effects.YouControl()).WithCount(0, 1),
					effects.TargetCreature("up to one target creature an opponent controls", effects.OpponentControls()).WithCount(0, 1),
				)),
		},
	})
}
