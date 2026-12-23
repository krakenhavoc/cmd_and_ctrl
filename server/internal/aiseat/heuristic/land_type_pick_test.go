package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_type_pick_test.go — #7442 (data49): March from Velis Vel's "choose
// a nonbasic land type" answered by the type the most of the bot's own
// lands have, not the first type offered (Cave).

var marchTypes = []string{"Cave", "Desert", "Gate", "Lair", "Locus", "Mine", "Planet", "Power-Plant", "Sphere", "Tower", "Town", "Urza's"}

// everythingForest is a Forest with Omo, Queen of Vesuva's everything
// counter: every land type.
const everythingForest = "Basic Land — Forest Cave Desert Gate Island Lair Locus Mine Mountain Plains Planet Power-Plant Sphere Swamp Tower Town Urza's"

func marchLand(id string, controller int, name, typeLine string) protocol.CardView {
	return land(id, controller, func(c *protocol.CardView) { c.Name, c.TypeLine = name, typeLine })
}

// marchInput is the bot (seat 0) answering March's type prompt with the
// given lands on the battlefield.
func marchInput(t *testing.T, lands ...protocol.CardView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-march"
	options := make([]protocol.PickOptionView, len(marchTypes))
	for i, w := range marchTypes {
		options[i] = protocol.PickOptionView{Label: w}
	}
	seats := []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
	v := newView(seats, withBattlefield(lands...), withChoice(protocol.PendingChoiceView{
		ID:          choiceID,
		Kind:        "option_pick",
		Chooser:     seatID(0).String(),
		Reason:      "March from Velis Vel — choose a nonbasic land type",
		PickOptions: options,
	}))
	var moves []legal.Move
	for i, w := range marchTypes {
		moves = append(moves, choiceMove(t, 0, choiceID, "March from Velis Vel — choose a nonbasic land type: "+w, map[string]any{"option_index": i}))
	}
	return input(0, v, moves...)
}

const marchPick = "March from Velis Vel — choose a nonbasic land type: "

// Seed 7490507 B, turn 11: Urza's Mine, Urza's Tower and a Forest with an
// everything counter. Urza's animates all three; Cave only the Forest.
func TestMarchNamesTheTypeOfTheMostLands(t *testing.T) {
	in := marchInput(t,
		marchLand("l1", 0, "Forest", everythingForest),
		marchLand("l2", 0, "Urza's Mine", "Land — Urza's Mine"),
		marchLand("l3", 0, "Urza's Tower", "Land — Urza's Tower"),
		marchLand("l4", 0, "Island", "Basic Land — Island"),
		// An opponent's Gates do not count.
		marchLand("o1", 1, "Azorius Chancery", "Land — Gate"),
		marchLand("o2", 1, "Golgari Rot Farm", "Land — Gate"),
		marchLand("o3", 1, "Izzet Boilerworks", "Land — Gate"),
		marchLand("o4", 1, "Simic Growth Chamber", "Land — Gate"),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != marchPick+"Urza's" {
		t.Errorf("the bot chose %q, want Urza's", got)
	}
	off := heuristic.DefaultConfig()
	off.LandTypePickCountsOwn = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != marchPick+"Cave" {
		t.Errorf("with the switch off the bot chose %q, want the first type (Cave)", got)
	}
}

// "Power-Plant" is one word: a Power-Plant is counted, and a hyphen does
// not split it into a Power and a Plant.
func TestMarchCountsAPowerPlant(t *testing.T) {
	in := marchInput(t,
		marchLand("l1", 0, "Urza's Power Plant", "Land — Urza's Power-Plant"),
		marchLand("l2", 0, "Power Depot", "Land — Power-Plant"),
		marchLand("l3", 0, "Urza's Mine", "Land — Urza's Mine"),
		marchLand("l4", 0, "Sunken Hollow", "Land — Island Swamp"),
	)
	got := chose(t, in, decide(t, heuristic.New(), in))
	if got != marchPick+"Urza's" && got != marchPick+"Power-Plant" {
		t.Errorf("the bot chose %q, want Urza's or Power-Plant (2 lands each)", got)
	}
	in = marchInput(t,
		marchLand("l1", 0, "Urza's Power Plant", "Land — Urza's Power-Plant"),
		marchLand("l2", 0, "Power Depot", "Land — Power-Plant"),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != marchPick+"Power-Plant" {
		t.Errorf("the bot chose %q, want Power-Plant (2 lands, Urza's 1)", got)
	}
}
