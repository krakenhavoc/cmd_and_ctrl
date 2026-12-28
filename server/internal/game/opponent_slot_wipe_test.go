package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// opponent_slot_wipe_test.go — #9687 beside #9496. "For each opponent,
// target card in a graveyard that player controls", from a creature that
// dies in a board wipe: every step is asked before the cards have landed,
// so it waits, and the empty seat's step is answered with nothing at the
// boundary instead of taking the ability with it.
func TestAnEmptySeatsClauseThatWaitedOutAWipeKeepsTheAbility(t *testing.T) {
	const oracle = "test-slot-wipe"
	// The table has two opponents; slot 3 is nobody's. First, it is the
	// step open during the wipe.
	for _, slots := range [][]int{{3, 1, 2}, {1, 3, 2}, {1, 2, 3}} {
		var clauses []*TargetSpec
		for _, n := range slots {
			clauses = append(clauses, &TargetSpec{
				Mode: "card", Label: "target creature card in their graveyard", Zones: []ZoneKind{ZoneGraveyard},
				CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool { return c.Name == "Victim" },
				Min:    1, Max: 1, OpponentSlot: n,
			})
		}
		withCatalogTriggers(t, func(id string) []TriggeredAbility {
			if id != oracle {
				return nil
			}
			return []TriggeredAbility{{
				Watches: []EventKind{EventLTB},
				AppliesTo: func(ev Event, source *Card, _ Characteristic, _ *Game) bool {
					return ev.CardID == source.InstanceID && ev.NewZone == ZoneGraveyard
				},
				Targets: clauses[0].Then(clauses[1:]...),
				Build:   func(_ Event, source *Card, _ Characteristic, _ *Game) *StackItem { return cra9496Return(source) },
			}}
		})
		g := newActiveGameWithSeats(t, 3)
		me := g.Seats[0]
		src := tt8096Creature(g, me.ID, "Test Reaper", oracle)
		victims := []uuid.UUID{
			tt8096Creature(g, g.Seats[1].ID, "Victim", ""),
			tt8096Creature(g, g.Seats[2].ID, "Victim", ""),
		}
		cra9496Die(g, append([]uuid.UUID{src}, victims...)...)
		for _, id := range victims {
			pick := findPickTarget(g, me.ID)
			if pick == nil {
				t.Fatalf("slots %v: the ability was dropped", slots)
			}
			if !slices.Equal(pick.PickTargetCards, []uuid.UUID{id}) || pick.PickTargetMin != 1 {
				t.Fatalf("slots %v: offered %v (min %d), want that opponent's card %s", slots, pick.PickTargetCards, pick.PickTargetMin, id)
			}
			if err := g.ResolvePickTarget(pick.ID, me.ID, TargetRef{Kind: TargetCard, ID: id}); err != nil {
				t.Fatalf("slots %v: ResolvePickTarget: %v", slots, err)
			}
		}
		if pick := findPickTarget(g, me.ID); pick != nil {
			t.Errorf("slots %v: the empty seat's step is still asked: %+v", slots, pick)
		}
		item := stackItemFrom(g, src)
		if item == nil || len(item.Targets) != 2 {
			t.Errorf("slots %v: stack item %+v, want it with both targets", slots, item)
		}
	}
}
