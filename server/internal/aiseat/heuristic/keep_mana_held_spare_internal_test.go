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

type heldSpareLand struct{ name, produced string }

type heldSpareCard struct{ name, cost, typeLine string }

// heldSpareReserve is the sources planKeepPrices reserves for the plan's
// second member when the bot casts the plan's first member with the
// other cards in hand, by name, sorted. on is Config.ReserveKeepsHeldCard.
func heldSpareReserve(t *testing.T, lands []heldSpareLand, plan []heldSpareCard, others []heldSpareCard, on bool) []string {
	t.Helper()
	me := uuid.New()
	var bf []protocol.CardView
	for _, l := range lands {
		c := planLand(l.produced)
		c.Name = l.name
		bf = append(bf, c)
	}
	v := planSeatView(me, bf)
	var moves []legal.Move
	var members []aiseat.PlanMember
	for i, c := range append(slices.Clone(plan), others...) {
		id := uuid.New()
		v.Seats[0].Hand.Cards = append(v.Seats[0].Hand.Cards, protocol.CardView{
			InstanceID: id.String(), Name: c.name, ManaCost: c.cost, TypeLine: c.typeLine, Owner: me.String(), Controller: me.String(),
		})
		if i >= len(plan) {
			continue
		}
		raw, err := json.Marshal(map[string]any{"instance_id": id, "from_zone": "hand"})
		if err != nil {
			t.Fatal(err)
		}
		moves = append(moves, legal.Move{Kind: legal.KindCast, Label: "Cast " + c.name, Player: me, Source: id, Params: raw, Cost: &legal.MoveCost{Mana: c.cost}})
		members = append(members, aiseat.PlanMember{Index: i, Label: c.name})
	}
	p := New()
	p.cfg.ReserveKeepsHeldCard = on
	got := p.planKeepPrices(aiseat.Input{View: v, Seat: me, Moves: moves}, aiseat.Decision{Index: 0}, members)
	var kept []string
	for _, c := range v.Battlefield.Cards {
		if got[c.InstanceID] >= keepRampPrice-keepHeldStep {
			kept = append(kept, c.Name)
		}
	}
	slices.Sort(kept)
	return kept
}

// #10000 (seed 15110601, turn 6, seq 990): Kamber, the Plunderer {3}{B}
// with the plan's Predators' Hour {1}{B} next and Thrilling Discovery
// {R}{W} held. Two Swamps reserved left Kamber Spectator Seating and
// Isolated Chapel to tap; a reserve of those two pays Predators' Hour as
// well, and leaves Thrilling Discovery payable instead.
func TestTheReserveLeavesAHeldSorceryPayable10000(t *testing.T) {
	lands := []heldSpareLand{
		{"Spectator Seating", "{R|W}"}, {"Isolated Chapel", "{W|B}"},
		{"Swamp", "{B}"}, {"Swamp", "{B}"}, {"Swamp", "{B}"}, {"Swamp", "{B}"},
	}
	plan := []heldSpareCard{
		{"Kamber, the Plunderer", "{3}{B}", "Legendary Creature — Vampire Rogue"},
		{"Predators' Hour", "{1}{B}", "Sorcery"},
	}
	others := []heldSpareCard{
		{"Thrilling Discovery", "{R}{W}", "Sorcery"},
		{"Nashi, Moon's Legacy", "{1}{B}{B}", "Legendary Creature — Rat Ninja"},
		{"Discreet Retreat", "{3}{B}", "Enchantment"},
	}
	if got, want := heldSpareReserve(t, lands, plan, others, true), []string{"Isolated Chapel", "Spectator Seating"}; !slices.Equal(got, want) {
		t.Errorf("reserved %v for Predators' Hour, want %v: Thrilling Discovery is stranded", got, want)
	}
	if got, want := heldSpareReserve(t, lands, plan, others, false), []string{"Swamp", "Swamp"}; !slices.Equal(got, want) {
		t.Errorf("with the switch off reserved %v, want %v: the test no longer shows the difference", got, want)
	}
	// The guard: with nothing else held, the reserve is the old one.
	if got, want := heldSpareReserve(t, lands, plan, nil, true), []string{"Swamp", "Swamp"}; !slices.Equal(got, want) {
		t.Errorf("with nothing else held reserved %v, want %v", got, want)
	}
}

// #9978's two boards: the plan's next cast is reserved from sources that
// leave the held instant payable in its place.
func TestTheReserveLeavesAHeldInstantPayable9978(t *testing.T) {
	for _, tc := range []struct {
		name  string
		lands []heldSpareLand
		plan  []heldSpareCard
		held  heldSpareCard
		want  [][]string // the reserves that leave the held card payable
		of    []string
	}{
		{
			// H2, seed 15130201, turn 7, seq 314.
			name: "Killer Service keeps Command Tower for Mission Briefing",
			lands: []heldSpareLand{
				{"Forest", "{G}"}, {"Plains", "{W}"}, {"Plains", "{W}"}, {"Plains", "{W}"},
				{"Island", "{U}"}, {"Command Tower", "{W|U|B|R|G}"},
			},
			plan: []heldSpareCard{
				{"Killer Service", "{2}{G}", "Enchantment"},
				{"Final-Word Phantom", "{2}{U}", "Creature — Spirit"},
			},
			held: heldSpareCard{"Mission Briefing", "{U}{U}", "Instant"},
			want: [][]string{{"Command Tower", "Island", "Plains"}},
			of:   []string{"Island", "Plains", "Plains"},
		},
		{
			// T4, seed 15110400, turn 6, seq 980.
			name: "Infernal Grasp keeps a Swamp for Deadly Dispute",
			lands: []heldSpareLand{
				{"Forest", "{G}"}, {"Mountain", "{R}"}, {"Forest", "{G}"}, {"Swamp", "{B}"}, {"Swamp", "{B}"},
			},
			plan: []heldSpareCard{
				{"Infernal Grasp", "{1}{B}", "Instant"},
				{"Garruk's Uprising", "{2}{G}", "Enchantment"},
			},
			held: heldSpareCard{"Deadly Dispute", "{1}{B}", "Instant"},
			// Either Grasp is paid with Swamp and Mountain, or with Swamp
			// and Forest: what is left pays Uprising or Dispute.
			want: [][]string{{"Forest", "Forest", "Swamp"}, {"Forest", "Mountain", "Swamp"}},
			of:   []string{"Forest", "Forest", "Mountain"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := heldSpareReserve(t, tc.lands, tc.plan, []heldSpareCard{tc.held}, true); !slices.ContainsFunc(tc.want, func(w []string) bool { return slices.Equal(got, w) }) {
				t.Errorf("reserved %v for %s, want %v: %s is stranded", got, tc.plan[1].name, tc.want, tc.held.name)
			}
			if got := heldSpareReserve(t, tc.lands, tc.plan, []heldSpareCard{tc.held}, false); !slices.Equal(got, tc.of) {
				t.Errorf("with the switch off reserved %v, want %v: the test no longer shows the difference", got, tc.of)
			}
			if got := heldSpareReserve(t, tc.lands, tc.plan, nil, true); !slices.Equal(got, tc.of) {
				t.Errorf("with nothing else held reserved %v, want %v", got, tc.of)
			}
		})
	}
}
