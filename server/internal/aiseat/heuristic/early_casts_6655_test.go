package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// early_casts_6655_test.go covers #6655's three switches:
// Config.ChargeIdleEnters (idle_enters.go), Config.PriceCountedTreasures
// (counted_treasures.go) and Config.RampFirstMinor (ramp_first_minor.go).

func earlyWithout(off func(*heuristic.Config)) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	off(&cfg)
	return heuristic.NewWithConfig(cfg)
}

func earlyCard(n int, name, typeLine, cost string, f func(*protocol.CardView)) protocol.CardView {
	c := protocol.CardView{InstanceID: cardID(n), Name: name, TypeLine: typeLine, ManaCost: cost,
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	if f != nil {
		f(&c)
	}
	return c
}

func plainRock(n int, name, cost string) protocol.CardView {
	return earlyCard(n, name, "Artifact", cost, func(c *protocol.CardView) {
		c.ManaAbilities = []protocol.ManaAbilityView{{Label: "Add {C}", TapCost: true, Produced: "{C}"}}
	})
}

func earlyBoard(round int, hand, board []protocol.CardView) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(board...), withTurn(round, 0, "precombat_main"))
}

func uprising(with string) protocol.CardView {
	return earlyCard(30, "Garruk's Uprising", "Enchantment", "{2}{G}", func(c *protocol.CardView) {
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw a card"}, {Kind: "triggered", Label: "Draw a card"}, {Kind: "static", Label: "Trample"}}
		c.Purpose = &protocol.PurposeView{EntersDrawsWith: with}
	})
}

func TestAnIdleEntersDrawWaitsBehindARock(t *testing.T) {
	off := earlyWithout(func(c *heuristic.Config) { c.ChargeIdleEnters = false })
	for _, tc := range []struct {
		name    string
		with    string
		body    protocol.CardView
		charged bool
	}{
		{"no creature of power 4", "creature_power_4", creature(cardID(60), 0, "Bear", 2, 2), true},
		{"a creature of power 4", "creature_power_4", creature(cardID(60), 0, "Beast", 4, 4), false},
		{"an opponent's creature of power 4", "creature_power_4", creature(cardID(60), 1, "Beast", 4, 4), true},
		{"no artifact", "artifact", creature(cardID(60), 0, "Bear", 2, 2), true},
		{"undeclared", "", creature(cardID(60), 0, "Bear", 2, 2), false},
	} {
		c, r := uprising(tc.with), plainRock(31, "Talisman", "{2}")
		v := earlyBoard(8, []protocol.CardView{c, r}, append(swamps(6, 40), tc.body))
		moves := []legal.Move{passMove(0), castMove(t, 0, c.InstanceID, "Cast Uprising"), castMove(t, 0, r.InstanceID, "Cast Talisman")}
		on, was := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, off, v, 1, moves...)
		if got := on < was-1e-9; got != tc.charged {
			t.Errorf("%s: cast %.2f, %.2f with the switch off; want charged %v", tc.name, on, was, tc.charged)
		}
		want := "Cast Uprising"
		if tc.charged {
			want = "Cast Talisman"
		}
		if got := chosen(t, heuristic.New(), v, moves...); got != want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, want)
		}
		if got := chosen(t, off, v, moves...); got != "Cast Uprising" {
			t.Errorf("%s, switch off: chose %q, want the old Uprising", tc.name, got)
		}
		// With no rock on offer it is still cast.
		if got := chosen(t, heuristic.New(), v, moves[:2]...); got != "Cast Uprising" {
			t.Errorf("%s, alone: chose %q, want Uprising", tc.name, got)
		}
	}
}

func TestAnXPermanentIsChargedAtXZero(t *testing.T) {
	off := earlyWithout(func(c *heuristic.Config) { c.ChargeIdleEnters = false })
	for _, tc := range []struct {
		name, cost string
		x          int
		commander  bool
		charged    bool
	}{
		{"X=0", "{X}{B}{B}", 0, false, true},
		{"X=2", "{X}{B}{B}", 2, false, false},
		{"no X", "{1}{B}{B}", 0, false, false},
		{"a commander", "{X}{B}{B}", 0, true, false},
	} {
		c := creature(cardID(30), 0, "Master", 3, 3, func(c *protocol.CardView) {
			c.ManaCost, c.IsCommander = tc.cost, tc.commander
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Put X +1/+1 counters on it", Enters: true}}
		})
		v := earlyBoard(8, []protocol.CardView{c}, swamps(4, 40))
		m := castMove(t, 0, c.InstanceID, "Cast Master")
		m.Params = mustJSON(t, map[string]any{"instance_id": c.InstanceID, "from_zone": "hand", "x_value": tc.x})
		moves := []legal.Move{passMove(0), m}
		on, was := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, off, v, 1, moves...)
		if got := on < was-1e-9; got != tc.charged {
			t.Errorf("%s: cast %.2f, %.2f with the switch off; want charged %v", tc.name, on, was, tc.charged)
		}
		if got := chosen(t, heuristic.New(), v, moves...); got != "Cast Master" {
			t.Errorf("%s: chose %q; a body worth playing is still cast alone", tc.name, got)
		}
	}
}

// TestAnIdleXPermanentIsNotChargedForItsDiesTrigger: at X=0 the charge
// takes the enters row's value, never a row the view marks as a dies or
// exert trigger, wherever it stands in the list.
func TestAnIdleXPermanentIsNotChargedForItsDiesTrigger(t *testing.T) {
	off := earlyWithout(func(c *heuristic.Config) { c.ChargeIdleEnters = false })
	charge := func(rows ...protocol.AbilityRowView) float64 {
		c := creature(cardID(30), 0, "Walker", 3, 3, func(c *protocol.CardView) { c.ManaCost, c.AbilityRows = "{X}{B}{B}", rows })
		v := earlyBoard(8, []protocol.CardView{c}, swamps(4, 40))
		m := castMove(t, 0, c.InstanceID, "Cast Walker")
		m.Params = mustJSON(t, map[string]any{"instance_id": c.InstanceID, "from_zone": "hand", "x_value": 0})
		moves := []legal.Move{passMove(0), m}
		return valueOf(t, off, v, 1, moves...) - valueOf(t, heuristic.New(), v, 1, moves...)
	}
	near := func(a, b float64) bool { return a-b < 1e-9 && b-a < 1e-9 }
	enters := protocol.AbilityRowView{Kind: "triggered", Label: "Mill X cards", Enters: true}
	dies := protocol.AbilityRowView{Kind: "triggered", Label: "Create Thopters", Dies: true}
	exert := protocol.AbilityRowView{Kind: "triggered", Label: "When you do", Exert: "linked"}
	none, one := charge(), charge(enters)
	if one <= none+1e-9 {
		t.Fatalf("an enters row adds nothing to the charge: %.2f, %.2f without it", one, none)
	}
	if got := charge(dies, exert); !near(got, none) {
		t.Errorf("dies and exert rows only: charged %.2f, want %.2f", got, none)
	}
	if got := charge(dies, enters); !near(got, one) {
		t.Errorf("a dies row before the enters row: charged %.2f, want %.2f", got, one)
	}
}

func TestCountedTreasuresArePricedByTheTable(t *testing.T) {
	off := earlyWithout(func(c *heuristic.Config) { c.PriceCountedTreasures = false })
	dockside := creature(cardID(30), 0, "Dockside", 1, 2, func(c *protocol.CardView) {
		c.ManaCost = "{1}{B}"
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create a Treasure for each"}}
		c.Purpose = &protocol.PurposeView{EntersTreasuresPer: "artifact,enchantment"}
	})
	bear := creature(cardID(31), 0, "Bear", 2, 2, func(c *protocol.CardView) { c.ManaCost = "{1}{B}" })
	perm := func(n, seat int, typeLine string) protocol.CardView {
		return protocol.CardView{InstanceID: cardID(n), Name: "Thing", TypeLine: typeLine, ManaCost: "{2}",
			Owner: seatID(seat).String(), Controller: seatID(seat).String(), KnownByYou: true}
	}
	moves := []legal.Move{passMove(0), castMove(t, 0, dockside.InstanceID, "Cast Dockside"), castMove(t, 0, bear.InstanceID, "Cast Bear")}
	for _, tc := range []struct {
		name  string
		board []protocol.CardView
		want  string
	}{
		{"three to count", []protocol.CardView{perm(61, 1, "Artifact"), perm(62, 2, "Enchantment — Aura"), perm(63, 3, "Artifact")}, "Cast Dockside"},
		{"nothing to count", nil, "Cast Bear"},
		{"only its own", []protocol.CardView{perm(61, 0, "Artifact"), perm(62, 0, "Artifact"), perm(63, 0, "Artifact")}, "Cast Bear"},
	} {
		v := earlyBoard(2, []protocol.CardView{dockside, bear}, append(swamps(2, 40), tc.board...))
		if got := chosen(t, heuristic.New(), v, moves...); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
		if got := chosen(t, off, v, moves...); got != "Cast Bear" {
			t.Errorf("%s, switch off: chose %q, want the old Bear", tc.name, got)
		}
	}
}

func TestRampGoesBeforeACrewlessVehicle(t *testing.T) {
	off := earlyWithout(func(c *heuristic.Config) { c.RampFirstMinor = false })
	vehicle := earlyCard(30, "Harvester", "Artifact — Vehicle", "{3}", func(c *protocol.CardView) {
		c.Power, c.Toughness = 3, 5
		c.Abilities = []string{"flying"}
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "You get {E}{E}"}, {Kind: "activated", Label: "Pay {E}: lifelink"}}
		c.Purpose = &protocol.PurposeView{Energy: 2}
	})
	six := creature(cardID(32), 0, "Drowner", 5, 5, func(c *protocol.CardView) { c.ManaCost = "{5}{B}" })
	bauble := earlyCard(60, "Bauble", "Artifact", "{1}", func(c *protocol.CardView) {
		c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Label: "Fetch a basic", TapCost: true, SacrificeSelf: true, ManaCost: "{2}",
			Purpose: &protocol.PurposeView{Lands: 1}}}
	})
	moves := []legal.Move{passMove(0), castMove(t, 0, vehicle.InstanceID, "Cast Harvester"), activateMove(t, 0, bauble.InstanceID, "Crack Bauble", nil)}
	for _, tc := range []struct {
		name  string
		round int
		crew  []protocol.CardView
		want  string
	}{
		{"no crew", 3, nil, "Crack Bauble"},
		{"a crew", 3, []protocol.CardView{creature(cardID(61), 0, "Bear", 2, 2)}, "Cast Harvester"},
		{"a wall cannot crew", 3, []protocol.CardView{creature(cardID(61), 0, "Wall", 0, 4)}, "Crack Bauble"},
		{"after turn 3", 6, nil, "Cast Harvester"},
	} {
		v := earlyBoard(tc.round, []protocol.CardView{vehicle, six}, append(append(swamps(3, 40), bauble), tc.crew...))
		if got := chosen(t, heuristic.New(), v, moves...); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
		if got := chosen(t, off, v, moves...); got != "Cast Harvester" {
			t.Errorf("%s, switch off: chose %q, want the old Harvester", tc.name, got)
		}
	}
}

func TestRampGoesBeforeRemovalAtATrinket(t *testing.T) {
	off := earlyWithout(func(c *heuristic.Config) { c.RampFirstMinor = false })
	kill := earlyCard(30, "Shatter", "Instant", "{2}{B}", func(c *protocol.CardView) { c.TargetMode = "permanent" })
	r := plainRock(31, "Vessel", "{2}")
	six := creature(cardID(32), 0, "Drowner", 5, 5, func(c *protocol.CardView) { c.ManaCost = "{5}{B}" })
	spend := []protocol.ActivatedAbilityView{{Label: "Draw a card", SacrificeSelf: true, ManaCost: "{2}"}}
	theirs := func(f func(*protocol.CardView)) protocol.CardView {
		c := earlyCard(60, "Thing", "Artifact", "{4}", f)
		c.Owner, c.Controller = seatID(1).String(), seatID(1).String()
		return c
	}
	for _, tc := range []struct {
		name   string
		target protocol.CardView
		want   string
	}{
		{"a Clue", theirs(func(c *protocol.CardView) {
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "Draw a card"}}
			c.ActivatedAbilities = spend
		}), "Cast Vessel"},
		{"a mana rock", theirs(func(c *protocol.CardView) {
			c.ManaAbilities = []protocol.ManaAbilityView{{Label: "Add {C}{C}{C}", TapCost: true, Produced: "{C}{C}{C}"}}
		}), "Cast Shatter"},
		{"an engine", theirs(func(c *protocol.CardView) {
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Yours cost less"}}
			c.ActivatedAbilities = spend
		}), "Cast Shatter"},
		{"an engine that triggers", theirs(func(c *protocol.CardView) {
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw a card"}, {Kind: "activated", Label: "Draw a card"}}
			c.ActivatedAbilities = spend
		}), "Cast Shatter"},
	} {
		v := earlyBoard(3, []protocol.CardView{kill, r, six}, append(swamps(3, 40), tc.target))
		moves := []legal.Move{passMove(0), castMove(t, 0, kill.InstanceID, "Cast Shatter", cardTarget(tc.target.InstanceID)), castMove(t, 0, r.InstanceID, "Cast Vessel")}
		if got := chosen(t, heuristic.New(), v, moves...); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
		if got := chosen(t, off, v, moves...); strings.Contains(got, "Pass") {
			t.Errorf("%s, switch off: chose %q", tc.name, got)
		} else if tc.want == "Cast Vessel" && got == tc.want {
			t.Errorf("%s: the Vessel goes first with the switch off too; the rule is not what does it", tc.name)
		}
	}
}
