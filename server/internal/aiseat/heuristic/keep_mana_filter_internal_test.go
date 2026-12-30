package heuristic

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_mana_filter_internal_test.go is #9941's Config.KeepCountsFilters
// (keep_mana_filter.go).

func filterTestRock(name, produced, cost string) protocol.CardView {
	return protocol.CardView{Name: name, TypeLine: "Artifact", ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, ManaCost: cost, Produced: produced}}}
}

func namedLand(name, produced string) protocol.CardView {
	return planLand(produced, func(c *protocol.CardView) { c.Name = name })
}

// filterPlanInput is a plan of two casts from `hand` on `bf`, the first
// move locking `locked`.
func filterPlanInput(t *testing.T, bf []protocol.CardView, hand [][2]string, locked []string) (aiseat.Input, []aiseat.PlanMember, protocol.GameView) {
	t.Helper()
	me := uuid.New()
	v := planSeatView(me, bf)
	var moves []legal.Move
	for i, c := range hand {
		id := uuid.New()
		v.Seats[0].Hand.Cards = append(v.Seats[0].Hand.Cards, protocol.CardView{InstanceID: id.String(), Name: c[0], ManaCost: c[1], TypeLine: "Creature — Test", Owner: me.String(), Controller: me.String()})
		params := map[string]any{"instance_id": id, "from_zone": "hand"}
		if i == 0 && locked != nil {
			params["locked_sources"] = locked
		}
		raw, err := json.Marshal(params)
		if err != nil {
			t.Fatal(err)
		}
		moves = append(moves, legal.Move{Kind: legal.KindCast, Label: "Cast " + c[0], Player: me, Source: id, Params: raw, Cost: &legal.MoveCost{Mana: c[1]}})
	}
	plan := []aiseat.PlanMember{{Index: 0, Label: hand[0][0]}, {Index: 1, Label: hand[1][0]}}
	return aiseat.Input{View: v, Seat: me, Moves: moves}, plan, v
}

// Seed 14711201 (four-seat T12), round 6, seat 0: Glacial Fortress,
// Command Tower, Dimir Signet, two Swamps and two Plains, and the plan
// Aminatou, Veil Piercer {1}{W}{U}{B} → Mirrormade {1}{U}{U}. The move as
// offered locks a Swamp and a Plains. Without the Signet the keep found
// one {U} too few for Mirrormade beside Aminatou and reserved nothing, so
// Aminatou's payment could spend both blue sources.
func TestPlanKeepCountsASignetFedBesideIt(t *testing.T) {
	for _, on := range []bool{true, false} {
		bf := []protocol.CardView{
			namedLand("Glacial Fortress", "{W|U}"),
			namedLand("Command Tower", "{W|U|B}"),
			filterTestRock("Dimir Signet", "{U}{B}", "{1}"),
			namedLand("Swamp", "{B}"), namedLand("Swamp", "{B}"),
			namedLand("Plains", "{W}"), namedLand("Plains", "{W}"),
		}
		in, plan, v := filterPlanInput(t, bf, [][2]string{{"Aminatou, Veil Piercer", "{1}{W}{U}{B}"}, {"Mirrormade", "{1}{U}{U}"}}, nil)
		bf = v.Battlefield.Cards
		in.Moves[0].Params, _ = json.Marshal(map[string]any{"instance_id": in.Moves[0].Source, "from_zone": "hand", "locked_sources": []string{bf[3].InstanceID, bf[5].InstanceID}})
		p := New()
		p.cfg.KeepCountsFilters = on
		got := p.planKeepPrices(in, aiseat.Decision{Index: 0}, plan)
		if !on {
			if got != nil {
				t.Errorf("switch off: prices %v, want none (the bug this switch fixes)", got)
			}
			continue
		}
		if got == nil {
			t.Fatal("no prices: Mirrormade reserved nothing, and Aminatou's payment may strand it")
		}
		kept := map[string]int{}
		var left []string
		for _, c := range bf {
			if got[c.InstanceID] >= keepRampPrice-keepHeldStep {
				kept[c.Name]++
				continue
			}
			left = append(left, c.Name)
		}
		blue := kept["Glacial Fortress"] + kept["Command Tower"]
		if kept["Dimir Signet"] != 1 || blue != 1 || kept["Swamp"]+kept["Plains"] != 1 || len(left) != 4 {
			t.Fatalf("Mirrormade keeps %v, Aminatou is paid from %v: want the Signet, its feeder and one blue land kept", kept, left)
		}
		var w, u, b bool
		for _, n := range left {
			w = w || n == "Plains" || n == "Glacial Fortress" || n == "Command Tower"
			u = u || n == "Glacial Fortress" || n == "Command Tower"
			b = b || n == "Swamp"
		}
		if !w || !u || !b {
			t.Errorf("Aminatou's {1}{W}{U}{B} from %v: a colour is missing", left)
		}
	}
}

// A filter is reserved only with mana to feed it: Dimir Signet beside a
// Plains the reserve may not take pays no {U}.
func TestKeepNeverReservesASignetWithoutAFeeder(t *testing.T) {
	me := uuid.New()
	bf := []protocol.CardView{filterTestRock("Dimir Signet", "{U}{B}", "{1}"), namedLand("Plains", "{W}")}
	v := planSeatView(me, bf)
	st := New().newState(aiseat.Input{View: v, Seat: me})
	k := st.newManaKeep(manaModel{})
	if k == nil {
		t.Fatal("no keep")
	}
	if len(k.sources) != 1 || len(k.filters) != 1 {
		t.Fatalf("sources %d, filters %d: want the Plains and the Signet set aside", len(k.sources), len(k.filters))
	}
	k.countFilters()
	blue := parseManaCost("{U}", 0)
	pick, ok := k.payWith(blue, map[int]bool{}, 0, true)
	if !ok || len(pick) != 2 {
		t.Fatalf("{U} with the Plains free: %v %v, want the Signet and the Plains", pick, ok)
	}
	if pick, ok := k.payWith(blue, map[int]bool{0: true}, 0, true); ok {
		t.Errorf("{U} with the Plains taken: %v, want none", pick)
	}
	// A filter never pays the generic part.
	if pick, ok := k.payWith(parseManaCost("{2}", 0), map[int]bool{0: true}, 0, true); ok {
		t.Errorf("{2} from the Signet alone: %v, want none", pick)
	}
	// Nor is a reserve made for a held card that strands the cast: the
	// Signet's {U} needs the Plains the cast's {W} pays.
	k.held = []keepHeld{{id: "held", cost: blue, instant: true}}
	if out := k.reserve("cast", parseManaCost("{W}", 0)); len(out) > 0 {
		t.Errorf("{U} beside a {W} cast: %v, want no reserve", out)
	}
}

// Sol Ring's spare {C} feeds a Signet: a reserve for {U}{U} takes Sol
// Ring and Dimir Signet beside a Plains, and no third source.
func TestKeepFeedsASignetFromSpareMana(t *testing.T) {
	me := uuid.New()
	bf := []protocol.CardView{
		filterTestRock("Sol Ring", "{C}{C}", ""),
		filterTestRock("Dimir Signet", "{U}{B}", "{1}"),
		namedLand("Plains", "{W}"),
		namedLand("Island", "{U}"),
	}
	v := planSeatView(me, bf)
	st := New().newState(aiseat.Input{View: v, Seat: me})
	k := st.newManaKeep(manaModel{})
	k.countFilters()
	pick, ok := k.payWith(parseManaCost("{1}{U}{U}", 0), map[int]bool{}, 0, true)
	if !ok {
		t.Fatal("{1}{U}{U} unpaid")
	}
	names := map[string]bool{}
	for _, p := range pick {
		for _, c := range v.Battlefield.Cards {
			if c.InstanceID == k.sources[p.idx].id {
				names[c.Name] = true
			}
		}
	}
	if !names["Dimir Signet"] || len(pick) > 3 {
		t.Errorf("{1}{U}{U} takes %v: want the Signet with at most three sources", names)
	}
}

// Seed 14710203 (four-seat T2), round 3, seat 1: Sol Ring, Arcane Signet,
// Simic Growth Chamber and Command Tower, and the plan Runic Armasaur
// {1}{G}{G} → Vorel of the Hull Clade {1}{G}{U}. Only Sol Ring paying
// Armasaur's {1} and floating its second {C} for Vorel keeps both. A
// reserve locks a source whole, so the keep still reserves nothing, with
// the filter switch on or off; since own-pool (#10161, plan_float.go) the
// cast names Vorel instead (Decision.FloatFor), so the engine's
// auto-tapper may float Sol Ring's spare for it. With PlanCastFloatsNext
// off it names nothing, as before.
func TestPlanFloatsSolRingsSpareForTheNextCast(t *testing.T) {
	for _, on := range []bool{true, false} {
		for _, floats := range []bool{true, false} {
			bf := []protocol.CardView{
				filterTestRock("Sol Ring", "{C}{C}", ""),
				filterTestRock("Arcane Signet", "{G|U}", ""),
				namedLand("Simic Growth Chamber", "{G}{U}"),
				namedLand("Command Tower", "{G|U}"),
			}
			in, plan, _ := filterPlanInput(t, bf, [][2]string{{"Runic Armasaur", "{1}{G}{G}"}, {"Vorel of the Hull Clade", "{1}{G}{U}"}}, nil)
			p := New()
			p.cfg.KeepCountsFilters = on
			p.cfg.PlanCastFloatsNext = floats
			d := aiseat.Decision{Index: 0}
			if d.KeepPrices = p.planKeepPrices(in, d, plan); d.KeepPrices != nil {
				t.Errorf("filters %v: prices %v, want none: no whole-source split pays both", on, d.KeepPrices)
			}
			want := ""
			if floats {
				want = decode[castParams](in.Moves[1].Params).InstanceID
			}
			if got := p.planFloatFor(in, d, plan); got != want {
				t.Errorf("filters %v, floats %v: FloatFor %q, want %q (Vorel)", on, floats, got, want)
			}
		}
	}
}

// A plan's next member held for the end step, a decision that is not the
// plan's first cast, and a cast the keep already locks for name nothing.
func TestPlanFloatForGuards(t *testing.T) {
	bf := []protocol.CardView{
		filterTestRock("Sol Ring", "{C}{C}", ""),
		namedLand("Simic Growth Chamber", "{G}{U}"),
		namedLand("Command Tower", "{G|U}"),
	}
	in, plan, _ := filterPlanInput(t, bf, [][2]string{{"Runic Armasaur", "{1}{G}{G}"}, {"Vorel of the Hull Clade", "{1}{G}{U}"}}, nil)
	p := New()
	if got := p.planFloatFor(in, aiseat.Decision{Index: 1}, plan); got != "" {
		t.Errorf("not the first member: %q", got)
	}
	if got := p.planFloatFor(in, aiseat.Decision{Index: 0, KeepPrices: map[string]float64{"x": 1}}, plan); got != "" {
		t.Errorf("locks already made: %q", got)
	}
	held := append([]aiseat.PlanMember(nil), plan...)
	held[1].Held = true
	if got := p.planFloatFor(in, aiseat.Decision{Index: 0}, held); got != "" {
		t.Errorf("next member held for the end step: %q", got)
	}
}
