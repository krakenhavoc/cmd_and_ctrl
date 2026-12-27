package heuristic

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestPlanKeepPricesReserveThePlansLaterMembers is plan_keep.go on its
// own (#8821): seed 12810301's seven lands, a plan, and what the first
// cast's move locks. want is what the sources priced as a plan member's
// reserve make, or nil when the move is left as it was offered.
func TestPlanKeepPricesReserveThePlansLaterMembers(t *testing.T) {
	lands := []string{"{G}", "{W}", "{G}", "{R}", "{W}", "{R}", "{G}"}
	type card struct {
		name, cost, typeLine string
	}
	sunwing := card{"Kinjalli's Sunwing", "{2}{W}", "Creature — Dinosaur"}
	wayta := card{"Wayta, Trainer Prodigy", "{R}{G}{W}", "Legendary Creature — Human Warrior"}
	resolve := card{"Courageous Resolve", "{2}{W}", "Instant"}
	stone := card{"Mind Stone", "{2}", "Artifact"}
	giant := card{"Giant", "{5}{R}{R}", "Creature — Giant"}
	bello := card{"Six Drop", "{4}{R}{R}", "Creature — Elemental"}
	for _, tc := range []struct {
		name   string
		plan   []card
		held   int // the plan's member held for the end step, 0 for none
		locked []int
		off    bool
		want   []string
	}{
		{name: "the next member before the held instant", plan: []card{sunwing, wayta}, locked: []int{0, 1, 2}, want: []string{"{G}", "{R}", "{W}"}},
		{name: "switched off", plan: []card{sunwing, wayta}, locked: []int{0, 1, 2}, off: true},
		{name: "the locks pay the next member already", plan: []card{sunwing, wayta}, locked: []int{0, 1, 3}},
		{name: "a member the plan holds keeps its mana too", plan: []card{sunwing, resolve}, held: 1, locked: []int{3, 5}, want: []string{"{W}", "any", "any"}},
		{name: "a rock's own mana pays the next member", plan: []card{stone, bello}, want: []string{"{R}", "{R}", "any", "any", "any"}},
		{name: "a member that cannot fit changes nothing", plan: []card{sunwing, giant}, locked: []int{0, 1, 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			me := uuid.New()
			var bf []protocol.CardView
			for _, p := range lands {
				bf = append(bf, planLand(p))
			}
			v := planSeatView(me, bf)
			var moves []legal.Move
			var plan []aiseat.PlanMember
			for i, c := range append(slices.Clone(tc.plan), resolve) {
				id := uuid.New()
				cv := protocol.CardView{InstanceID: id.String(), Name: c.name, ManaCost: c.cost, TypeLine: c.typeLine, Owner: me.String(), Controller: me.String()}
				if c == stone {
					cv.ManaAbilities = []protocol.ManaAbilityView{{TapCost: true, Produced: "{C}"}}
				}
				v.Seats[0].Hand.Cards = append(v.Seats[0].Hand.Cards, cv)
				params := map[string]any{"instance_id": id, "from_zone": "hand"}
				if i == 0 {
					var locks []string
					for _, l := range tc.locked {
						locks = append(locks, v.Battlefield.Cards[l].InstanceID)
					}
					params["locked_sources"] = locks
				}
				raw, err := json.Marshal(params)
				if err != nil {
					t.Fatal(err)
				}
				moves = append(moves, legal.Move{Kind: legal.KindCast, Label: "Cast " + c.name, Player: me, Source: id, Params: raw, Cost: &legal.MoveCost{Mana: c.cost}})
				if i < len(tc.plan) {
					plan = append(plan, aiseat.PlanMember{Index: i, Label: c.name, Held: tc.held > 0 && i == tc.held})
				}
			}
			p := New()
			p.cfg.PlanCastKeepsNext = !tc.off
			got := p.planKeepPrices(aiseat.Input{View: v, Seat: me, Moves: moves}, aiseat.Decision{Index: 0}, plan)
			if tc.want == nil {
				if got != nil {
					t.Fatalf("prices %v, want none: the cast keeps its payment", got)
				}
				return
			}
			var kept []string
			for i, c := range v.Battlefield.Cards {
				if got[c.InstanceID] >= keepRampPrice-keepHeldStep {
					kept = append(kept, lands[i])
				}
			}
			if len(kept) != len(tc.want) {
				t.Fatalf("kept %v for the later member, want %v", kept, tc.want)
			}
			for _, w := range tc.want {
				i := slices.Index(kept, w)
				if w == "any" {
					continue
				}
				if i < 0 {
					t.Fatalf("kept %v for the later member, want %v", kept, tc.want)
				}
				kept = slices.Delete(kept, i, i+1)
			}
		})
	}
}
