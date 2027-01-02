package heuristic

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_mana_fit_internal_test.go is data205's Config.KeepGenericFitsNeed
// (keep_mana_fit.go).

// Seed 20505000 (blc-squirreled-away), round 4, seat 3: Necroblossom
// Snarl, Sol Ring, a Swamp, a Forest and Vernal Fen, in that order, and
// the plan Plaguecrafter {2}{B} → Pawn of Ulamog {1}{B}{B}, with
// Commander's Sphere {3} also in hand. The move as offered locks the
// Sphere's Snarl and Sol Ring, so Plaguecrafter is paid with the Swamp,
// the Forest and Vernal Fen. Pawn's reserve took Sol Ring's two mana for
// its one generic, which left Plaguecrafter unpayable beside it, so it
// reserved nothing and Pawn was stranded.
func TestPlanKeepBooksTheGenericFromASourceThatFits(t *testing.T) {
	for _, on := range []bool{true, false} {
		me := uuid.New()
		bf := []protocol.CardView{
			planLand("{B|G}"),
			{Name: "Sol Ring", TypeLine: "Artifact", ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{C}{C}"}}},
			planLand("{B}"),
			planLand("{G}"),
			planLand("{B|G}"),
		}
		v := planSeatView(me, bf)
		type card struct{ name, cost, typ string }
		hand := []card{{"Plaguecrafter", "{2}{B}", "Creature — Human Shaman"}, {"Pawn of Ulamog", "{1}{B}{B}", "Creature — Vampire Shaman"}, {"Commander's Sphere", "{3}", "Artifact"}}
		var moves []legal.Move
		for i, c := range hand {
			id := uuid.New()
			v.Seats[0].Hand.Cards = append(v.Seats[0].Hand.Cards, protocol.CardView{InstanceID: id.String(), Name: c.name, ManaCost: c.cost, TypeLine: c.typ, Owner: me.String(), Controller: me.String()})
			params := map[string]any{"instance_id": id, "from_zone": "hand"}
			if i == 0 {
				params["locked_sources"] = []string{bf[0].InstanceID, bf[1].InstanceID}
			}
			raw, err := json.Marshal(params)
			if err != nil {
				t.Fatal(err)
			}
			moves = append(moves, legal.Move{Kind: legal.KindCast, Label: "Cast " + c.name, Player: me, Source: id, Params: raw, Cost: &legal.MoveCost{Mana: c.cost}})
		}
		plan := []aiseat.PlanMember{{Index: 0, Label: hand[0].name}, {Index: 1, Label: hand[1].name}}
		p := New()
		p.cfg.KeepGenericFitsNeed = on
		got := p.planKeepPrices(aiseat.Input{View: v, Seat: me, Moves: moves}, aiseat.Decision{Index: 0}, plan)
		if !on {
			if got != nil {
				t.Errorf("switch off: prices %v, want none (the bug this switch fixes)", got)
			}
			continue
		}
		if got == nil {
			t.Fatal("no prices: Pawn of Ulamog reserved nothing, and Plaguecrafter's payment strands it")
		}
		// The reserve is Pawn's: the Swamp, one dual and the Forest. Sol
		// Ring and the other dual are left to pay Plaguecrafter.
		var black, kept int
		solRingKept := false
		for _, c := range bf {
			if got[c.InstanceID] < keepRampPrice-keepHeldStep {
				continue
			}
			kept++
			if c.Name == "Sol Ring" {
				solRingKept = true
			}
			if pr := c.ManaAbilities[0].Produced; pr == "{B}" || pr == "{B|G}" {
				black++
			}
		}
		if solRingKept || kept != 3 || black < 2 {
			t.Errorf("reserved %d sources (%d make {B}, Sol Ring %v), want the Swamp, a dual and the Forest: %v", kept, black, solRingKept, got)
		}
	}
}

// The tie-break is only a tie-break: a less flexible source is still
// taken first, even when it makes more than the generic still needed.
func TestGenericFitsKeepsFlexibilityFirst(t *testing.T) {
	k := &manaKeep{genericFits: true, sources: []keepSource{
		{id: "sol", units: []manaUnit{manaC, manaC}, colours: 1},
		{id: "dual", units: []manaUnit{manaB | manaG}, colours: 2},
	}}
	pick, ok := k.payWith(manaCost{generic: 1}, map[int]bool{}, 0, true)
	if !ok || len(pick) != 1 || k.sources[pick[0].idx].id != "sol" {
		t.Fatalf("picks %v, want Sol Ring before the dual land", pick)
	}
	k.sources = append(k.sources, keepSource{id: "forest", units: []manaUnit{manaG}, colours: 1})
	pick, ok = k.payWith(manaCost{generic: 1}, map[int]bool{}, 0, true)
	if !ok || len(pick) != 1 || k.sources[pick[0].idx].id != "forest" {
		t.Fatalf("picks %v, want the Forest: as flexible as Sol Ring and it makes no more than the one needed", pick)
	}
}
