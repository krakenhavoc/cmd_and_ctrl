package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_rows_bot317_test.go pins #10044's activated rows at Two-Headed
// Giant: Config.FlickerFightSaves (flicker_fight_save.go) and
// Config.TapsSpareTeammate (tap_stops.go).

func noFlickerFightSaves(c *heuristic.Config) { c.FlickerFightSaves = false }
func noTapsSpareTeammate(c *heuristic.Config) { c.TapsSpareTeammate = false }

// displacerRow is tapped_flicker_test.go's.

func displacer(id string) protocol.CardView {
	c := creature(id, 0, "Eldrazi Displacer", 3, 3)
	c.ManaCost, c.TypeLine = "{2}{W}", "Creature — Eldrazi"
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: displacerRow, ManaCost: "{2}{C}",
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Flickers: true}}},
	}}
	return c
}

// fightInput is seed 15820801's round 8 (seq 1083) cut down: in the other
// team's precombat main, its "{2}{G}, {T}: Target creature you control
// fights another target creature" is on the stack with Wrathful Raptors
// (5/5) fighting the teammate's Mirko, Obsessive Theorist (3/5, two of it
// +1/+1 counters). The bot's Eldrazi Displacer can flicker either.
func fightInput(t *testing.T) (aiseat.Input, string, string) {
	d := displacer(cardID(1))
	mirko := creature(cardID(2), 1, "Mirko, Obsessive Theorist", 3, 5, keywords("flying", "vigilance"))
	mirko.ManaCost, mirko.TypeLine, mirko.IsCommander = "{1}{U}{B}", "Legendary Creature — Vampire Detective", true
	mirko.Counters = map[string]int{"+1/+1": 2}
	raptors := creature(cardID(3), 3, "Wrathful Raptors", 5, 5, keywords("trample"))
	raptors.ManaCost, raptors.TypeLine = "{4}{R}", "Creature — Dinosaur"
	wayta := creature(cardID(4), 3, "Wayta, Trainer Prodigy", 1, 5)
	wayta.Tapped = true
	v := newView(teamSeats(20, 14), withBattlefield(append([]protocol.CardView{d, mirko, raptors, wayta}, manaLands(3, 0, 100)...)...),
		withTurn(8, 2, "precombat_main"))
	v.Turn.PriorityHolder = 0
	v.StackItems = []protocol.StackItemView{{
		ID: cardID(90), Kind: "activated", Controller: seatID(3).String(), Owner: seatID(3).String(), SourceCardID: wayta.InstanceID,
		Label:   "{2}{G}, {T}: Target creature you control fights another target creature.",
		Targets: []protocol.TargetRefView{{Kind: "card", ID: raptors.InstanceID}, {Kind: "card", ID: mirko.InstanceID, Slot: 1}},
	}}
	atMirko, atRaptors := "Eldrazi Displacer: "+displacerRow+" targeting Mirko", "Eldrazi Displacer: "+displacerRow+" targeting Raptors"
	return input(0, v, passMove(0),
		activateMove(t, 0, d.InstanceID, atMirko, nil, map[string]string{"kind": "card", "id": mirko.InstanceID}),
		activateMove(t, 0, d.InstanceID, atRaptors, nil, map[string]string{"kind": "card", "id": raptors.InstanceID})), atMirko, atRaptors
}

// The flicker of the fighter saves Mirko as its own flicker does (CR
// 701.14b), keeps its counters, and taps the Raptors: it is the pick.
func TestDisplacerFlickersTheFighterNotTheTeammate(t *testing.T) {
	in, atMirko, atRaptors := fightInput(t)
	if got := chose(t, in, decide(t, withConfig(noFlickerFightSaves), in)); got != atMirko {
		t.Fatalf("with the switch off the heuristic chose %q, want the old pick, the teammate's Mirko", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != atRaptors {
		t.Errorf("the heuristic chose %q, want the fighter flickered", got)
	}
}

// Guard: with no fight on the stack the fighter's flicker is the tap
// alone, priced as before.
func TestDisplacerFighterSaveNeedsTheFight(t *testing.T) {
	in, _, atRaptors := fightInput(t)
	in.View.StackItems = nil
	on := rankValue(t, heuristic.New(), in, atRaptors)
	off := rankValue(t, withConfig(noFlickerFightSaves), in, atRaptors)
	if on != off {
		t.Errorf("no fight on the stack, yet the switch moved the flicker: %.2f on, %.2f off", on, off)
	}
}

// drownerTeamInput is seed 15820902's round 8 (seq 895) cut down: the
// team's own precombat main, Drowner of Hope with a Scion to sacrifice,
// the teammate's Valgavoth and an opponent's Bear.
func drownerTeamInput(t *testing.T, active int) aiseat.Input {
	d, sc := drowner(cardID(1)), scion(cardID(4))
	val := creature(cardID(2), 1, "Valgavoth, Harrower of Souls", 4, 4, keywords("flying", "ward"))
	val.ManaCost, val.TypeLine = "{2}{B}{R}", "Legendary Creature — Elder Demon"
	bear := creature(cardID(3), 2, "Grizzly Bears", 2, 2)
	v := newView(teamSeats(30, 30), withBattlefield(d, val, bear, sc), withTurn(8, active, "precombat_main"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		tapMove(t, d.InstanceID, sc.InstanceID, val.InstanceID, "Drowner at Valgavoth"),
		tapMove(t, d.InstanceID, sc.InstanceID, bear.InstanceID, "Drowner at Bears"))
}

func reasonOf(t *testing.T, pol *heuristic.Policy, in aiseat.Input, label string) string {
	t.Helper()
	for _, c := range pol.Rank(context.Background(), in) {
		if in.Moves[c.Index].Label == label {
			return c.Reason
		}
	}
	t.Fatalf("%q not ranked", label)
	return ""
}

// The tap of the teammate's creature is refused as one of the bot's own,
// in the team's turn (the attack lost) and in the other team's (a blocker
// lost). The opponent's Bear keeps its price.
func TestDrownerNeverTapsTheTeammate(t *testing.T) {
	const refused = "activate: the tap only taps my own permanent"
	for _, active := range []int{0, 2} {
		in := drownerTeamInput(t, active)
		if got := reasonOf(t, heuristic.New(), in, "Drowner at Valgavoth"); got != refused {
			t.Errorf("active seat %d: the teammate's tap was priced %q, want refused", active, got)
		}
		if got := reasonOf(t, withConfig(noTapsSpareTeammate), in, "Drowner at Valgavoth"); got == refused {
			t.Errorf("active seat %d: refused with the switch off too; the test shows nothing", active)
		}
		on := rankValue(t, heuristic.New(), in, "Drowner at Bears")
		off := rankValue(t, withConfig(noTapsSpareTeammate), in, "Drowner at Bears")
		if on != off {
			t.Errorf("active seat %d: the opponent's Bear moved, %.2f on and %.2f off", active, on, off)
		}
	}
}
