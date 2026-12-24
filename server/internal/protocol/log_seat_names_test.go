package protocol

import (
	"encoding/json"
	"strings"
	"testing"
)

// A stored line of every kind reads back into its parts, whatever the
// players and the cards are called (#7969): only the renamed seat's name
// changes, and the line is the one that would have been written had the
// seat had its new name all along.
func TestRenameSeatsInLogTextReadsEveryKind(t *testing.T) {
	const now = "Deleted player"
	anyCard := func(string, int, int) bool { return true }
	seat := func(i int) *int { return &i }
	for name, was := range map[string][]string{
		"plain":                    {"Persephone", "Bo"},
		"part of another name":     {"Al", "Alan"},
		"one letter":               {"a", "Bo"},
		"the same name twice":      {"Sam", "Sam"},
		"quotes and accents":       {`Zoë "Z" O'Dell`, "Bo"},
		"a word of the sentence":   {"card", "library"},
		"a card's name":            {"Island", "Bo"},
		"the start of the card's":  {"Isl", "Bo"},
		"spaces and a parenthesis": {"The One (1)", "Bo"},
	} {
		lines := 0
		for kind := range replayLogKinds {
			for _, e := range []LogEvent{
				{Seat: 0, Amount: 1},
				{Seat: 0, Amount: 3, CardID: "c", Target: "t", Label: "Island — a card", Choice: "Island", OldZone: "library", NewZone: "battlefield"},
				{Seat: 1, TargetSeat: seat(0), CardID: "c", Label: "draw", Amount: 2, NewZone: "hand", OldZone: "hand"},
				{Seat: 0, TargetSeat: seat(1), CardID: "c", Cause: "effect"},
				{Seat: 0, TargetSeat: seat(0), Turn: 3, Round: 1, Step: "precombat_main"},
				{Seat: 1, Seats: []int{1, 0}, Votes: []string{"Island", "x"}, Cause: "effect", CardID: "c"},
				{Seat: NoSeat, Seats: []int{0}, Amount: 1},
			} {
				e.Kind = kind
				names := func(n0 string) LogEvent {
					e, all := e, []string{n0, was[1]}
					if e.Seat != NoSeat {
						e.actorName = all[e.Seat]
					}
					if e.TargetSeat != nil {
						e.targetSeatName = all[*e.TargetSeat]
					}
					for _, s := range e.Seats {
						e.seatNames = append(e.seatNames, all[s])
					}
					e.revealNames = []string{"Island", "Bala Ged Recovery"}[:min(max(e.Amount, 1), 2)]
					if e.Amount > 2 {
						e.revealNames = append(e.revealNames, "Alms Beast, the card")
					}
					return e
				}
				for _, card := range []string{"Island", ""} {
					stored := names(was[0])
					stored.Text = renderLogText(stored, card, "Alms Beast")
					renamed := names(now)
					want := renderLogText(renamed, card, "Alms Beast")

					raw, err := json.Marshal(stored)
					if err != nil {
						t.Fatal(err)
					}
					var back LogEvent
					if err := json.Unmarshal(raw, &back); err != nil {
						t.Fatal(err)
					}
					got, ok := RenameSeatsInLogText(back, back, []SeatNames{{Was: []string{was[0], now}, Now: now}, {Was: []string{was[1]}, Now: was[1]}}, anyCard)
					if !ok || got != want {
						t.Errorf("%s: %s: %q\n read as %q, %v\n    want %q", name, kind, stored.Text, got, ok, want)
					}
					lines++
				}
			}
		}
		if lines < 200 {
			t.Fatalf("only %d lines tried", lines)
		}
	}
}

// Free text that a card's name cannot explain is refused, and so is a line
// this version would not write.
func TestRenameSeatsInLogTextRefusesWhatItCannotRead(t *testing.T) {
	seats := []SeatNames{{Was: []string{"Ann"}, Now: "x"}}
	noAnn := func(text string, from, to int) bool { return !strings.Contains(text[from:to], "Ann") }
	for _, e := range []LogEvent{
		{Kind: LogCast, Seat: 0, Text: "Ann cast Ann's Token"},
		{Kind: LogDraw, Seat: 0, Amount: 1, Text: "Ann takes a card"},
		{Kind: LogDraw, Seat: 0, Amount: 1, Text: "Bob drew a card"},
	} {
		if got, ok := RenameSeatsInLogText(e, e, seats, noAnn); ok {
			t.Errorf("%q read as %q", e.Text, got)
		}
	}
}

func TestSeatNameInLogText(t *testing.T) {
	for _, name := range []string{"Ann", "a", "drew 1 cards", "Deleted player"} {
		for _, e := range []LogEvent{
			{Kind: LogStep, Turn: 2, Round: 1, Step: "upkeep"},
			{Kind: LogStep, Step: "upkeep"},
			{Kind: LogDraw, Amount: 7},
			{Kind: LogLife, Amount: -3},
		} {
			e.actorName = name
			e.Text = renderLogText(e, "", "")
			if got, ok := SeatNameInLogText(e, 1); !ok || got != name {
				t.Errorf("%q: got %q, %v", e.Text, got, ok)
			}
		}
	}
	if got, ok := SeatNameInLogText(LogEvent{Kind: LogCast, Text: "Ann cast Ann"}, 1); ok {
		t.Errorf("a line with a card's name in it was read as %q", got)
	}
}
