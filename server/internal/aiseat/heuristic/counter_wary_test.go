package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_wary_test.go is #7978 (ADR 0246): bot74's seed 7400407, turn 4,
// cut down. The bot's commander, Lord Windgrace, is on offer with five
// lands; an azorius-counters seat has three Islands untapped and six cards
// in hand. Cast into that mana it was countered by Force of Negation, then
// by Unwind, then by Counterspell.

type waryTable struct {
	openIslands   int
	tappedIslands int
	oppHand       int
	oppBlue       bool
	bait          bool
	seen          int
	life          int
	// oppBodies is how many 6/6s the opposing seat has (#10016).
	oppBodies int
}

func (tc waryTable) input(t *testing.T) aiseat.Input {
	t.Helper()
	windgrace := creature(cardID(999), 0, "Lord Windgrace", 4, 4, commander())
	windgrace.ManaCost = "{4}{G}"
	windgrace.Colors = []string{"G"}
	var hand []protocol.CardView
	if tc.bait {
		bear := creature(cardID(5), 0, "Grizzly Bears", 2, 2)
		bear.ManaCost = "{1}{G}"
		hand = append(hand, bear)
	}
	opts := []seatOpt{withHand(hand...)}
	if tc.life > 0 {
		opts = append(opts, withLife(tc.life))
	}
	me := newSeat(0, opts...)
	me.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{windgrace}}
	opp := newSeat(1, withHandCount(tc.oppHand))
	oppCmdr := creature(cardID(998), 1, "Opposing Commander", 3, 3, commander())
	if tc.oppBlue {
		oppCmdr.Colors = []string{"W", "U"}
	} else {
		oppCmdr.Colors = []string{"R"}
	}
	opp.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{oppCmdr}}
	var bf []protocol.CardView
	for i := range 7 {
		bf = append(bf, planForest(cardID(30+i)))
	}
	island := func(id string, tap bool) protocol.CardView {
		c := land(id, 1)
		c.Name, c.TypeLine = "Island", "Basic Land — Island"
		c.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{U}"}}
		c.Tapped = tap
		return c
	}
	for i := range tc.openIslands {
		bf = append(bf, island(cardID(60+i), false))
	}
	for i := range tc.tappedIslands {
		bf = append(bf, island(cardID(70+i), true))
	}
	for i := range tc.oppBodies {
		bf = append(bf, creature(cardID(80+i), 1, "Opposing Giant", 6, 6))
	}
	vopts := []viewOpt{withBattlefield(bf...), withTurn(4, 0, "precombat_main")}
	if tc.seen > 0 {
		var log []protocol.LogEvent
		for i := range tc.seen {
			log = append(log, protocol.LogEvent{Seq: uint64(10 + i), Kind: protocol.LogCounter, Seat: 1})
		}
		vopts = append(vopts, withLog(log...))
	}
	v := newView([]protocol.PlayerView{me, opp, newSeat(2), newSeat(3)}, vopts...)
	mv := []legal.Move{passMove(0), commandCastMove(t, 0, windgrace.InstanceID, "Cast Lord Windgrace")}
	if tc.bait {
		mv = append(mv, castMove(t, 0, cardID(5), "Cast Grizzly Bears"))
	}
	return input(0, v, mv...)
}

func waryPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.WaryOfOpenCounters = on
	// These positions price the held chance as the risk (#9957 off): they
	// test the hold, not counter_spent.go's share.
	c.CounterRiskSpent = false
	return heuristic.NewWithConfig(c)
}

func TestCommanderWaitsOutOpenCounterMana(t *testing.T) {
	for _, tc := range []struct {
		name string
		tab  waryTable
		want string // "" is the pass
		off  string
	}{
		{"three Islands open, six cards", waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1}, "", "Cast Lord Windgrace"},
		{"with a bait in hand", waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1, bait: true}, "Cast Grizzly Bears", ""},
		{"Islands tapped", waryTable{tappedIslands: 3, oppHand: 6, oppBlue: true, seen: 1}, "Cast Lord Windgrace", "Cast Lord Windgrace"},
		{"empty hand", waryTable{openIslands: 3, oppHand: 0, oppBlue: true, seen: 1}, "Cast Lord Windgrace", "Cast Lord Windgrace"},
		{"no blue commander", waryTable{openIslands: 3, oppHand: 6}, "Cast Lord Windgrace", "Cast Lord Windgrace"},
		{"the bot at 8 life", waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1, life: 8}, "Cast Lord Windgrace", "Cast Lord Windgrace"},
		// #10016: at 14 life facing 24 power, nothing waits for a later turn.
		{"facing a lethal attack", waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1, life: 14, oppBodies: 4}, "Cast Lord Windgrace", "Cast Lord Windgrace"},
		{"facing a lethal attack with a bait", waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1, life: 14, oppBodies: 4, bait: true}, "Cast Lord Windgrace", ""},
		{"facing a small attack with a bait", waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1, life: 14, oppBodies: 1, bait: true}, "Cast Grizzly Bears", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := tc.tab.input(t)
			d := decide(t, waryPolicy(true), in)
			got := chose(t, in, d)
			t.Logf("on: %q (%s)", got, d.Reason)
			if !matches(got, tc.want) {
				t.Errorf("on: chose %q (%s), want %q", got, d.Reason, orPass(tc.want))
			}
			d = decide(t, waryPolicy(false), in)
			got = chose(t, in, d)
			t.Logf("off: %q (%s)", got, d.Reason)
			if tc.off != "" && !matches(got, tc.off) {
				t.Errorf("off: chose %q (%s), want %q", got, d.Reason, tc.off)
			}
		})
	}
	if heuristic.BaselineConfig().WaryOfOpenCounters {
		t.Fatal("BaselineConfig must leave WaryOfOpenCounters off")
	}
}

// A key spell waits on at most two turns: on the third it is cast,
// whatever the risk.
func TestCommanderWaitsAtMostTwoTurns(t *testing.T) {
	p := waryPolicy(true)
	tab := waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1}
	for turn, want := range []string{"", "", "Cast Lord Windgrace"} {
		in := tab.input(t)
		in.View.Turn.Seq = 4 + 4*turn
		in.View.Turn.Number = 4 + 4*turn
		d := decide(t, p, in)
		if got := chose(t, in, d); !matches(got, want) {
			t.Errorf("wait %d: chose %q (%s), want %q", turn+1, got, d.Reason, orPass(want))
		}
	}
}

func matches(got, want string) bool {
	if want == "" {
		return strings.HasPrefix(got, "Pass") || got == "pass" || got == "<decline>"
	}
	return got == want
}

func orPass(s string) string {
	if s == "" {
		return "the pass"
	}
	return s
}

// #10016: the lethal read is its own switch. Off, the bot at 14 facing
// 24 power still baits with the Bears, as on develop.
func TestCounterWaryLethalSwitch(t *testing.T) {
	c := heuristic.DefaultConfig()
	c.CounterWaryReadsLethal = false
	c.CounterRiskSpent = false // the held chance is the risk here (#9957)
	in := waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1, life: 14, oppBodies: 4, bait: true}.input(t)
	d := decide(t, heuristic.NewWithConfig(c), in)
	if got := chose(t, in, d); got != "Cast Grizzly Bears" {
		t.Errorf("with CounterWaryReadsLethal off chose %q (%s), want the bait", got, d.Reason)
	}
	if heuristic.BaselineConfig().CounterWaryReadsLethal || !heuristic.DefaultConfig().CounterWaryReadsLethal {
		t.Error("want CounterWaryReadsLethal on in DefaultConfig and off in BaselineConfig")
	}
}

// #10016's first measurement, seed 13110210 turn 8, in small: facing a
// lethal attack, a bait that is an answer is still cast first.
func TestCounterWaryLethalKeepsAnAnswerFirst(t *testing.T) {
	tab := waryTable{openIslands: 3, oppHand: 6, oppBlue: true, seen: 1, life: 14, oppBodies: 4, bait: true}
	in := tab.input(t)
	// The bait is a removal spell now.
	for i := range in.View.Seats[0].Hand.Cards {
		if c := &in.View.Seats[0].Hand.Cards[i]; c.Name == "Grizzly Bears" {
			c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}}
		}
	}
	c := heuristic.DefaultConfig()
	c.CounterRiskSpent = false // the held chance is the risk here (#9957)
	d := decide(t, heuristic.NewWithConfig(c), in)
	if got := chose(t, in, d); got != "Cast Grizzly Bears" {
		t.Errorf("chose %q (%s), want the answer first", got, d.Reason)
	}
}
