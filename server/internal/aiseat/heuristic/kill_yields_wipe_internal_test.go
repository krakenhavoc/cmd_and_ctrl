package heuristic

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// killOverWipeLine is the kill line's first cast. Ambition's Cost and Pull
// from Tomorrow for X=4 each pay Y'shtola's drain for the same kill, and
// since #9291 the tie goes to the one the scorer prices higher, not the
// last one tried.
const killOverWipeLine = "Cast Ambition's Cost"

// isWipeCast reports a cast of the window's Farewell or Day of Judgment.
func isWipeCast(label string) bool {
	return strings.HasPrefix(label, "Cast Farewell") || label == "Cast Day of Judgment"
}

// TestKillYieldsToABiggerWipe is #10083's window (seed 3222002, round
// 6): at 33 life against 33 power, the bot holds Farewell and Day of
// Judgment, and a Y'shtola line finishes a seat at 3 life with two
// creatures. Under the switch the wipe is cast; off, the kill line.
func TestKillYieldsToABiggerWipe(t *testing.T) {
	in := loadWindow(t, "10083-kill-over-wipe")
	if got := decideLabel(t, DefaultConfig(), in); !isWipeCast(got) {
		t.Errorf("chose %q, want Farewell or Day of Judgment", got)
	}
	off := DefaultConfig()
	off.KillYieldsToWipe = false
	if got := decideLabel(t, off, in); got != killOverWipeLine {
		t.Errorf("switch off: chose %q, want %q as before", got, killOverWipeLine)
	}
}

// TestKillThatEndsTheGameKeepsItsLine: with the other two opponents out
// of the game the same kill wins it, and the line is cast.
func TestKillThatEndsTheGameKeepsItsLine(t *testing.T) {
	in := loadWindow(t, "10083-kill-over-wipe")
	for i := range in.View.Seats {
		if s := &in.View.Seats[i]; s.ID != in.Seat.String() && s.Name != "heuristic1" {
			s.Eliminated = true
		}
	}
	if got := decideLabel(t, DefaultConfig(), in); got != killOverWipeLine {
		t.Errorf("chose %q, want the game-ending %q", got, killOverWipeLine)
	}
}

// TestKillKeepsItsLineBesideASmallWipe: with the green board down to its
// smallest creature the wipe is worth less than a kill, and the line is
// cast.
func TestKillKeepsItsLineBesideASmallWipe(t *testing.T) {
	in := loadWindow(t, "10083-kill-over-wipe")
	var green string
	for i := range in.View.Seats {
		if in.View.Seats[i].Name == "heuristic3" {
			green = in.View.Seats[i].ID
		}
	}
	cards := in.View.Battlefield.Cards[:0]
	kept := false
	for _, c := range in.View.Battlefield.Cards {
		if c.Controller == green && isCreature(&c) {
			if kept {
				continue
			}
			kept = true
		}
		cards = append(cards, c)
	}
	in.View.Battlefield.Cards = cards
	if got := decideLabel(t, DefaultConfig(), in); got != killOverWipeLine {
		t.Errorf("chose %q, want %q beside a small wipe", got, killOverWipeLine)
	}
}

// TestKillKeepsItsLineWhenTheManaPaysForBoth: with six more untapped
// Plains the line and the wipe both fit, so the kill goes first.
func TestKillKeepsItsLineWhenTheManaPaysForBoth(t *testing.T) {
	in := loadWindow(t, "10083-kill-over-wipe")
	var plains *protocol.CardView
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Controller == in.Seat.String() && c.Name == "Plains" {
			plains = c
		}
	}
	if plains == nil {
		t.Fatal("the window has no Plains of the bot's")
	}
	for range 6 {
		c := *plains
		c.InstanceID = uuid.NewString()
		c.Tapped = false
		in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, c)
	}
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	d, ok := p.lethalLine(st, in.Moves)
	if !ok {
		t.Fatal("no kill line with the extra mana")
	}
	if got := in.Moves[d.Index].Label; got != killOverWipeLine {
		t.Errorf("line starts with %q, want %q", got, killOverWipeLine)
	}
}
