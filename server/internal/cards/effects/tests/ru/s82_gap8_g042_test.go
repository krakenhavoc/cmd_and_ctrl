package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g042_test.go — S82 GAP8 batch g042, seam S8-26 (#6479): the
// Three Pigs spellbook and the cards that name it. Each test plays the
// real catalog entry.

const (
	g042DroverOracle    = "b46b282a-5cb1-4ef2-8a07-6af922cf09c2"
	g042PortentOracle   = "1e85ed89-da61-4ab2-8616-eb2456724268"
	g042RebellionOracle = "39e84302-785f-40d4-8ac7-8bb0ee6857cb"
)

func TestG042CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		g042DroverOracle: "Drover of the Swine", g042PortentOracle: "Porcine Portent",
		g042PortentOracle + "#1": "Lend a Ham", g042RebellionOracle: "Swine Rebellion",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q, %s, caveats %v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
	if got := effects.Spellbook("Three Pigs"); len(got) != 3 {
		t.Fatalf("Three Pigs spellbook %v, want the three Little Pigs", got)
	}
}

// g042Field lists the conjured cards on the battlefield controlled by who.
func g042Field(g *game.Game, who uuid.UUID) []game.Card {
	var out []game.Card
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured && c.Controller == who {
				out = append(out, c)
			}
		}
	})
	return out
}

func g042Hand(g *game.Game, p *game.Player) []game.Card {
	var out []game.Card
	g.ReadSnapshot(func() {
		for _, c := range p.Hand.Cards {
			if c.Conjured {
				out = append(out, c)
			}
		}
	})
	return out
}

// g042PickWholeBook answers the open pick, which must offer the whole
// Three Pigs spellbook, with index; it returns the name taken.
func g042PickWholeBook(t *testing.T, g *game.Game, seat uuid.UUID, index int) string {
	t.Helper()
	pick := effectstest.LatestOptionPickFor(g, seat)
	if pick == nil || len(pick.PickOptions) != 3 {
		t.Fatalf("pick %+v, want the three Pigs", pick)
	}
	book := effects.Spellbook("Three Pigs")
	for i, o := range pick.PickOptions {
		if o.Label != book[i] {
			t.Fatalf("offered %q at %d, want %q", o.Label, i, book[i])
		}
	}
	took := pick.PickOptions[index].Label
	effectstest.AnswerOptionPick(t, g, seat, index)
	return took
}

func g042Boar(g *game.Game, owner uuid.UUID, name string) uuid.UUID {
	return effectstest.B12Creature(g, owner, name, "Creature — Boar", 2, 2)
}

func g042DroverMode(t *testing.T, g *game.Game, me *game.Player, mode int) {
	t.Helper()
	effectstest.CastRingCreature(t, g, "Drover of the Swine", "Creature — Human Warlock", g042DroverOracle, 5, 5)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceModePick, me.ID)
	if pick == nil {
		t.Fatalf("no mode prompt: %+v", g.PendingChoices)
	}
	if err := g.ResolveModePick(pick.ID, me.ID, []int{mode}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
}

func TestG042DroverConjuresAPigOfYourChoiceOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g042DroverMode(t, g, me, 0)
	effectstest.PassPriorityAroundTable(t, g)
	took := g042PickWholeBook(t, g, me.ID, 2)
	got := g042Field(g, me.ID)
	if len(got) != 1 || got[0].Name != took || took != "Third Little Pig" || !got[0].HasSubtypeWord("Boar") {
		t.Fatalf("conjured onto the battlefield %+v, want Third Little Pig", got)
	}
}

func TestG042DroverReturnsUpToThreeBoarsWithDifferentNames(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	grave := func(name, typeLine string) uuid.UUID {
		id := uuid.New()
		me.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: "{1}{G}",
			Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		return id
	}
	a := grave("Boar A", "Creature — Boar")
	b := grave("Boar B", "Creature — Boar")
	twin := grave("Boar A", "Creature — Boar")
	bear := grave("Not a Boar", "Creature — Bear")
	g042DroverMode(t, g, me, 1)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatalf("no target prompt: %+v", g.PendingChoices)
	}
	refs := func(ids ...uuid.UUID) []game.TargetRef {
		var out []game.TargetRef
		for _, id := range ids {
			out = append(out, game.TargetRef{Kind: game.TargetCard, ID: id})
		}
		return out
	}
	if err := g.ResolvePickTargets(pick.ID, me.ID, refs(a, twin)); err == nil {
		t.Fatal("two Boars named alike are one name; the set rule refuses them")
	}
	if err := g.ResolvePickTargets(pick.ID, me.ID, refs(a, bear)); err == nil {
		t.Fatal("a Bear is not a Boar card")
	}
	if err := g.ResolvePickTargets(pick.ID, me.ID, refs(a, b)); err != nil {
		t.Fatalf("two differently named Boars: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if !g.Battlefield.Contains(id) {
			t.Errorf("Boar %s should have returned", id)
		}
	}
	if effectstest.B12ZoneOf(g, twin) != game.ZoneGraveyard || effectstest.B12ZoneOf(g, bear) != game.ZoneGraveyard {
		t.Error("the cards not targeted stay in the graveyard")
	}
}

func TestG042PorcinePortentConjuresAPigAndPumpsYourBoars(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := g042Boar(g, opp.ID, "Their Boar")
	effectstest.EnterFromHand(t, g, me.ID, "Porcine Portent", "Enchantment", g042PortentOracle)
	effectstest.PassPriorityAroundTable(t, g)
	took := g042PickWholeBook(t, g, me.ID, 0)
	got := g042Field(g, me.ID)
	if len(got) != 1 || got[0].Name != took || took != "First Little Pig" {
		t.Fatalf("conjured %+v, want First Little Pig", got)
	}
	pig := effectstest.LayeredCard(t, g, got[0].InstanceID)
	if pig.CurrentPower() != 3 || pig.CurrentToughness() != 3 {
		t.Errorf("First Little Pig is %d/%d under the anthem, want 3/3", pig.CurrentPower(), pig.CurrentToughness())
	}
	if c := effectstest.LayeredCard(t, g, theirs); c.CurrentPower() != 2 {
		t.Errorf("an opponent's Boar is %d/%d, want 2/2: the anthem is yours only", c.CurrentPower(), c.CurrentToughness())
	}
}

func TestG042LendAHamExilesAndGainsALifePerBoarYouControlAfterTheExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g042Boar(g, me.ID, "Boar A")
	g042Boar(g, me.ID, "Boar B")
	victim := g042Boar(g, me.ID, "Boar C")
	life := me.Life
	effectstest.CastCatalogSpell(t, g, "Lend a Ham", "Instant — Adventure", g042PortentOracle+"#1",
		[]game.TargetRef{{Kind: game.TargetCard, ID: victim}})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.B12ZoneOf(g, victim) != game.ZoneExile {
		t.Fatalf("the target is in %s, want exile", effectstest.B12ZoneOf(g, victim))
	}
	if me.Life != life+2 {
		t.Errorf("life %d, want %d: two Boars remain after the exile", me.Life, life+2)
	}
}

func TestG042SwineRebellionWithThreeBoarNamesConjuresEveryPig(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	g042Boar(g, me.ID, "Boar A")
	g042Boar(g, me.ID, "Boar B")
	g042Boar(g, me.ID, "Boar C")
	effectstest.CastCatalogSpell(t, g, "Swine Rebellion", "Sorcery", g042RebellionOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	got := g042Field(g, me.ID)
	if len(got) != 3 {
		t.Fatalf("conjured %+v, want the three Pigs", got)
	}
	if pick := effectstest.LatestOptionPickFor(g, me.ID); pick != nil {
		t.Fatalf("no question is asked with three names: %+v", pick)
	}
}

func TestG042SwineRebellionWithTwoBoarNamesConjuresTwoAndPutsOneOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	g042Boar(g, me.ID, "Boar A")
	g042Boar(g, me.ID, "Boar A")
	g042Boar(g, me.ID, "Boar B")
	effectstest.CastCatalogSpell(t, g, "Swine Rebellion", "Sorcery", g042RebellionOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	first := g042PickWholeBook(t, g, me.ID, 1)
	second := g042PickWholeBook(t, g, me.ID, 1)
	if first != "Second Little Pig" || second != first {
		t.Fatalf("picked %q then %q", first, second)
	}
	if got := g042Hand(g, me); len(got) != 2 {
		t.Fatalf("hand %+v after two conjures, want two Second Little Pigs", got)
	}
	put := effectstest.LatestOptionPickFor(g, me.ID)
	if put == nil || len(put.PickOptions) != 2 {
		t.Fatalf("put question %+v, want the two conjured cards", put)
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	if got := g042Field(g, me.ID); len(got) != 1 || got[0].Name != "Second Little Pig" {
		t.Fatalf("battlefield %+v, want one Second Little Pig", got)
	}
	if got := g042Hand(g, me); len(got) != 1 {
		t.Fatalf("hand %+v, want the other Pig", got)
	}
}
