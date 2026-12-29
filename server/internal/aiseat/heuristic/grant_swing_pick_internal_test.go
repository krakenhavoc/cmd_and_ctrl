package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

const graspAt = "Cast Infernal Grasp targeting "

func grantSwingOff() Config {
	c := DefaultConfig()
	c.LethalSwingAimsAtGrant = false
	return c
}

// graspSeat is the bot's seat in #10081's window.
func graspSeat(t *testing.T, in aiseat.Input) int {
	t.Helper()
	for i := range in.View.Seats {
		if in.View.Seats[i].ID == in.Seat.String() {
			return i
		}
	}
	t.Fatal("no seat for the bot")
	return -1
}

// TestGraspGoesAtTheArchetype is #10081's window (look28, seed 2828202,
// round 7): on 10 life in heuristic0's beginning of combat, Archetype of
// Imagination gives flying to six attackers (18 power) and takes it from
// the bot's blockers. The bot cast Infernal Grasp at Zimone and died to
// the other five. It now kills the Archetype, so its five blockers stand.
func TestGraspGoesAtTheArchetype(t *testing.T) {
	in := loadWindow(t, "10081-grasp-before-archetype")
	if got, want := decideLabel(t, DefaultConfig(), in), graspAt+"Archetype of Imagination"; got != want {
		t.Errorf("chose %q, want %q", got, want)
	}
	if got, want := decideLabel(t, grantSwingOff(), in), graspAt+"Zimone, Mystery Unraveler"; got != want {
		t.Errorf("switch off: chose %q, want %q as the game did", got, want)
	}
}

// TestGraspKeepsItsPickWhenTheSwingFallsShort: at 30 life the swing
// doesn't kill the bot, and the pick is the decision's.
func TestGraspKeepsItsPickWhenTheSwingFallsShort(t *testing.T) {
	in := loadWindow(t, "10081-grasp-before-archetype")
	in.View.Seats[graspSeat(t, in)].Life = 30
	if got, want := decideLabel(t, DefaultConfig(), in), decideLabel(t, grantSwingOff(), in); got != want {
		t.Errorf("chose %q, want %q as with the switch off", got, want)
	}
}

// TestGraspKeepsItsPickWhenAnotherSourceGrantsFlying: with a second
// permanent granting the same creatures flying, the Archetype gone takes
// nothing off the swing, and the pick is the decision's.
func TestGraspKeepsItsPickWhenAnotherSourceGrantsFlying(t *testing.T) {
	in := loadWindow(t, "10081-grasp-before-archetype")
	grants, other := -1, -1
	for i := range in.View.Battlefield.Cards {
		switch in.View.Battlefield.Cards[i].Name {
		case "Archetype of Imagination":
			grants = i
		case "Kianne, Corrupted Memory":
			other = i
		}
	}
	if grants < 0 || other < 0 {
		t.Fatal("window changed: want the Archetype and Kianne")
	}
	in.View.Battlefield.Cards[other].KeywordGrants = append(in.View.Battlefield.Cards[other].KeywordGrants, in.View.Battlefield.Cards[grants].KeywordGrants...)
	if got, want := decideLabel(t, DefaultConfig(), in), decideLabel(t, grantSwingOff(), in); got != want {
		t.Errorf("chose %q, want %q as with the switch off", got, want)
	}
}

// TestGraspInMyOwnTurnKeepsItsPick: the rule reads an opponent's attack
// to come, so with the bot the active seat the pick is the decision's.
func TestGraspInMyOwnTurnKeepsItsPick(t *testing.T) {
	in := loadWindow(t, "10081-grasp-before-archetype")
	in.View.Turn.ActiveSeat = graspSeat(t, in)
	if got, want := decideLabel(t, DefaultConfig(), in), decideLabel(t, grantSwingOff(), in); got != want {
		t.Errorf("chose %q, want %q as with the switch off", got, want)
	}
}
