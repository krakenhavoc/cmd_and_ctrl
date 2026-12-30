package heuristic_test

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_relief_test.go is #10143 (Config.CrackBackRelief): seed 2929302's
// window in small. The bot is in its own main phase on 6 life with one
// flying blocker, and seat 1's fliers (5/6, 4/6 and a 3/3 Noble) swing
// back for 7 past it: lethal whatever stays home. A Squirrel lord's
// "{B}, Sacrifice three creatures: target creature gets −3/−3 until end of
// turn" at the Noble leaves 4, short of its life. The bot's other move is
// a 4/4 ground creature for all its mana.

const shrinkRow = "{B}, Sacrifice three creatures: Target creature gets -3/-3 until end of turn."

func reliefWindow(t *testing.T, life int) aiseat.Input {
	t.Helper()
	lord := creature(cardID(1), 0, "Squirrel Lord", 2, 2)
	lord.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: shrinkRow, ManaCost: "{B}", TargetMode: "creature",
		Purpose: targetEntries(protocol.TargetPurposeView{Slot: 0, UntilEndOfTurn: "harm", Pump: &protocol.PumpView{Power: -3, Toughness: -3}}),
	}}
	board := []protocol.CardView{
		lord,
		creature(cardID(2), 0, "Moonstone Eulogist", 4, 4, keywords("flying")),
		creature(cardID(3), 0, "Squirrel", 1, 1),
		creature(cardID(4), 0, "Squirrel", 1, 1),
		creature(cardID(5), 0, "Squirrel", 1, 1),
		manaLand(cardID(100), 0, "Swamp", "Basic Land — Swamp", "{B}"),
		manaLand(cardID(101), 0, "Forest", "Basic Land — Forest", "{G}"),
		manaLand(cardID(102), 0, "Forest", "Basic Land — Forest", "{G}"),
		creature(cardID(60), 1, "Vampire Nighthawk", 5, 6, keywords("flying")),
		creature(cardID(61), 1, "Bloodletter", 4, 6, keywords("flying")),
		creature(cardID(62), 1, "Falkenrath Noble", 3, 3, keywords("flying")),
	}
	bear := creature(cardID(20), 0, "Grizzly Brute", 6, 6)
	bear.ManaCost = "{2}{G}"
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(bear)), newSeat(1, withLife(30))},
		withBattlefield(board...), withTurn(12, 0, "precombat_main"))
	shrink := func(target string) legal.Move {
		return legal.Move{
			Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
			Label: "Squirrel Lord: shrink " + target, Source: uuid.MustParse(lord.InstanceID), Cost: &legal.MoveCost{Mana: "{B}"},
			Params: mustJSON(t, map[string]any{"source_card_id": lord.InstanceID, "ability_index": 0,
				"targets": []map[string]string{cardTarget(target)}, "sacrifice_ids": []string{cardID(3), cardID(4), cardID(5)}}),
		}
	}
	return input(0, v, passMove(0),
		castMove(t, 0, bear.InstanceID, "Cast Grizzly Brute"),
		shrink(cardID(62)), shrink(cardID(60)))
}

func TestCrackBackReliefKillsTheNoble(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.CrackBackRelief = false })
	in := reliefWindow(t, 6)
	d := decide(t, heuristic.New(), in)
	if got := in.Moves[d.Index].Label; got != "Squirrel Lord: shrink "+cardID(62) {
		t.Fatalf("at 6 life against 7 in the air: chose %q (%s), want the shrink at the Noble", got, d.Reason)
	}
	in = reliefWindow(t, 6)
	if d := decide(t, off, in); in.Moves[d.Index].Kind == legal.KindActivate {
		t.Errorf("with CrackBackRelief off the shrink is taken anyway (%s %s): the test no longer shows the switch", in.Moves[d.Index].Label, d.Reason)
	}
	// At 12 the swing back is not lethal: the switch changes nothing.
	in = reliefWindow(t, 12)
	on, base := decide(t, heuristic.New(), in), decide(t, off, reliefWindow(t, 12))
	if on.Index != base.Index {
		t.Errorf("at 12 life the switch changed the move: on %q, off %q", in.Moves[on.Index].Label, in.Moves[base.Index].Label)
	}
	if heuristic.BaselineConfig().CrackBackRelief || !heuristic.DefaultConfig().CrackBackRelief {
		t.Error("want CrackBackRelief on in DefaultConfig and off in BaselineConfig")
	}
}

// #10157: the same window with Chatterfang, Squirrel General's own row,
// "{B}, Sacrifice X Squirrels: Target creature gets +X/-X", declared as
// the catalog now does (pump_power_is_x and pump_toughness_is_minus_x).
// At X=3 the -3 kills the 3/3 Noble, and the relief takes it over passing
// and over the 6/6. With PriceMinusXPumps off the row is a pump and the
// relief doesn't see it.
func chatterfangReliefWindow(t *testing.T) aiseat.Input {
	t.Helper()
	in := reliefWindow(t, 6)
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.InstanceID != cardID(1) {
			continue
		}
		c.Name = "Chatterfang, Squirrel General"
		c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
			Index: 0, Label: "{B}, Sacrifice X Squirrels: Target creature gets +X/-X until end of turn.", ManaCost: "{B}", TargetMode: "creature",
			Purpose: targetEntries(protocol.TargetPurposeView{Slot: 0, UntilEndOfTurn: "benefit", PumpPowerIsX: true, PumpToughnessIsMinusX: true}),
		}}
	}
	for i := range in.Moves {
		if in.Moves[i].Kind != legal.KindActivate {
			continue
		}
		var params map[string]any
		if err := json.Unmarshal(in.Moves[i].Params, &params); err != nil {
			t.Fatal(err)
		}
		params["x_value"] = 3
		in.Moves[i].Params = mustJSON(t, params)
	}
	return in
}

func TestCrackBackReliefSeesChatterfangsMinusX(t *testing.T) {
	in := chatterfangReliefWindow(t)
	d := decide(t, heuristic.New(), in)
	if got := in.Moves[d.Index].Label; got != "Squirrel Lord: shrink "+cardID(62) {
		t.Fatalf("at 6 life against 7 in the air: chose %q (%s), want Chatterfang's -3 at the Noble", got, d.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.PriceMinusXPumps = false })
	in = chatterfangReliefWindow(t)
	if d := decide(t, off, in); in.Moves[d.Index].Label == "Squirrel Lord: shrink "+cardID(62) {
		t.Errorf("with PriceMinusXPumps off chose the -3 at the Noble anyway (%s): the test no longer shows the switch", d.Reason)
	}
}
