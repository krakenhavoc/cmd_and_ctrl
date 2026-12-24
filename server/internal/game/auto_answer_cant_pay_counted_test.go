package game

import (
	"testing"

	"github.com/google/uuid"
)

// auto_answer_cant_pay_counted_test.go — #7773, a computed source in the count
// of #6804's "can't pay" proof: Everflowing Chalice adds {C} for each
// charge counter on it, so one cast for zero kicks adds nothing, and a
// tax its controller can't otherwise pay is still declined for them.

func chaliceHook(t *testing.T) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID != "zz-chalice" {
			return nil
		}
		return []ManaAbilityShape{{TapCost: true, Label: "{T}: Add {C} for each charge counter on this artifact.",
			ProducedFunc: func(g *Game, _, source uuid.UUID) ManaOutput {
				c := g.findCardByIDLocked(source)
				if c == nil {
					return ManaOutput{}
				}
				return ManaOutput{Amount: ManaAmount{Options: []string{"C"}, N: c.Counters[CounterCharge]}}
			}}}
	})
}

func chaliceForTest(g *Game, p *Player, charge int) uuid.UUID {
	id := pushBattlefieldForTest(g, p.ID, "Chalice", "Artifact", "zz-chalice")
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.InstanceID == id && charge > 0 {
			c.Counters = map[string]int{CounterCharge: charge}
		}
	}
	return id
}

func TestAnUnpayablePayUnlessCountsAComputedSource(t *testing.T) {
	for _, tc := range []struct {
		name    string
		charge  int
		cost    string
		decline bool
	}{
		{"a Chalice with no charge counters against {1}", 0, "{1}", true},
		{"a Chalice with one charge counter against {2}", 1, "{2}", true},
		{"a Chalice with two charge counters against {3}", 2, "{3}", true},
		{"a Chalice with one charge counter against {1}", 1, "{1}", false},
		{"a Chalice with two charge counters against {2}", 2, "{2}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			chaliceHook(t)
			g, p := cantPayTable(t)
			chaliceForTest(g, p, tc.charge)
			tax := queueCantPayTax(t, g, p.ID, tc.cost)
			id, _, ok := g.NextAutoAnswer()
			if got := ok && id == tax.ID; got != tc.decline {
				t.Fatalf("declined = %v, want %v", got, tc.decline)
			}
			if tc.decline && g.canPayCostLocked(p, payUnlessFrameOf(tax).cost, uuid.Nil) {
				t.Error("declined a cost the payment covers")
			}
		})
	}
}

// Tapping a Chalice with no counters still taps a permanent for mana, so
// beside a source with a triggered mana ability the count is unknown and
// the tax is asked.
func TestAnUnpayablePayUnlessAsksBesideAManaTrigger(t *testing.T) {
	chaliceHook(t)
	g, p := cantPayTable(t)
	chaliceForTest(g, p, 0)
	pushBattlefieldForTest(g, g.Seats[1].ID, "Flare", "Enchantment", "zz-flare")
	withCatalogManaTriggers(t, func(key string) []ManaTrigger {
		if key == "zz-flare" {
			return []ManaTrigger{wildGrowthTrigger("{C}")}
		}
		return nil
	})
	tax := queueCantPayTax(t, g, p.ID, "{1}")
	if id, _, ok := g.NextAutoAnswer(); ok && id == tax.ID {
		t.Fatal("declined a tax a mana trigger might pay")
	}
}
