package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_answers_test.go is #6626's Config.KeepAnswers.

func noKeepAnswers() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.KeepAnswers = false
	return heuristic.NewWithConfig(c)
}

// keepTable is the end step before the bot's turn (seat 2 active, seat 0
// next), where #6596 lets instant removal go: the bot holds Mortify and
// extra, seat 1 has target, and every opponent holds opponentCards cards.
func keepTable(t *testing.T, target protocol.CardView, opponentCards int, extra ...protocol.CardView) (aiseat.Input, string) {
	t.Helper()
	mine := cardID(20)
	hand := append([]protocol.CardView{myMortify(mine)}, extra...)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withHandCount(opponentCards)), newSeat(2, withHandCount(opponentCards))},
		withBattlefield(append([]protocol.CardView{target}, manaLands(3, 0, 100)...)...),
		withTurn(9, 2, "end"),
	)
	v.Turn.PriorityHolder = 0
	label := "Mortify the " + target.Name
	return input(0, v, passMove(0), castMove(t, 0, mine, label, cardTarget(target.InstanceID))), label
}

func TestTheOnlyAnswerIsKeptForARealThreat(t *testing.T) {
	small := creature(cardID(1), 1, "Bear", 2, 2, func(c *protocol.CardView) { c.IsCommander = true })
	rock := artifact(cardID(1), 1, "Mind Stone")
	big := creature(cardID(1), 1, "Dragon", 6, 6, func(c *protocol.CardView) { c.Abilities = []string{"flying"} })
	second := myMortify(cardID(21))
	second.Name = "Hero's Downfall"
	for _, tc := range []struct {
		name   string
		target protocol.CardView
		cards  int
		extra  []protocol.CardView
		keep   bool
	}{
		{"a 2/2 commander", small, 5, nil, true},
		{"a mana rock", rock, 5, nil, true},
		{"a 6/6 flyer", big, 5, nil, false},
		{"a mana rock, a second answer in hand", rock, 5, []protocol.CardView{second}, false},
		{"a 2/2 commander, no card left to come", small, 0, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := keepTable(t, tc.target, tc.cards, tc.extra...)
			if got := chose(t, in, decide(t, noKeepAnswers(), in)); got != label {
				t.Fatalf("with the keep off the heuristic chose %q, want %q: the test shows nothing", got, label)
			}
			d := decide(t, heuristic.New(), in)
			got := chose(t, in, d)
			if tc.keep && got != "Pass priority" {
				t.Errorf("chose %q (%q), want the answer kept", got, d.Reason)
			}
			if !tc.keep && got != label {
				t.Errorf("chose %q (%q), want %q", got, d.Reason, label)
			}
		})
	}
	if heuristic.BaselineConfig().KeepAnswers {
		t.Fatal("baseline must spend answers as before")
	}
}

// A second instant answer halves the bar: the 2/2 commander is worth one
// of two answers, not the only one.
func TestASecondAnswerLowersTheBar(t *testing.T) {
	small := creature(cardID(1), 1, "Bear", 2, 2)
	second := myMortify(cardID(21))
	second.Name = "Hero's Downfall"
	in, label := keepTable(t, small, 5)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Fatalf("one answer: chose %q, want it kept", got)
	}
	in, label = keepTable(t, small, 5, second)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != label {
		t.Fatalf("two answers: chose %q, want %q", got, label)
	}
}

// A permanent whose row fires on the bot's draw (Sheoldred) is killed in
// the bot's upkeep, before the draw step, not held for the main phase.
func TestRemovalKillsADrawPunisherInTheUpkeep(t *testing.T) {
	for _, declared := range []bool{true, false} {
		sheoldred := creature(cardID(1), 1, "Sheoldred", 4, 5, func(c *protocol.CardView) {
			c.Abilities = []string{"deathtouch"}
			row := protocol.AbilityRowView{Kind: "triggered", Label: "An opponent loses 2 life"}
			if declared {
				row.Purpose = &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 2}
			}
			c.AbilityRows = []protocol.AbilityRowView{row}
		})
		mine := cardID(20)
		v := newView(
			[]protocol.PlayerView{newSeat(0, withHand(myMortify(mine))), newSeat(1, withHandCount(5))},
			withBattlefield(append([]protocol.CardView{sheoldred}, manaLands(3, 0, 100)...)...),
			withTurn(9, 0, "upkeep"),
		)
		in := input(0, v, passMove(0), castMove(t, 0, mine, "Mortify Sheoldred", cardTarget(sheoldred.InstanceID)))
		got := chose(t, in, decide(t, heuristic.New(), in))
		want := "Mortify Sheoldred"
		if !declared {
			want = "Pass priority"
		}
		if got != want {
			t.Errorf("declared=%v: chose %q, want %q", declared, got, want)
		}
		if declared {
			if old := chose(t, in, decide(t, noKeepAnswers(), in)); old != "Pass priority" {
				t.Errorf("with the keep off: chose %q, want the cast held for the main phase", old)
			}
		}
	}
}
