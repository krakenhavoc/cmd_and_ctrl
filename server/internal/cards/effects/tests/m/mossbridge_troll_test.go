package testsm

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const mossbridgeTrollOracle = "87aa466e-7985-40ff-bef6-dcae35fe0106"

func TestMossbridgeTrollIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(mossbridgeTrollOracle)
	if !ok || spec.Name != "Mossbridge Troll" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v, %v", spec, ok)
	}
}

// trollTable puts the Troll and creatures of the given powers under the
// active player (all just arrived: summoning sickness does not matter).
func trollTable(t *testing.T, powers ...int) (*game.Game, *game.Player, uuid.UUID, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	troll := effectstest.PushCatalogPermanent(g, me.ID, "Mossbridge Troll", "Creature — Troll", mossbridgeTrollOracle, true)
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == troll {
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = 5, 5
			}
		}
		for _, p := range powers {
			c := game.Card{InstanceID: uuid.New(), Name: "Helper", TypeLine: "Creature — Beast", Power: p, Toughness: p,
				Owner: me.ID, Controller: me.ID, SummonedThisTurn: true}
			g.Battlefield.PushTop(c)
			ids = append(ids, c.InstanceID)
		}
	})
	return g, me, troll, ids
}

func trollPower(t *testing.T, g *game.Game, id uuid.UUID) int {
	t.Helper()
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok {
		t.Fatal("the Troll left the battlefield")
	}
	return c.CurrentPower()
}

// Creatures with total power 10 or more, summoning sick or not, pay it: they
// tap, the Troll does not, and it gets +20/+20. Nothing crews or saddles.
func TestMossbridgeTrollTapsCreaturesWithTotalPowerTen(t *testing.T) {
	g, me, troll, ids := trollTable(t, 6, 4, 3)
	before := len(g.Events)
	if err := g.ActivateCatalogAbility(me.ID, troll, 0, game.ActivateAbilityParams{CrewIDs: ids[:2], Strict: true}); err != nil {
		t.Fatalf("activate with power 10: %v", err)
	}
	for _, id := range ids[:2] {
		if c, _ := effectstest.BattlefieldCard(g, id); !c.Tapped {
			t.Error("a creature named to pay is untapped")
		}
	}
	if c, _ := effectstest.BattlefieldCard(g, troll); c.Tapped {
		t.Error("the Troll tapped")
	}
	for _, ev := range g.Events[before:] {
		if ev.Kind == game.EventCrewedVehicle || ev.Kind == game.EventSaddledMount {
			t.Errorf("a %s event for a cost that is no keyword", ev.Kind)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p := trollPower(t, g, troll); p != 25 {
		t.Fatalf("Troll power %d, want 25", p)
	}
}

// The refusals: power under 10, the Troll itself named, a tapped creature.
func TestMossbridgeTrollRefusesAnUnpayableCost(t *testing.T) {
	g, me, troll, ids := trollTable(t, 6, 3, 5)
	act := func(crew []uuid.UUID) error {
		return g.ActivateCatalogAbility(me.ID, troll, 0, game.ActivateAbilityParams{CrewIDs: crew, Strict: true})
	}
	if err := act(ids[:2]); err == nil {
		t.Fatal("power 9 paid a cost of 10")
	}
	if err := act([]uuid.UUID{troll, ids[0]}); err == nil {
		t.Fatal("the Troll tapped itself to pay its own cost")
	}
	if err := act(nil); err == nil {
		t.Fatal("no creatures paid")
	}
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == ids[2] {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	if err := act([]uuid.UUID{ids[0], ids[2]}); err == nil {
		t.Fatal("a tapped creature paid")
	} else if !errors.Is(err, game.ErrAlreadyTapped) {
		t.Logf("tapped creature refused with %v", err)
	}
	if p := trollPower(t, g, troll); p != 5 {
		t.Fatalf("a refused cost pumped the Troll to %d", p)
	}
}

// The view offers the other untapped creatures only, and the bot can find
// the payment.
func TestMossbridgeTrollViewAndEnumerator(t *testing.T) {
	g, me, troll, ids := trollTable(t, 7, 4)
	r := effectstest.ActivatedRowOf(t, g, me.ID, troll, 0)
	row := &r
	if row.CrewCost != 10 || !row.TapPower || row.Saddle {
		t.Fatalf("row crew_cost %d tap_power %v saddle %v", row.CrewCost, row.TapPower, row.Saddle)
	}
	offered := map[string]bool{}
	for _, id := range row.CrewOptions.Cards {
		offered[id] = true
	}
	if offered[troll.String()] || !offered[ids[0].String()] || !offered[ids[1].String()] {
		t.Fatalf("options %v: want the two others and not the Troll", row.CrewOptions.Cards)
	}
	found := false
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type == legal.TypeActivateAbility && m.Source == troll {
			found = true
		}
	}
	if !found {
		t.Error("the bot is not offered the activation")
	}
}

// Regeneration: destroyed, it regenerates instead.
func TestMossbridgeTrollRegenerates(t *testing.T) {
	g, _, troll, _ := trollTable(t)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(troll); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	c, ok := effectstest.BattlefieldCard(g, troll)
	if !ok || !c.Tapped {
		t.Fatalf("on battlefield %v, tapped %v: want regenerated", ok, c.Tapped)
	}
}
