package heuristic

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9602 through a turn plan (plan_keep.go, #8821): the plan is "The Great
// Henge → Rampant Growth" from four Forests, a Taiga and a 4/5 Birds of
// Paradise. The later member's reserve takes the Birds, so the Henge pays
// from four lands and the Birds taps only if Rampant Growth is cast. With
// ReserveTakesCreature off the reserve takes two Forests and the Birds is
// left to the Henge (seed 89300000 table, round 6, where the 5/5 Kami of
// Whispered Hopes paid for the Henge and Rampant Growth was never cast).
func TestPlanKeepPricesReserveTheManaCreature9602(t *testing.T) {
	for _, on := range []bool{true, false} {
		me := uuid.New()
		bf := []protocol.CardView{planLand("{G}"), planLand("{G}"), planLand("{G}"), planLand("{G}"), planLand("", func(c *protocol.CardView) {
			c.ManaAbilities[0].ColorOptions = [][]string{{"R", "G"}}
		})}
		birds := protocol.CardView{Name: "Birds of Paradise", TypeLine: "Creature — Bird", Power: 4, Toughness: 5,
			ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{W|U|B|R|G}", ColorOptions: [][]string{{"W", "U", "B", "R", "G"}}}}}
		bf = append(bf, birds)
		v := planSeatView(me, bf)
		var moves []legal.Move
		var plan []aiseat.PlanMember
		for i, c := range []struct{ name, cost, typeLine string }{
			{"The Great Henge", "{2}{G}{G}", "Legendary Artifact"},
			{"Rampant Growth", "{1}{G}", "Sorcery"},
		} {
			id := uuid.New()
			v.Seats[0].Hand.Cards = append(v.Seats[0].Hand.Cards, protocol.CardView{InstanceID: id.String(), Name: c.name, ManaCost: c.cost, TypeLine: c.typeLine, Owner: me.String(), Controller: me.String()})
			raw, err := json.Marshal(map[string]any{"instance_id": id, "from_zone": "hand"})
			if err != nil {
				t.Fatal(err)
			}
			moves = append(moves, legal.Move{Kind: legal.KindCast, Label: "Cast " + c.name, Player: me, Source: id, Params: raw, Cost: &legal.MoveCost{Mana: c.cost}})
			plan = append(plan, aiseat.PlanMember{Index: i, Label: c.name})
		}
		p := New()
		p.cfg.ReserveTakesCreature = on
		got := p.planKeepPrices(aiseat.Input{View: v, Seat: me, Moves: moves}, aiseat.Decision{Index: 0}, plan)
		if got == nil {
			t.Fatalf("on=%v: no prices; the Henge's offered payment strands Rampant Growth", on)
		}
		birdsID := v.Battlefield.Cards[len(bf)-1].InstanceID
		kept := got[birdsID] >= keepRampPrice-keepHeldStep
		if kept != on {
			t.Errorf("on=%v: Birds priced %.2f for Rampant Growth's reserve (kept %v)", on, got[birdsID], kept)
		}
		lands := 0
		for _, c := range v.Battlefield.Cards[:len(bf)-1] {
			if got[c.InstanceID] >= keepRampPrice-keepHeldStep {
				lands++
			}
		}
		if want := map[bool]int{true: 1, false: 2}[on]; lands != want {
			t.Errorf("on=%v: %d lands kept for Rampant Growth, want %d", on, lands, want)
		}
	}
}
