package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// suspend.go — #659: suspend (CR 702.62).
//
// "Suspend 3—{R}" is two numbers and a card file should spell out
// exactly those two. Everything else belongs to the keyword and the
// engine carries it: the special action's timing window, the time
// counters, the exile-zone upkeep countdown, the free cast when the
// last counter comes off, and the haste on the creature that results.
//
// In particular the card file does NOT write the two triggers.
// `buildDef` grows them from the declaration
// (game.SuspendUpkeepTrigger and, since #990, game.
// SuspendLastCounterTrigger), so three cards cannot spell them three
// ways and the fourth cannot forget one — the same bargain `Cycling`
// makes for its zone and its discard cost.

// Suspend is "Suspend N—<cost>" — CR 702.62a. `n` is the number of
// time counters and `cost` is the printed suspend cost.
//
// Give it to the card the way its oracle text reads:
//
//	SpecialActions: []game.SpecialAction{Suspend(1, "{R}")},   // Rift Bolt
//	SpecialActions: []game.SpecialAction{Suspend(3, "{0}")},   // Lotus Bloom
//
// A suspend cost of "{0}" is a real printed cost and not an omission
// — Lotus Bloom's is free — so it is passed as written rather than
// left empty.
func Suspend(n int, cost string) game.SpecialAction {
	return game.SpecialAction{
		Kind:     game.SpecialActionSuspend,
		Cost:     cost,
		Counters: n,
		Label:    game.SuspendLabel(n, cost),
	}
}

// SuspendX is "Suspend X—<cost>. X can't be 0." (Aeon Chronicler, #5537,
// CR 702.62a): `cost` has an {X}, the X is chosen as the special action is
// taken (CR 107.3d), paid in that {X}, and the card is exiled with that many
// time counters. X is at least 1 (game.SpecialActionXFloor).
//
//	SpecialActions: []game.SpecialAction{SuspendX("{X}{3}{U}")},   // Aeon Chronicler
func SuspendX(cost string) game.SpecialAction {
	return game.SpecialAction{
		Kind:          game.SpecialActionSuspend,
		Cost:          cost,
		CountersFromX: true,
		Label:         game.SuspendXLabel(cost),
	}
}

// CommanderSuspend is "Commander Suspend N — <cost> (You can suspend this
// from your hand or the command zone. If it's your commander, command tax
// applies to the suspend. The rest all works like suspend.)" (S8-15,
// Groaaaaag, Hungry Monster): Suspend(n, cost) from the hand, and the same
// offer from the command zone, where a commander pays the commander tax
// (CR 903.8) on top of the suspend cost and the suspend counts toward the
// next tax (game.SpecialAction.CommanderTax, game/commander_followups.go).
//
//	SpecialActions: CommanderSuspend(4, "{B}{G}"),
func CommanderSuspend(n int, cost string) []game.SpecialAction {
	hand := Suspend(n, cost)
	hand.Label = "Commander " + hand.Label
	command := hand
	command.Zone = game.ZoneCommand
	command.CommanderTax = true
	return []game.SpecialAction{hand, command}
}
