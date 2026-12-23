package mcpseat

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// logOf numbers entries from seq.
func logOf(seq uint64, es ...protocol.LogEvent) []protocol.LogEvent {
	for i := range es {
		es[i].Seq = seq + uint64(i)
	}
	return es
}

func step(turn int, who, name string) protocol.LogEvent {
	return protocol.LogEvent{Kind: protocol.LogStep, Turn: turn, Text: fmt.Sprintf("Turn %d (round 1) — %q · %s", turn, who, name)}
}

func TestTheLogKeepsOneLineATurnAndFoldsRepeatingChains(t *testing.T) {
	es := []protocol.LogEvent{
		step(4, "Ann", "end"), // the turn already shown
		step(5, "Bob", "untap"), step(5, "Bob", "upkeep"), step(5, "Bob", "precombat main"),
		{Kind: protocol.LogCast, Text: "Bob cast Conqueror", Turn: 5},
	}
	for range 7 {
		es = append(es,
			protocol.LogEvent{Kind: protocol.LogTrigger, Text: "Tenacity triggers"},
			protocol.LogEvent{Kind: protocol.LogLife, Text: "Cy lost 4 life", Seat: 2},
			protocol.LogEvent{Kind: protocol.LogLife, Text: "Bob gained 4 life", Seat: 1})
	}
	got := tidyLog(es, 4, 0, nameWrapper{})
	want := []string{
		"«Turn 5 (round 1) — \"Bob\"»", "«Bob cast Conqueror»",
		"«Tenacity triggers»", "«Cy lost 4 life»", "«Bob gained 4 life» [these 3 lines happened 7 times in a row]",
	}
	if strings.Join(got.lines, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got.lines, "\n"), strings.Join(want, "\n"))
	}
	n := 0
	for _, w := range got.weights {
		n += w
	}
	if n != 23 {
		t.Errorf("the lines stand for %d entries, want 23", n)
	}
}

func TestACutTakesRoutineLinesBeforeTheSpellThatMattered(t *testing.T) {
	es := []protocol.LogEvent{{Kind: protocol.LogCast, Text: "Bob cast The Meathook Massacre", Seat: 1}}
	for i := range 40 {
		es = append(es, protocol.LogEvent{Kind: protocol.LogLife, Text: fmt.Sprintf("Cy now has %d", i), Seat: 2})
	}
	es = append(es, protocol.LogEvent{Kind: protocol.LogLife, Text: "Agent lost 5 life", Seat: 0})
	got := tidyLog(es, 0, 0, nameWrapper{})
	shared := got
	got.keepLast(3)
	if s := strings.Join(got.lines, "|"); s != "«Bob cast The Meathook Massacre»|«Cy now has 39»|«Agent lost 5 life»" || got.dropped != 39 {
		t.Errorf("kept %s, dropped %d", s, got.dropped)
	}
	if len(shared.lines) != 42 || shared.lines[1] != "«Cy now has 0»" {
		t.Error("the cut changed the caller's copy")
	}
}

// One long turn of bounces and spell copies, as a Hullbreaker Horror deck
// plays it, holds more than an answer shows without a routine line in it.
func TestACutKeepsWhoCastWhatThroughALongTurn(t *testing.T) {
	es := []protocol.LogEvent{step(5, "Bob", "upkeep")}
	for i := range 20 {
		es = append(es,
			protocol.LogEvent{Kind: protocol.LogCast, Text: fmt.Sprintf("Bob cast Spell %d", i), Seat: 1},
			protocol.LogEvent{Kind: protocol.LogZone, Text: fmt.Sprintf("Pest %d was returned to hand", i), OldZone: "battlefield", NewZone: "hand"},
			protocol.LogEvent{Kind: protocol.LogZone, Text: fmt.Sprintf("Pest %d ceased to exist", i), OldZone: "hand"},
			protocol.LogEvent{Kind: protocol.LogTriggersOrdered, Text: fmt.Sprintf("%d triggers in order", i)})
	}
	got := tidyLog(es, 4, 0, nameWrapper{})
	got.keepLast(sinceLogLines)
	s := strings.Join(got.lines, "\n")
	if n := strings.Count(s, "Bob cast Spell"); n != 20 {
		t.Errorf("kept %d of 20 casts:\n%s", n, s)
	}
	if n := strings.Count(s, "returned to hand"); n != 9 || strings.Contains(s, "ceased to exist") || strings.Contains(s, "triggers in order") {
		t.Errorf("kept %d bounces, want the last 9 and no routine line:\n%s", n, s)
	}
	if !strings.HasPrefix(s, "«Turn 5") || got.dropped != 51 {
		t.Errorf("dropped %d, want 51 and the turn's line kept:\n%s", got.dropped, s)
	}
}

// The wire's log holds the newest entries only. What scrolled out of it
// between two decisions still reaches the next one, once.
func TestEntriesThatLeftTheWiresLogAreStillShown(t *testing.T) {
	s := &Seat{sess: &savedSession{}}
	see := func(es []protocol.LogEvent) {
		s.view = &protocol.GameView{Log: es}
		s.noteViewLocked(s.view, false)
	}
	see(logOf(1, protocol.LogEvent{Text: "one"}, protocol.LogEvent{Text: "two"}))
	see(logOf(2, protocol.LogEvent{Text: "two, grown"}, protocol.LogEvent{Text: "three"}))
	if got := strings.Join(s.takeLogLocked(0).lines, "|"); got != "«one»|«two, grown»|«three»" {
		t.Errorf("got %s", got)
	}
	see(logOf(3, protocol.LogEvent{Text: "three"}, protocol.LogEvent{Text: "four"}))
	if got := strings.Join(s.takeLogLocked(0).lines, "|"); got != "«four»" {
		t.Errorf("second answer got %s", got)
	}
}

func TestAnEliminatedSeatIsToldWhyOnceThenWaits(t *testing.T) {
	f := newFakeServer(t)
	s := newTestSeat(t, nil)
	joinFake(t, f, s)
	v := activeView(f)
	v.Seats[0].Eliminated = true
	v.Log = logOf(1,
		protocol.LogEvent{Kind: protocol.LogCast, Text: "Bob cast Bloodthirsty Conqueror", Seat: 1, Turn: 28},
		protocol.LogEvent{Kind: protocol.LogEliminated, Text: "Agent lost the game (0 or less life)", Seat: 0, Turn: 28},
		protocol.LogEvent{Kind: protocol.LogCast, Text: "Bob cast Afterwards", Seat: 1, Turn: 28})
	f.setState(v, nil, false)
	r, _ := s.WaitForDecision(context.Background(), WaitInput{TimeoutS: 5})
	for _, want := range []string{"status: eliminated", "your elimination (turn 28): «you (seat 0) lost the game (0 or less life)»", "Bloodthirsty Conqueror"} {
		if !strings.Contains(r.Text, want) {
			t.Errorf("missing %q in\n%s", want, r.Text)
		}
	}
	if strings.Contains(r.Text, "Afterwards") {
		t.Errorf("the log runs past the elimination:\n%s", r.Text)
	}
	r, _ = s.WaitForDecision(context.Background(), WaitInput{TimeoutS: 1})
	if !strings.Contains(r.Text, "status: waiting") || !strings.Contains(r.Text, "You are out of the game") {
		t.Errorf("a second call does not wait:\n%s", r.Text)
	}

	v.State = "ended"
	v.Outcome = &protocol.OutcomeView{Kind: "win", Winner: f.oppID.String(), Cause: "last_standing"}
	f.setState(v, nil, false)
	for range 2 {
		r, _ = s.WaitForDecision(context.Background(), WaitInput{TimeoutS: 5})
		if !strings.Contains(r.Text, "your elimination (turn 28)") || !strings.Contains(r.Text, "Afterwards") || strings.Contains(r.Text, "Conqueror") {
			t.Errorf("game over:\n%s", r.Text)
		}
	}
}

func TestACommanderThatLeftIsStillNamed(t *testing.T) {
	s := &Seat{sess: &savedSession{}}
	seats := []protocol.PlayerView{{ID: "a", Name: "Ann"}, {ID: "b", Name: "Bob", Seat: 1}}
	seats[1].Command.Cards = []protocol.CardView{{InstanceID: "cmd", Name: "Betor", Owner: "b", IsCommander: true}}
	s.view = &protocol.GameView{Seats: seats}
	s.noteViewLocked(s.view, false)
	seats[1].Command.Cards = nil
	seats[0].CommanderDamage = map[string]int{"cmd": 6}
	if got := compactBoard(s.view, "a", s.commanders, sinceLog{}, nil); !strings.Contains(got, "commander damage taken: 6 from Betor («Bob»'s)") {
		t.Errorf("not named:\n%s", got)
	}
}
