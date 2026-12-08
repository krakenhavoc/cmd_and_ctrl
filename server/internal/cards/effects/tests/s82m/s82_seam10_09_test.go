package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam10_09_test.go — S82 GAP10 seam S10-09 (#6479): random targets
// II. Goblin Polka Band (a chosen number of random targets, paid per target
// in red) and Power Struggle (a type and an opponent rolled for the first
// random target, under the owner's Q23 reading).

const (
	polkaBandOracle     = "ca1bc31a-2cb1-4630-8513-a68816938c8a"
	powerStruggleOracle = "159789a3-cef3-4260-9ea4-65856df5c523"
)

func polkaBand(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Goblin Polka Band",
		TypeLine: "Creature — Goblin", ManaCost: "{R}{R}", OracleID: polkaBandOracle, Power: 1, Toughness: 1, Owner: owner, Controller: owner})
}

func itemTargetsFrom(t *testing.T, g *game.Game, source uuid.UUID) []game.TargetRef {
	t.Helper()
	for _, it := range g.StackMeta {
		if it != nil && it.SourceCardID == source {
			return it.Targets
		}
	}
	t.Fatal("no stack item from the source")
	return nil
}

func TestSeam1009PolkaBandTapsXRandomCreaturesAndFreezesGoblins(t *testing.T) {
	spec, ok := effects.Lookup(polkaBandOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec.Completeness)
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	band := polkaBand(g, me.ID)
	goblin := effectstest.B12Creature(g, opp.ID, "Goblin Raider", "Creature — Goblin", 2, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{R}{R}{R}"); err != nil {
		t.Fatal(err)
	}
	// Three creatures (the band itself among them) can't be four targets.
	if err := g.ActivateCatalogAbility(me.ID, band, 0, game.ActivateAbilityParams{XValue: 4, Strict: true}); err == nil {
		t.Fatal("four random targets among three creatures was accepted")
	}
	if err := g.ActivateCatalogAbility(me.ID, band, 0, game.ActivateAbilityParams{XValue: 3, Strict: true}); err != nil {
		t.Fatalf("activate X=3: %v", err)
	}
	targets := itemTargetsFrom(t, g, band)
	seen := map[uuid.UUID]bool{}
	for _, r := range targets {
		seen[r.ID] = true
	}
	if len(targets) != 3 || len(seen) != 3 || !seen[band] || !seen[goblin] || !seen[bear] {
		t.Fatalf("targets %+v, want the three creatures once each", targets)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{goblin, bear} {
		c, _ := g.LookupCardForEffect(id)
		if !c.Tapped {
			t.Errorf("%s is untapped", c.Name)
		}
	}
	g2, _ := g.LookupCardForEffect(goblin)
	b2, _ := g.LookupCardForEffect(bear)
	if len(g2.NextUntapSkips) == 0 {
		t.Error("the Goblin tapped this way will untap")
	}
	if len(b2.NextUntapSkips) != 0 {
		t.Error("the Bear is held tapped; only Goblins are")
	}
	// The band was tapped by its own cost, so it was not tapped this way.
	if c, _ := g.LookupCardForEffect(band); len(c.NextUntapSkips) != 0 {
		t.Error("the already-tapped band is held; it was not tapped this way")
	}
}

func TestSeam1009PolkaBandPaysForEachTargetInRedOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	band := polkaBand(g, me.ID)
	effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{C}{C}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, band, 0, game.ActivateAbilityParams{XValue: 2, Strict: true}); err == nil {
		t.Fatal("two targets paid with colourless mana was accepted")
	}
	if err := g.ActivateCatalogAbility(me.ID, band, 0, game.ActivateAbilityParams{XValue: 0, Strict: true}); err != nil {
		t.Fatalf("X=0 for {2}: %v", err)
	}
	if n := len(itemTargetsFrom(t, g, band)); n != 0 {
		t.Fatalf("X=0 drew %d targets", n)
	}
}

func powerStruggleTable(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	spec, ok := effects.Lookup(powerStruggleOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 1 {
		t.Fatalf("spec: %+v %v", spec.Completeness, spec.Caveats)
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Power Struggle", TypeLine: "Enchantment",
		ManaCost: "{2}{U}{U}{U}", OracleID: powerStruggleOracle, Owner: me.ID, Controller: me.ID})
	return g, me
}

func TestSeam1009PowerStruggleExchangesSameRolledTypeWithARandomOpponent(t *testing.T) {
	g, _ := powerStruggleTable(t)
	upkeep := 1
	player := g.Seats[upkeep]
	// The upkeep player's only artifact, creature or land is a creature;
	// each opponent has one creature and one land.
	mine := effectstest.B12Creature(g, player.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := map[uuid.UUID]uuid.UUID{}
	for i, p := range g.Seats {
		if i == upkeep {
			continue
		}
		theirs[effectstest.B12Creature(g, p.ID, "Wolf", "Creature — Wolf", 2, 2)] = p.ID
		effectstest.SeedLand(g, p.ID, "Forest", "Basic Land — Forest", "")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, upkeep)
	var item *game.StackItem
	for _, it := range g.StackMeta {
		if it != nil && it.Label != "" && len(it.Targets) == 2 {
			item = it
		}
	}
	if item == nil {
		for _, ev := range g.Events {
			t.Logf("%s %s", ev.Kind, ev.Label)
		}
		for _, pc := range g.PendingChoices {
			t.Logf("pending %+v", *pc)
		}
		t.Logf("pending triggers %d", len(g.PendingTriggers))
		t.Fatalf("no Power Struggle trigger with two targets: %+v", g.StackMeta)
	}
	if item.Targets[0].ID != mine {
		t.Fatalf("first target %v, want the Bear", item.Targets[0].ID)
	}
	other := item.Targets[1].ID
	owner, ok := theirs[other]
	if !ok {
		t.Fatalf("second target %v is not an opponent's creature", other)
	}
	effectstest.PassPriorityAroundTable(t, g)
	a, _ := g.LookupCardForEffect(mine)
	b, _ := g.LookupCardForEffect(other)
	if a.Controller != owner || b.Controller != player.ID {
		t.Fatalf("after the exchange the Bear is %v's and the Wolf %v's", a.Controller, b.Controller)
	}
}

func TestSeam1009PowerStruggleRemovedWithNothingOfTheRolledType(t *testing.T) {
	g, _ := powerStruggleTable(t)
	upkeep := 1
	player := g.Seats[upkeep]
	mine := effectstest.SeedLand(g, player.ID, "Island", "Basic Land — Island", "")
	// No opponent controls a land, so a land rolled has nothing to match.
	for i, p := range g.Seats {
		if i != upkeep {
			effectstest.B12Creature(g, p.ID, "Wolf", "Creature — Wolf", 2, 2)
		}
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, upkeep)
	for _, it := range g.StackMeta {
		if it != nil && len(it.Targets) > 0 && it.Targets[0].ID == mine {
			t.Fatalf("the trigger went on the stack with %+v", it.Targets)
		}
	}
	if c, _ := g.LookupCardForEffect(mine); c.Controller != player.ID {
		t.Fatal("the Island changed hands")
	}
}

func TestSeam1009PowerStruggleRecheckHoldsTheRolledOpponent(t *testing.T) {
	g, me := powerStruggleTable(t)
	upkeep := 1
	player := g.Seats[upkeep]
	effectstest.B12Creature(g, player.ID, "Bear", "Creature — Bear", 2, 2)
	for i, p := range g.Seats {
		if i != upkeep {
			effectstest.B12Creature(g, p.ID, "Wolf", "Creature — Wolf", 2, 2)
		}
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, upkeep)
	var item *game.StackItem
	for _, it := range g.StackMeta {
		if it != nil && len(it.Targets) == 2 {
			item = it
		}
	}
	if item == nil {
		t.Fatal("no trigger")
	}
	other := item.Targets[1].ID
	c, _ := g.LookupCardForEffect(other)
	// Give the second target to another player in response: it is no
	// longer controlled by the rolled opponent, so it is illegal and
	// nothing is exchanged (CR 608.2b).
	next := me.ID
	if next == c.Controller {
		next = g.Seats[2].ID
		if next == c.Controller {
			next = g.Seats[3].ID
		}
	}
	if next == player.ID {
		next = g.Seats[(upkeep+2)%len(g.Seats)].ID
		if next == c.Controller {
			next = g.Seats[(upkeep+3)%len(g.Seats)].ID
		}
	}
	if !g.GainControlForEffect(uuid.Nil, other, next, g.UntilEndOfTurnDuration(), "test — gain control") {
		t.Fatal("GainControlForEffect refused")
	}
	effectstest.PassPriorityAroundTable(t, g)
	b, _ := g.LookupCardForEffect(item.Targets[0].ID)
	if b.Controller != player.ID {
		t.Fatal("exchanged with a target that is no longer the rolled opponent's")
	}
}
