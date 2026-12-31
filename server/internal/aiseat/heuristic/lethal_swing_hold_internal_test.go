package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

const bedevilAt = "Cast Bedevil targeting "

func lethalSwingOff() Config {
	c := DefaultConfig()
	c.LethalSwingKeepsRemoval = false
	return c
}

// bedevilSeat is the bot's seat in #10059's window.
func bedevilSeat(t *testing.T, in aiseat.Input) int {
	t.Helper()
	for i := range in.View.Seats {
		if in.View.Seats[i].ID == in.Seat.String() {
			return i
		}
	}
	t.Fatal("no seat for the bot")
	return -1
}

// TestBedevilWaitsForTheLethalAttack is #10059's window (look27, seed
// 2727403, round 8): on 7 life in heuristic1's precombat main phase, with
// a face-down 2/2, Gnarlwood Dryad and another face-down 2/2 able to
// attack and no blocker, the bot cast Bedevil at a summoning-sick Yedora.
// It now keeps the card for the attack.
func TestBedevilWaitsForTheLethalAttack(t *testing.T) {
	in := loadWindow(t, "10059-bedevil-before-combat")
	if got := decideLabel(t, DefaultConfig(), in); got != "Pass priority" {
		t.Errorf("chose %q, want to keep Bedevil for the attack", got)
	}
	// #10412 (stack_counter_trigger.go): Skinner's +1/+1 counter at Yedora
	// no longer releases the card either, so with the switch off it still
	// waits. With the trigger's printed clause unread, the stack releases
	// it as it did in the game.
	if got := decideLabel(t, lethalSwingOff(), in); got != "Pass priority" {
		t.Errorf("switch off: chose %q, want the counter trigger to release nothing (#10412)", got)
	}
	unreadTrigger(t, &in)
	if got, want := decideLabel(t, lethalSwingOff(), in), bedevilAt+"Yedora, Grave Gardener"; got != want {
		t.Errorf("switch off, trigger unread: chose %q, want %q as the game did", got, want)
	}
}

// unreadTrigger drops the printed clause of the window's one stack item,
// Obsessive Skinner's trigger, so the counter it puts is not read
// (#10412) and the item releases held removal at its target as #6691
// has it.
func unreadTrigger(t *testing.T, in *aiseat.Input) {
	t.Helper()
	if len(in.View.StackItems) != 1 {
		t.Fatal("window changed: want Skinner's trigger")
	}
	in.View.StackItems[0].AbilityText = ""
}

// TestBedevilGoesAtAnAttackerOnceDeclared is the same window with the
// three creatures attacking the bot: the card goes at one of them.
func TestBedevilGoesAtAnAttackerOnceDeclared(t *testing.T) {
	in := loadWindow(t, "10059-bedevil-before-combat")
	in.View.Turn.Step = "declare_attackers"
	in.View.Turn.Phase = "combat"
	attackers := map[string]bool{}
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Controller == in.View.Seats[in.View.Turn.ActiveSeat].ID && couldAttack(c) {
			c.AttackingTarget = in.Seat.String()
			attackers[c.Name] = true
		}
	}
	if len(attackers) == 0 {
		t.Fatal("no attackers in the window")
	}
	got := decideLabel(t, DefaultConfig(), in)
	if !strings.HasPrefix(got, bedevilAt) || !attackers[strings.TrimPrefix(got, bedevilAt)] {
		t.Errorf("chose %q, want Bedevil at an attacker (%v)", got, attackers)
	}
}

// TestBedevilIsCastWhenTheSwingFallsShort: at 8 life the 7 power doesn't
// kill the bot, and the card is spent as before.
func TestBedevilIsCastWhenTheSwingFallsShort(t *testing.T) {
	in := loadWindow(t, "10059-bedevil-before-combat")
	in.View.Seats[bedevilSeat(t, in)].Life = 8
	unreadTrigger(t, &in)
	if got, want := decideLabel(t, DefaultConfig(), in), decideLabel(t, lethalSwingOff(), in); got != want || !strings.HasPrefix(got, bedevilAt) {
		t.Errorf("chose %q, want %q as with the switch off, a Bedevil", got, want)
	}
}

// TestBedevilAnswersATriggerAtAnAttacker: with heuristic1's Obsessive
// Skinner trigger aimed at Gnarlwood Dryad, a creature of the swing, the
// hold stands aside and the card is cast as with the switch off.
func TestBedevilAnswersATriggerAtAnAttacker(t *testing.T) {
	in := loadWindow(t, "10059-bedevil-before-combat")
	dryad := ""
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Gnarlwood Dryad" {
			dryad = c.InstanceID
		}
	}
	if len(in.View.StackItems) != 1 || dryad == "" {
		t.Fatal("window changed: want Skinner's trigger and the Dryad")
	}
	in.View.StackItems[0].Targets[0].ID = dryad
	// A counter trigger releases nothing since #10412, so the item is one
	// whose clause is not read.
	unreadTrigger(t, &in)
	if got, want := decideLabel(t, DefaultConfig(), in), decideLabel(t, lethalSwingOff(), in); got != want {
		t.Errorf("chose %q, want %q as with the switch off", got, want)
	}
}
