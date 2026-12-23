package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shrink_deaths_test.go is #7086's Config.ShrinksAreDeaths
// (kill_drains.go, killedPicks): a creature a -N/-N kills has died, for
// one pick and for several on one creature.

func noShrinkDeaths() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.ShrinksAreDeaths = false })
}

// shrinkSpell is a one-target sorcery that gives its pick power and
// toughness (both as printed, so negative for a -N/-N).
func shrinkSpell(id string, power, toughness int) protocol.CardView {
	c := mySorceryRemoval(id)
	c.Name = "Shrink"
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, Targets: &[]protocol.TargetPurposeView{{
		Slot: 0, UntilEndOfTurn: "harm", Pump: &protocol.PumpView{Power: power, Toughness: toughness},
	}}}
	return c
}

// shrinkTable is the bot's main phase at life with a -3/-3 in hand and
// victim among seat 1's creatures, which include Falkenrath Noble under
// Teysa Karlov: 2 life for each creature that dies.
func shrinkTable(t *testing.T, life int, victim protocol.CardView) (aiseat.Input, string) {
	t.Helper()
	teysa := creature(cardID(2), 1, "Teysa Karlov", 2, 4)
	teysa.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(life), withHand(shrinkSpell(cardID(20), -3, -3))), newSeat(1, withLife(30)), newSeat(2, withLife(30))},
		withBattlefield(append([]protocol.CardView{falkenrathNoble(cardID(1)), teysa, victim}, manaLands(5, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	const label = "Shrink the victim"
	return input(0, v, passMove(0), castMove(t, 0, cardID(20), label, cardTarget(victim.InstanceID))), label
}

// One -3/-3 that kills sets off the drains like any kill. Toughness 0
// needs no destruction, so indestructible does not stop it (CR 704.5f);
// marked damage makes a smaller shrink lethal (CR 704.5g), which
// indestructible does stop (CR 702.12b).
func TestShrinkThatKillsPaysTheDeathDrains(t *testing.T) {
	damaged := func(c *protocol.CardView) { c.DamageMarked = 2 }
	countered := func(c *protocol.CardView) { c.Counters = map[string]int{"+1/+1": 2} }
	for _, tc := range []struct {
		name   string
		victim protocol.CardView
		dies   bool
	}{
		{"toughness 3", creature(cardID(3), 1, "Lizard", 3, 3), true},
		{"indestructible, toughness 3", creature(cardID(3), 1, "Lizard", 3, 3, keywords("indestructible")), true},
		{"toughness 5 with 2 damage", creature(cardID(3), 1, "Lizard", 5, 5, damaged), true},
		{"indestructible, toughness 5 with 2 damage", creature(cardID(3), 1, "Lizard", 5, 5, damaged, keywords("indestructible")), false},
		// The view's toughness counts the counters already.
		{"3/3 with two +1/+1 counters", creature(cardID(3), 1, "Lizard", 5, 5, countered), false},
		{"toughness 4", creature(cardID(3), 1, "Lizard", 4, 4), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := shrinkTable(t, 30, tc.victim)
			on, off := rankValue(t, heuristic.New(), in, label), rankValue(t, noShrinkDeaths(), in, label)
			if tc.dies && !(on < off) || !tc.dies && on != off {
				t.Errorf("priced %.3f, with the switch off %.3f; the shrink kills: %v", on, off, tc.dies)
			}
			in, label = shrinkTable(t, 2, tc.victim)
			if !tc.dies {
				return
			}
			if got := chose(t, in, decide(t, heuristic.New(), in)); got == label {
				t.Errorf("at 2 life shrank a creature into a 2-point drain")
			}
			if got := chose(t, in, decide(t, noShrinkDeaths(), in)); got != label {
				t.Errorf("with the switch off chose %q; the test no longer shows the difference", got)
			}
		})
	}
}

// A victim with a death trigger is worth less to a shrink, as to a
// destroy: Wurmcoil Engine leaves two 3/3s.
func TestShrinkGoesPastWurmcoilEngine(t *testing.T) {
	wurm := selfDiesTokens(creature(cardID(1), 1, "Wurmcoil Engine", 6, 6, keywords("deathtouch", "lifelink")), "", 2, 3, 3)
	baloths := creature(cardID(2), 1, "Rampaging Baloths", 6, 6, keywords("trample"))
	in := killChoice(t, wurm, baloths)
	in.View.Seats[0].Hand.Cards[0] = shrinkSpell(cardID(20), -6, -6)
	if got := chose(t, in, decide(t, noShrinkDeaths(), in)); got != "Murder Wurmcoil Engine" {
		t.Fatalf("with the switch off chose %q; the test no longer shows the difference", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Murder Rampaging Baloths" {
		t.Errorf("chose %q, want the Baloths: Wurmcoil leaves two 3/3s", got)
	}
}

// Eldrazi Confluence's +3/-3s on one creature kill it together, once: the
// drain is charged one time for three picks, and not at all for a spread
// that kills nothing.
func TestStackedShrinksAreOneDeath(t *testing.T) {
	big := creature(cardID(3), 1, "Benthic Anomaly", 7, 8)
	other := creature(cardID(4), 1, "Omo", 3, 10)
	id := cardID(20)
	const thrice, spread = "-3 the Anomaly three times", "Spread the -3s"
	board := func(life int) aiseat.Input {
		v := newView(
			[]protocol.PlayerView{newSeat(0, withLife(life), withHand(eldraziConfluence(id))), newSeat(1, withLife(30)), newSeat(2, withLife(30))},
			withBattlefield(append([]protocol.CardView{falkenrathNoble(cardID(1)), big, other}, manaLands(4, 0, 100)...)...),
			withTurn(5, 0, "precombat_main"),
		)
		b, o := big.InstanceID, other.InstanceID
		return input(0, v, passMove(0),
			confluenceCast(t, id, thrice, []int{0, 0, 0}, b, b, b),
			confluenceCast(t, id, spread, []int{0, 0, 0}, b, o, b))
	}
	in := board(30)
	if on, off := rankValue(t, heuristic.New(), in, thrice), rankValue(t, noShrinkDeaths(), in, thrice); !(on < off) {
		t.Errorf("the summed kill priced %.3f, with the switch off %.3f; want it charged the drain", on, off)
	}
	if on, off := rankValue(t, heuristic.New(), in, spread), rankValue(t, noShrinkDeaths(), in, spread); on != off {
		t.Errorf("the spread priced %.3f, with the switch off %.3f; it kills nothing", on, off)
	}
	// At 3 life one drain of 1 is paid; charged once per pick it would
	// be the bot's life and refuse the cast.
	in = board(3)
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != thrice {
		t.Errorf("at 3 life chose %q, want the kill: the Anomaly dies once", got)
	}
	// At 1 life that one drain is the bot's life.
	in = board(1)
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got == thrice {
		t.Errorf("at 1 life killed the Anomaly into a 1-point drain")
	}
	if got := chose(t, in, decide(t, withConfig(func(c *heuristic.Config) {
		c.HoldInstantRemoval = false
		c.ShrinksAreDeaths = false
	}), in)); got != thrice {
		t.Errorf("at 1 life with the switch off chose %q; the test no longer shows the difference", got)
	}
}

// A shrink that kills the unblocked attacker saves the bot like any other
// removal (attacker_save.go); one that does not kill it does not.
func TestShrinkOfTheLethalAttackerSaves(t *testing.T) {
	const label = "Hybridize the open Demon"
	for _, tc := range []struct {
		toughness int
		saves     bool
	}{{-5, true}, {-4, false}} {
		in := demonTable(t, 4)
		c := &in.View.Seats[0].Hand.Cards[0]
		c.Purpose = shrinkSpell(c.InstanceID, 0, tc.toughness).Purpose
		on, off := rankValue(t, heuristic.New(), in, label), rankValue(t, noShrinkDeaths(), in, label)
		if tc.saves != (on > off+1) {
			t.Errorf("-0/%d priced %.3f, with the switch off %.3f; saves: %v", tc.toughness, on, off, tc.saves)
		}
	}
}

// A pump of the bot's own creature is never a kill, whatever death drains
// are out, and neither is a shrink of it read as the opponent's death.
func TestPumpOfMyOwnCreatureIsNoDeath(t *testing.T) {
	mine := creature(cardID(3), 0, "Mine", 3, 3)
	for _, pump := range []protocol.TargetPurposeView{
		{Slot: 0, UntilEndOfTurn: "benefit", Pump: &protocol.PumpView{Power: 3, Toughness: 3}},
		{Slot: 0, UntilEndOfTurn: "harm", Pump: &protocol.PumpView{Power: -3, Toughness: -3}},
	} {
		in, label := shrinkTable(t, 2, mine)
		in.View.Seats[0].Hand.Cards[0].Purpose.Targets = &[]protocol.TargetPurposeView{pump}
		if on, off := rankValue(t, heuristic.New(), in, label), rankValue(t, noShrinkDeaths(), in, label); on != off {
			t.Errorf("%s: priced %.3f, with the switch off %.3f; want no change", pump.UntilEndOfTurn, on, off)
		}
	}
}
