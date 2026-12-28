package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lifespan_target_internal_test.go is #9465's Config.TargetsPriceLifespan,
// on the window of seed 13570700 where Ugin, the Ineffable's -3 destroyed a
// Deep Forest Hermit with two time counters.

const (
	hermitWindow = "vanishing-target-6f21a8b6-1076-s2"
	uginAt       = "Ugin, the Ineffable: −3: Destroy target permanent that's one or more colors. targeting "
	uginAtHermit = uginAt + "Deep Forest Hermit"
)

func lifespanPolicies() (on, off *Policy) {
	cfg := DefaultConfig()
	cfg.TargetsPriceLifespan = false
	return New(), NewWithConfig(cfg)
}

// hermitIn is the window's Deep Forest Hermit, edited.
func hermitIn(t *testing.T, edit func(in *aiseat.Input, c *protocol.CardView)) aiseat.Input {
	t.Helper()
	in := loadStrengthPosition(t, hermitWindow)
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Name == "Deep Forest Hermit" {
			if edit != nil {
				edit(&in, c)
			}
			return in
		}
	}
	t.Fatal("no Deep Forest Hermit")
	return in
}

func hermitTurns(t *testing.T, in aiseat.Input) (int, bool) {
	t.Helper()
	st := New().newState(in)
	for _, c := range st.bf {
		if c.Name == "Deep Forest Hermit" {
			return st.turnsLeft(c)
		}
	}
	t.Fatal("no Deep Forest Hermit")
	return 0, false
}

func TestRemovalSkipsTheVanishingHermit(t *testing.T) {
	on, off := lifespanPolicies()
	in := hermitIn(t, nil)
	if got := aimChosen(t, off, in); got != uginAtHermit {
		t.Errorf("with the switch off chose %q, want the game's Hermit", got)
	}
	if got := aimChosen(t, on, in); got == uginAtHermit {
		t.Errorf("chose %q", got)
	}
	for _, stays := range []string{"Exploration Broodship", "Ulvenwald Hydra"} {
		if h, v := aimValue(t, on, in, uginAtHermit), aimValue(t, on, in, uginAt+stays); h >= v {
			t.Errorf("the Hermit at %.2f, want less than %s at %.2f", h, stays, v)
		}
	}
}

func TestTargetPriceFollowsTheCountersLeft(t *testing.T) {
	on, off := lifespanPolicies()
	at := func(p *Policy, n int) float64 {
		return aimValue(t, p, hermitIn(t, func(_ *aiseat.Input, c *protocol.CardView) { c.Counters = map[string]int{"time": n} }), uginAtHermit)
	}
	one, two, three, many := at(on, 1), at(on, 2), at(on, 3), at(on, 12)
	if one >= two || two >= three || three >= many {
		t.Errorf("1, 2, 3 and 12 counters priced %.2f, %.2f, %.2f, %.2f: want them to rise", one, two, three, many)
	}
	if want := at(off, 12); many != want || at(off, 1) != want {
		t.Errorf("12 counters priced %.2f, and 1 with the switch off %.2f: want the whole %.2f", many, at(off, 1), want)
	}
	// A permanent that lost its abilities stays, whatever is on it.
	stripped := aimValue(t, on, hermitIn(t, func(_ *aiseat.Input, c *protocol.CardView) { c.AbilityRows = nil }), uginAtHermit)
	if strippedOff := aimValue(t, off, hermitIn(t, func(_ *aiseat.Input, c *protocol.CardView) { c.AbilityRows = nil }), uginAtHermit); stripped != strippedOff {
		t.Errorf("without vanishing priced %.2f, want %.2f", stripped, strippedOff)
	}
}

// Vanishing takes the permanent as the last counter comes off, fading at the
// upkeep after.
func TestTurnsLeftReadsVanishingAndFading(t *testing.T) {
	triggered := func(label string) []protocol.AbilityRowView {
		return []protocol.AbilityRowView{{Kind: "triggered", Label: label}}
	}
	for _, tc := range []struct {
		name, row, counter string
		n                  int
		ownStep            string // its controller's turn, at this step
		waiting            string // its own trigger on the stack
		want               int
		ok                 bool
	}{
		{"vanishing 1", vanishingLastLabel, "time", 1, "", "", 0, true},
		{"vanishing 2", vanishingLastLabel, "time", 2, "", "", 1, true},
		{"vanishing 3", vanishingLastLabel, "time", 3, "", "", 2, true},
		{"vanishing, no counter: never triggers", vanishingLastLabel, "time", 0, "", "", 0, false},
		{"vanishing 1, attack to come", vanishingLastLabel, "time", 1, "precombat_main", "", 1, true},
		{"vanishing 1, attack over", vanishingLastLabel, "time", 1, "postcombat_main", "", 0, true},
		{"vanishing 1, coming off", vanishingLastLabel, "time", 1, "upkeep", vanishingUpkeepLabel, 0, true},
		{"vanishing 2, coming off", vanishingLastLabel, "time", 2, "upkeep", vanishingUpkeepLabel, 1, true},
		{"vanishing, being sacrificed", vanishingLastLabel, "time", 0, "upkeep", vanishingLastLabel, 0, true},
		{"fading 0", fadingUpkeepLabel, "fade", 0, "", "", 0, true},
		{"fading 1", fadingUpkeepLabel, "fade", 1, "", "", 1, true},
		{"fading 2", fadingUpkeepLabel, "fade", 2, "", "", 2, true},
		{"fading 0, being sacrificed", fadingUpkeepLabel, "fade", 0, "upkeep", fadingUpkeepLabel, 0, true},
		{"fading 1, coming off", fadingUpkeepLabel, "fade", 1, "upkeep", fadingUpkeepLabel, 1, true},
		{"time counters alone", "Whenever this creature attacks, draw a card", "time", 1, "", "", 0, false},
	} {
		got, ok := hermitTurns(t, hermitIn(t, func(in *aiseat.Input, c *protocol.CardView) {
			c.AbilityRows, c.Counters, c.Tapped = triggered(tc.row), map[string]int{tc.counter: tc.n}, false
			if tc.ownStep != "" {
				in.View.Turn.ActiveSeat, in.View.Turn.Step = 0, tc.ownStep
			}
			if tc.waiting != "" {
				in.View.StackItems = append(in.View.StackItems, protocol.StackItemView{Kind: "triggered", SourceCardID: c.InstanceID, Controller: c.Controller, Label: tc.waiting})
			}
		}))
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s: %d turns, %v; want %d, %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

// A creature whose last turns decide the game keeps its price.
func TestVanishingCreatureThatDecidesTheGameKeepsItsPrice(t *testing.T) {
	on, off := lifespanPolicies()
	full := func(name string, in aiseat.Input) {
		t.Helper()
		if got, want := aimValue(t, on, in, uginAtHermit), aimValue(t, off, in, uginAtHermit); got != want || got <= 0 {
			t.Errorf("%s: priced %.2f, want the whole %.2f", name, got, want)
		}
	}
	mySeat := func(in *aiseat.Input) *protocol.PlayerView {
		for i := range in.View.Seats {
			if in.View.Seats[i].ID == in.Seat.String() {
				return &in.View.Seats[i]
			}
		}
		t.Fatal("no seat")
		return nil
	}
	full("its next attack kills the bot", hermitIn(t, func(in *aiseat.Input, c *protocol.CardView) {
		c.Power, c.Toughness = 9, 9
		mySeat(in).Life = 8
	}))
	full("it attacks the bot now", hermitIn(t, func(in *aiseat.Input, c *protocol.CardView) {
		c.Counters = map[string]int{"time": 1}
		c.AttackingTarget = in.Seat.String()
		in.View.Turn.ActiveSeat, in.View.Turn.Step = 0, "declare_attackers"
	}))
	// The bot's 7/2 kills its controller through no other blocker.
	lastBlocker := func(edit func(c *protocol.CardView)) aiseat.Input {
		return hermitIn(t, func(in *aiseat.Input, c *protocol.CardView) {
			c.Counters, c.Tapped = map[string]int{"time": 1}, false
			for i := range in.View.Battlefield.Cards {
				o := &in.View.Battlefield.Cards[i]
				if o.Name == "Hideous Taskmaster" {
					o.SummoningSick, o.Tapped, o.Abilities = false, false, nil
				}
				if o.Controller == c.Controller && o.InstanceID != c.InstanceID && strings.Contains(o.TypeLine, "Creature") {
					o.Tapped = true
				}
			}
			for i := range in.View.Seats {
				if in.View.Seats[i].ID == c.Controller {
					in.View.Seats[i].Life = 7
				}
			}
			edit(c)
		})
	}
	full("it alone blocks the kill", lastBlocker(func(*protocol.CardView) {}))
	if got := aimValue(t, on, lastBlocker(func(c *protocol.CardView) { c.Tapped = true }), uginAtHermit); got > 0 {
		t.Errorf("tapped, with one counter, it blocks nothing: priced %.2f, want nothing for the loyalty", got)
	}
}

func TestTargetsPriceLifespanIsOffInTheBaseline(t *testing.T) {
	if !DefaultConfig().TargetsPriceLifespan || BaselineConfig().TargetsPriceLifespan {
		t.Error("want TargetsPriceLifespan on in the defaults and off in the baseline")
	}
}
