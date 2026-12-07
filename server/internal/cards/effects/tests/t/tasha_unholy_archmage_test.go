package testst

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tasha, Unholy Archmage (S82 gap8 g053, S8-32, #6479).

const tashaUnholyOracle = "33ad9da4-35d0-467f-be3b-abb77c00c3d3"

func tashaUnholyOnBattlefield(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	spec, ok := effects.Lookup(tashaUnholyOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Tasha is not registered Full with no caveats")
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	tasha := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Tasha, Unholy Archmage",
		TypeLine: "Legendary Planeswalker — Tasha", OracleID: tashaUnholyOracle, Owner: me.ID, Controller: me.ID})
	effectstest.AddCountersForTest(g, tasha, game.CounterLoyalty, 7)
	return g, me, opp, tasha
}

func tashaUnholyActivate(t *testing.T, g *game.Game, me *game.Player, tasha uuid.UUID, prefix string, targets []game.TargetRef) {
	t.Helper()
	spec, _ := effects.Lookup(tashaUnholyOracle)
	idx := -1
	for i, a := range spec.Activated {
		if strings.HasPrefix(a.Label, prefix) {
			idx = i
		}
	}
	if err := g.ActivateCatalogAbility(me.ID, tasha, idx, game.ActivateAbilityParams{Strict: true, Targets: targets}); err != nil {
		t.Fatalf("activate %s: %v", prefix, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func tashaUnholyHasWard(t *testing.T, g *game.Game, id uuid.UUID) bool {
	t.Helper()
	for _, gr := range effectstest.TmtB1Card(t, g, id).Effective().GrantedAbilities {
		if strings.HasSuffix(gr.Key, "tasha-unholy-archmage/ward") {
			return true
		}
	}
	return false
}

func TestTashaMinusTwoTheOpponentPicksAndTheCreatureKeepsWard(t *testing.T) {
	g, me, opp, tasha := tashaUnholyOnBattlefield(t)
	weak := game.Card{InstanceID: uuid.New(), Name: "Weak", TypeLine: "Creature — Rat", Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID}
	strong := game.Card{InstanceID: uuid.New(), Name: "Strong", TypeLine: "Creature — Dragon", Power: 6, Toughness: 6, Owner: opp.ID, Controller: opp.ID}
	g.WithWriteLock(func() {
		opp.Graveyard.PushTop(weak)
		opp.Graveyard.PushTop(strong)
	})
	tashaUnholyActivate(t, g, me, tasha, "−2", effectstest.PlayerRefs(opp.ID))
	if effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
		t.Fatal("Tasha's controller was asked: the opponent chooses")
	}
	effectstest.AnswerChooseCards(t, g, opp.ID, weak.InstanceID)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(weak.InstanceID) || effectstest.TmtB1Card(t, g, weak.InstanceID).Controller != me.ID {
		t.Fatal("the chosen creature is not on the battlefield under Tasha's controller")
	}
	if !opp.Graveyard.Contains(strong.InstanceID) {
		t.Error("the other creature card left the graveyard")
	}
	if !tashaUnholyHasWard(t, g, weak.InstanceID) {
		t.Fatal("the creature did not gain ward {2}")
	}
	// No duration: the ward outlives Tasha and the turn.
	g.WithWriteLock(func() { _, _ = g.Battlefield.Remove(tasha) })
	effectstest.ToNextUpkeep(t, g)
	g.BumpLayerVersionForTest()
	if !tashaUnholyHasWard(t, g, weak.InstanceID) {
		t.Error("the ward ended with Tasha or the turn")
	}
}

func TestTashaMinusSixTakesThreeCreaturesAndMillsTheRest(t *testing.T) {
	g, me, opp, tasha := tashaUnholyOnBattlefield(t)
	ids := effectstest.SetLibraryTopFirst(opp,
		game.Card{Name: "Bear A", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Bear B", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
		game.Card{Name: "Shock", TypeLine: "Instant"},
		game.Card{Name: "Bear C", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
		game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
	tashaUnholyActivate(t, g, me, tasha, "−6", effectstest.PlayerRefs(opp.ID))
	for _, i := range []int{0, 2, 4} {
		if !g.Battlefield.Contains(ids[i]) || effectstest.TmtB1Card(t, g, ids[i]).Controller != me.ID {
			t.Errorf("creature %d is not on the battlefield under Tasha's controller", i)
		}
	}
	for _, i := range []int{1, 3} {
		if !opp.Graveyard.Contains(ids[i]) {
			t.Errorf("revealed card %d is not in its owner's graveyard", i)
		}
	}
	if !opp.Library.Contains(ids[5]) {
		t.Error("a card below the third creature left the library")
	}
}

func TestTashaPlusOneShrinksCreaturesThatAttackYouOrHer(t *testing.T) {
	g, me, _, tasha := tashaUnholyOnBattlefield(t)
	tashaUnholyActivate(t, g, me, tasha, "+1", nil)
	attacker := effectstest.ToNextUpkeep(t, g)
	a := effectstest.SfPush(g, attacker.ID, "At You", "Creature — Bear", 3, nil)
	b := effectstest.SfPush(g, attacker.ID, "At Tasha", "Creature — Bear", 3, nil)
	c := effectstest.SfPush(g, attacker.ID, "Elsewhere", "Creature — Bear", 3, nil)
	var other uuid.UUID
	for _, p := range g.Seats {
		if p.ID != me.ID && p.ID != attacker.ID {
			other = p.ID
		}
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(a, me.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	if err := g.DeclareAttacker(b, tasha); err != nil {
		t.Fatalf("DeclareAttacker at Tasha: %v", err)
	}
	if err := g.DeclareAttacker(c, other); err != nil {
		t.Fatalf("DeclareAttacker at another player: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"the creature attacking you": a, "the creature attacking Tasha": b} {
		if n := effectstest.TmtB1Card(t, g, id).Counters[game.CounterMinusOne]; n != 1 {
			t.Errorf("%s has %d -1/-1 counters, want 1", name, n)
		}
	}
	if n := effectstest.TmtB1Card(t, g, c).Counters[game.CounterMinusOne]; n != 0 {
		t.Errorf("a creature attacking another player got %d -1/-1 counters", n)
	}
}
