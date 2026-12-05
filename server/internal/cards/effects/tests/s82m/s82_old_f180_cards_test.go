package testss82m

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f180_cards_test.go — gap7 batch f180 (#6479). Each test plays the real
// catalog entry and asserts what its text says.

const (
	f180Countess = "46927894-eb96-4bb4-bc3d-56f698c4706a"
	f180Queen    = "6206e6b7-20b4-4299-8c99-0dbc407badda"
)

func f180Full(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Errorf("%s is not registered", name)
		return
	}
	if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
	}
}

func TestF180CardsAreRegisteredAndWhole(t *testing.T) {
	f180Full(t, f180Countess, "The Countess of Counterspells")
	f180Full(t, f180Queen, "The Underworld Fantasy Queen")
}

// f180CastBear casts a creature spell from the active seat's hand and lets the Countess's
// trigger go on the stack, leaving the yes/no for the caller.
func f180CastBear(t *testing.T, g *game.Game) uuid.UUID {
	t.Helper()
	id := effectstest.CastCatalogSpell(t, g, "Test Bear", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func TestF180CountessCountersAPermanentSpellAndMakesANailCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "The Countess of Counterspells", "Legendary Creature — Faerie Artist", f180Countess, 1, 3)
	spell := f180CastBear(t, g)
	effectstest.AnswerConfirmFor(t, g, me, true)
	effectstest.PassPriorityAroundTable(t, g)
	var nails, bears int
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == spell {
			t.Error("the countered spell resolved onto the battlefield")
		}
		if c.IsToken() && c.Name == "Test Bear" {
			bears++
			if !c.HasSubtype("Nail") || !c.HasCardType("artifact") || c.HasCardType("creature") {
				t.Errorf("the copy is %q, want only an artifact — Nail", c.TypeLine)
			}
			if strings.Contains(strings.ToLower(c.TypeLine), "bear") {
				t.Errorf("the copy kept the Bear type: %q", c.TypeLine)
			}
			nails++
		}
	}
	if bears != 1 || nails != 1 {
		t.Errorf("%d Nail copies, want 1", bears)
	}
	inGrave := false
	for _, c := range me.Graveyard.Cards {
		inGrave = inGrave || c.InstanceID == spell
	}
	if !inGrave {
		t.Error("the countered spell is not in the graveyard")
	}
}

func TestF180CountessDeclinedLetsTheSpellResolve(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "The Countess of Counterspells", "Legendary Creature — Faerie Artist", f180Countess, 1, 3)
	spell := f180CastBear(t, g)
	effectstest.AnswerConfirmFor(t, g, me, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(spell) {
		t.Error("the declined spell did not resolve")
	}
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Test Bear" {
			t.Error("a copy was made though nothing was countered")
		}
	}
}

func TestF180CountessIgnoresASpellItsOwnerCastNotAPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B12Push(g, me.ID, "The Countess of Counterspells", "Legendary Creature — Faerie Artist", f180Countess, 1, 3)
	effectstest.AdvanceToMain(t, g)
	bolt := effectstest.HandCardFull(me, "Lightning Bolt", "Instant", "{R}", effectstest.LightningBoltOracle, []string{"R"})
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{R}"); err != nil {
		t.Fatal(err)
	}
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceConfirm {
			t.Fatal("the Countess asked about an instant")
		}
	}
}

func TestF180CountessCountersASpellOnlyWithTenNails(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	countess := effectstest.B12Push(g, me.ID, "The Countess of Counterspells", "Legendary Creature — Faerie Artist", f180Countess, 1, 3)
	for i := 0; i < 9; i++ {
		effectstest.B12Permanent(g, me.ID, "Nail", "Artifact — Nail")
	}
	spell := f180CastBear(t, g)
	effectstest.AnswerConfirmFor(t, g, me, false)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{U}{U}"); err != nil {
		t.Fatal(err)
	}
	target := []game.TargetRef{{Kind: game.TargetCard, ID: spell}}
	if err := g.ActivateCatalogAbility(me.ID, countess, 0, game.ActivateAbilityParams{Strict: true, Targets: target}); err == nil {
		t.Fatal("the Countess's counter activated with only nine Nails")
	}
	effectstest.B12Permanent(g, me.ID, "Nail", "Artifact — Nail")
	if err := g.ActivateCatalogAbility(me.ID, countess, 0, game.ActivateAbilityParams{Strict: true, Targets: target}); err != nil {
		t.Fatalf("activate with ten Nails: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(spell) {
		t.Error("the spell was not countered")
	}
}

func TestF180QueenBecomesSpringAndMaySacrificeToDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 2, 2)
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Filler", TypeLine: "Sorcery"})
	hand := len(me.Hand.Cards)
	queen := effectstest.EnterFromHand(t, g, me.ID, "The Underworld Fantasy Queen", "Legendary Creature — God", f180Queen)
	hand-- // the Queen was pushed to hand and moved out; she was never in the count
	if got := g.ChosenOptionOf(queen); got != "Spring" {
		t.Fatalf("season %q as she entered, want Spring", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID)
	if c == nil {
		var evs []string
		for _, e := range g.Events {
			evs = append(evs, string(e.Kind)+":"+e.Label)
		}
		t.Fatalf("no sacrifice prompt: fodder on battlefield %v, hand %d, events %v", g.Battlefield.Contains(fodder), len(me.Hand.Cards), evs)
	}
	effectstest.AnswerOwnPermanents(t, g, me.ID, fodder)
	if g.Battlefield.Contains(fodder) {
		t.Error("the creature was not sacrificed")
	}
	if got := len(me.Hand.Cards); got != hand+2 {
		t.Errorf("hand %d, want %d (a card drawn)", got, hand+2)
	}
}

func TestF180SummerCountsOpponentsCreaturesDyingAndFallDrains(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	queen := effectstest.B12Push(g, me.ID, "The Underworld Fantasy Queen", "Legendary Creature — God", f180Queen, 3, 3)
	g.WithWriteLock(func() { g.SetChosenOptionForEffect(queen, me.ID, "Summer") })
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 1, 1)
	effectstest.KillCreature(t, g, me.ID, mine)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, queen, game.CounterPlusOne); got != 0 {
		t.Errorf("my own creature dying gave %d counters in summer", got)
	}
	effectstest.KillCreature(t, g, opp.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, queen, game.CounterPlusOne); got != 1 {
		t.Errorf("an opponent's creature dying gave %d counters in summer, want 1", got)
	}

	g.WithWriteLock(func() { g.SetChosenOptionForEffect(queen, me.ID, "Fall") })
	other := effectstest.B12Creature(g, me.ID, "Other", "Creature — Bear", 1, 1)
	life, oppLife := me.Life, opp.Life
	effectstest.KillCreature(t, g, me.ID, other)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+1 || opp.Life != oppLife-1 {
		t.Errorf("life %d/%d, want %d/%d after a creature died in fall", me.Life, opp.Life, life+1, oppLife-1)
	}
	if got := effectstest.CountersOn(g, queen, game.CounterPlusOne); got != 1 {
		t.Errorf("fall gave a counter: %d", got)
	}
}

func TestF180SeasonsArriveEachUpkeepAndWinterCantAttackOrBlock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	queen := effectstest.B12Push(g, me.ID, "The Underworld Fantasy Queen", "Legendary Creature — God", f180Queen, 3, 3)
	set := func(s string) {
		g.WithWriteLock(func() { g.SetChosenOptionForEffect(queen, me.ID, s) })
	}
	restrictions := func() game.Restriction { return effectstest.AuraRestrictions(t, g, queen) }
	set("Spring")
	if restrictions()&game.CantAttackOrBlock != 0 {
		t.Error("Her Majesty can't attack or block in spring")
	}
	for _, step := range []struct{ from, to string }{{"Spring", "Summer"}, {"Summer", "Fall"}, {"Fall", "Winter"}, {"Winter", "Spring"}} {
		set(step.from)
		effectstest.AdvanceToUpkeepOf(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		if got := g.ChosenOptionOf(queen); got != step.to {
			t.Errorf("the season after %s is %q, want %s", step.from, got, step.to)
		}
		effectstest.AdvanceToMain(t, g)
	}
	set("Winter")
	if restrictions()&game.CantAttackOrBlock != game.CantAttackOrBlock {
		t.Error("Her Majesty can attack or block in winter")
	}
}
