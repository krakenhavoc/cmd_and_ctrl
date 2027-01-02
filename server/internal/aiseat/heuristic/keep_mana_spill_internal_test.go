package heuristic

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_mana_spill_internal_test.go is #9907's Config.KeepReserveNoSpill
// (keep_mana.go).

// Seed 14711702, round 9, seat 1: four Forests, two Plains and Sol Ring,
// and the plan Tributary Instructor {3}{G} → Curious Altisaur {3}{G},
// with Mavren Fein {2}{W} also in hand. The move as offered locks
// Mavren's Plains, Plains and Sol Ring, so the Instructor is paid with the
// four Forests. Altisaur's reserve took both Plains and Sol Ring for its
// {3}, four mana for three, and left three Forests that could not pay the
// Instructor, so it reserved nothing.
func TestPlanKeepReservesTheNextMemberWithoutSpill(t *testing.T) {
	for _, on := range []bool{true, false} {
		me := uuid.New()
		var bf []protocol.CardView
		for _, p := range []string{"{G}", "{G}", "{G}", "{G}", "{W}", "{W}"} {
			bf = append(bf, planLand(p))
		}
		bf = append(bf, protocol.CardView{Name: "Sol Ring", TypeLine: "Artifact", ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{C}{C}"}}})
		v := planSeatView(me, bf)
		type card struct{ name, cost string }
		hand := []card{{"Tributary Instructor", "{3}{G}"}, {"Curious Altisaur", "{3}{G}"}, {"Mavren Fein, Dusk Apostle", "{2}{W}"}}
		var moves []legal.Move
		for i, c := range hand {
			id := uuid.New()
			v.Seats[0].Hand.Cards = append(v.Seats[0].Hand.Cards, protocol.CardView{InstanceID: id.String(), Name: c.name, ManaCost: c.cost, TypeLine: "Creature — Test", Owner: me.String(), Controller: me.String()})
			params := map[string]any{"instance_id": id, "from_zone": "hand"}
			if i == 0 {
				params["locked_sources"] = []string{bf[4].InstanceID, bf[5].InstanceID, bf[6].InstanceID}
			}
			raw, err := json.Marshal(params)
			if err != nil {
				t.Fatal(err)
			}
			moves = append(moves, legal.Move{Kind: legal.KindCast, Label: "Cast " + c.name, Player: me, Source: id, Params: raw, Cost: &legal.MoveCost{Mana: c.cost}})
		}
		plan := []aiseat.PlanMember{{Index: 0, Label: hand[0].name}, {Index: 1, Label: hand[1].name}}
		p := New()
		p.cfg.KeepReserveNoSpill = on
		// data205's KeepGenericFitsNeed books the {3} from the Plains
		// before Sol Ring, so it makes no spill either: off beside this
		// switch, the test still shows #9907.
		p.cfg.KeepGenericFitsNeed = on
		got := p.planKeepPrices(aiseat.Input{View: v, Seat: me, Moves: moves}, aiseat.Decision{Index: 0}, plan)
		if !on {
			if got != nil {
				t.Errorf("switch off: prices %v, want none (the bug this switch fixes)", got)
			}
			continue
		}
		if got == nil {
			t.Fatal("no prices: Altisaur reserved nothing, and the Instructor's payment strands it")
		}
		var keptG, kept, leftG, left int
		for _, c := range v.Battlefield.Cards {
			units := 1
			if c.Name == "Sol Ring" {
				units = 2
			}
			green := c.ManaAbilities[0].Produced == "{G}"
			if got[c.InstanceID] >= keepRampPrice-keepHeldStep {
				kept += units
				if green {
					keptG++
				}
				continue
			}
			left += units
			if green {
				leftG++
			}
		}
		if keptG < 1 || kept < 4 || leftG < 1 || left < 4 {
			t.Errorf("Altisaur keeps %d mana (%d green), the Instructor is paid from %d (%d green): want both {3}{G}", kept, keptG, left, leftG)
		}
	}
}
