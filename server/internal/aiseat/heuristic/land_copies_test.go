package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_copies_test.go is Config.LandCopiesReadLegends (#9174): m3c seed
// 9200201, turn 31. March from Velis Vel on the bot's own commander, Omo, and
// then five of its eight lands named.

func landCopiesOff() heuristic.Config {
	cfg := heuristic.DefaultConfig()
	cfg.LandCopiesReadLegends = false
	return cfg
}

// marchAt is marchOver with the copy declared and its creature given.
func marchAt(t *testing.T, typeLine string) aiseat.Input {
	t.Helper()
	in := marchOver(t, "Land — Urza's Mine", "Basic Land — Island", "Basic Land — Island", "Basic Land — Forest")
	in.View.Seats[0].Hand.Cards[0].Purpose.LandsBecomeCopies = true
	in.View.Battlefield.Cards[0].TypeLine = typeLine
	return in
}

func TestLandsAreNotMadeCopiesOfOurLegend(t *testing.T) {
	in := marchAt(t, "Legendary Creature — Shapeshifter Noble")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep March", got)
	}
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(landCopiesOff()), in)); got != castMarch {
		t.Errorf("with the switch off the heuristic chose %q; the test shows nothing", got)
	}
}

// A creature that isn't legendary, and a spell that doesn't declare the copy,
// keep the price they have with the switch off.
func TestLandCopiesOfANonlegendKeepTheirPrice(t *testing.T) {
	undeclared := marchAt(t, "Legendary Creature — Shapeshifter Noble")
	undeclared.View.Seats[0].Hand.Cards[0].Purpose.LandsBecomeCopies = false
	for name, in := range map[string]aiseat.Input{
		"a Bear":       marchAt(t, "Creature — Bear"),
		"not declared": undeclared,
	} {
		on, pass := priceOf(heuristic.DefaultConfig(), in)
		off, _ := priceOf(landCopiesOff(), in)
		if on != off || on <= pass {
			t.Errorf("%s: March priced %.2f, want the %.2f it has with the switch off, above passing (%.2f)", name, on, off, pass)
		}
	}
}

// Once cast at the legend, the type named is the one the fewest lands have.
// At a Bear it is still the one the most have.
func TestLandCopiesOfOurLegendNameTheFewestLands(t *testing.T) {
	table := func(typeLine string) aiseat.Input {
		in := marchInput(t,
			marchLand("l1", 0, "Forest", everythingForest),
			marchLand("l2", 0, "Urza's Mine", "Land — Urza's Mine"),
			marchLand("l3", 0, "Island", "Basic Land — Island"),
		)
		target := creature(cardID(2), 0, "Omo", 1, 5)
		target.TypeLine = typeLine
		march := spell(cardID(1), 0, "March from Velis Vel", "{2}{U}")
		march.Purpose = &protocol.PurposeView{NeedsLandTypes: nonbasicTypes, LandsBecomeCopies: true}
		in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, target)
		in.View.Stack.Cards = append(in.View.Stack.Cards, march)
		in.View.StackItems = append(in.View.StackItems, protocol.StackItemView{
			ID: march.InstanceID, Kind: "spell", Controller: seatID(0).String(), SourceCardID: march.InstanceID,
			Targets: []protocol.TargetRefView{{Kind: "card", ID: target.InstanceID}},
		})
		in.View.PendingChoices[0].Source = march.InstanceID
		return in
	}
	omo := table("Legendary Creature — Shapeshifter Noble")
	// Mine and Urza's are on two lands, every other type on one.
	if got := chose(t, omo, decide(t, heuristic.New(), omo)); got != marchPick+"Cave" {
		t.Errorf("at our legend the bot named %q, want a type one land has (Cave)", got)
	}
	if got := chose(t, omo, decide(t, heuristic.NewWithConfig(landCopiesOff()), omo)); got != marchPick+"Mine" {
		t.Errorf("with the switch off the bot named %q; the test shows nothing", got)
	}
	bear := table("Creature — Bear")
	if got := chose(t, bear, decide(t, heuristic.New(), bear)); got != marchPick+"Mine" {
		t.Errorf("at a Bear the bot named %q, want Mine", got)
	}
}

func TestLandCopiesReadLegendsIsOffInTheBaseline(t *testing.T) {
	if heuristic.BaselineConfig().LandCopiesReadLegends || !heuristic.DefaultConfig().LandCopiesReadLegends {
		t.Error("want LandCopiesReadLegends on in DefaultConfig and off in BaselineConfig")
	}
}
