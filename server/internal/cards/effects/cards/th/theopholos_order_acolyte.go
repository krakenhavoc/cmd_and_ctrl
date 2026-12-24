package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Theopholos, Order Acolyte — Legendary Creature — Dwarf Cleric {3}{W}, 3/3 (Unknown Event playtest, S8-14 #6479):
//
//	"Mono Eminence — As the game begins, if Theopholos is your commander and your deck's color identity is mono-white,
//	 your starting life total is increased by 10.
//	 Whenever Theopholos attacks, if your life total is greater than your starting life total, creatures you control
//	 get +1/+1 until end of turn.
//	 Partner (You can have two commanders if both have partner.)"
//
// The first line is a commander's start-of-game rule, as Lorthos's hand size is
// (game.ConspiracyPregame.StartingLifeAdd with CommanderMonoColor "W"): as the
// game begins the owner's starting life total (CR 103.4) is ten more, and that
// total is the player's own starting life total for the rest of the game
// (Player.StartingLife), so the attack trigger compares against it. It applies
// only while Theopholos is a commander in the command zone as the game begins
// and the combined colour identity of the owner's commanders is exactly white
// (CR 903.4). The attack trigger is an intervening "if" (CR 603.4), read as the
// attack is declared and again as it resolves. Partner is the deck checker's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "aecb67cf-59e9-4afc-b2ad-5827ae31c5cc",
		Name:            "Theopholos, Order Acolyte",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"partner"},
		Pregame:         &game.ConspiracyPregame{CommanderMonoColor: "W", StartingLifeAdd: 10},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfPlayers("your life total is greater than your starting life total",
				effects.PlayerReads{effects.LifeAtLeast(game.FootprintYou)}, effects.B25LifeAboveStarting,
				effects.WheneverThisAttacks("Theopholos — creatures you control get +1/+1 until end of turn",
					effects.Do(effects.BoostUntilEOT{Match: effects.And(effects.Creature(), effects.YouControl()), Power: 1, Toughness: 1, Label: "Theopholos — +1/+1"}))),
		},
	})
}
