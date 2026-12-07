package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The answers Catch of the Day's three questions offer, as printed.
const (
	catchVigilance  = "Vigilance"
	catchWard       = "Ward {3}"
	catchIslandwalk = "Islandwalk"
	catchScry       = "Scry 2"
	catchGoad       = "Goad target creature an opponent controls"
	catchTap        = "Tap target creature an opponent controls"
	catchSixTwo     = "6/2"
	catchFourFour   = "4/4"
	catchTwoSix     = "2/6"
)

// Catch of the Day — Creature — Serpent {5}{U}, */* (Mystery Booster 2
// playtest, #5465):
//
//	"As Catch of the Day enters the battlefield, choose one for each of the
//	 following.
//	 Keyword → Vigilance; ward {3}; or islandwalk.
//	 Whenever this creature attacks → Scry 2; goad target creature an
//	 opponent controls; or tap target creature an opponent controls.
//	 Size → 6/2; 4/4; or 2/6."
//
// Three as-enters questions (CR 614.12), asked in printed order and noted for
// the permanent (NoteOptionsAsEnters); each answer switches on its own
// ability through the NotedIs gate, and the others do not exist. The keyword
// is a layer-6 grant to itself (ward {3} with the shared ward trigger, CR
// 702.21a), the attack trigger is one of three, and the size is a layer-7b
// base power and toughness, as Primal Clay's forms are: there is never a
// moment on the battlefield with the printed */* (CR 614.12), and counters
// and anthems apply on top.
//
// No simplification.
func init() {
	const name = "Catch of the Day"
	effects.Register(effects.Spec{
		OracleID:     "9681be84-240c-4ea9-9aa0-5563c7933ceb",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Scry: 2},
		AsEnters: effects.NoteOptionsAsEnters(name,
			[]string{catchVigilance, catchWard, catchIslandwalk},
			[]string{catchScry, catchGoad, catchTap},
			[]string{catchSixTwo, catchFourFour, catchTwoSix}),
		Static: []game.StaticAbility{
			effects.StaticWhenNoted(catchVigilance, effects.GapB53SelfKeyword("vigilance")),
			effects.StaticWhenNoted(catchWard, effects.GapB53SelfKeyword("ward")),
			effects.StaticWhenNoted(catchIslandwalk, effects.GapB53SelfKeyword("islandwalk")),
			effects.StaticWhenNoted(catchSixTwo, effects.GapB53SelfBasePT(6, 2, "Catch of the Day is 6/2.")),
			effects.StaticWhenNoted(catchFourFour, effects.GapB53SelfBasePT(4, 4, "Catch of the Day is 4/4.")),
			effects.StaticWhenNoted(catchTwoSix, effects.GapB53SelfBasePT(2, 6, "Catch of the Day is 2/6.")),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenNoted(catchWard, effects.Ward(effects.WardMana("{3}"), name+" — ward {3}")),
			effects.WhenNoted(catchScry, effects.WheneverThisAttacks(name+" — scry 2", effects.Do(effects.Scry{N: 2}))),
			effects.WhenNoted(catchGoad, effects.Targeting(
				effects.WheneverThisAttacks(name+" — goad target creature an opponent controls", effects.GoadTarget),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()))),
			effects.WhenNoted(catchTap, effects.Targeting(
				effects.WheneverThisAttacks(name+" — tap target creature an opponent controls", effects.TapTheFirstLegalTarget),
				effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()))),
		},
	})
}
