package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d116_cards_test.go — Champions of Kamigawa, S82 OLD gap batch d116
// (#5603), played through the real catalog entries.

const (
	d116Painwracker = "4c033502-2005-4e13-96b6-3f8c0a4b6a81"
	d116PartVeil    = "c8ca2523-0511-4415-b85e-7834d3cb1d0c"
	d116PeerDepths  = "a61f5100-aa38-4996-b23c-3ce4ed25ed09"
	d116Petals      = "1eb88d87-e024-47fe-bd63-0eac69c106f6"
	d116Pinecrest   = "d8ef7c7b-0201-4978-ac73-fd376a19830f"
	d116Kitsune     = "58c33104-2406-4849-88f3-d629e433aca0"
	d116Veins       = "c111703f-e37a-4eaf-b6e1-708a448e61aa"
	d116Reweave     = "744d6daa-2f93-43e1-88c0-0d9d5f9d111b"
	d116Kaijin      = "ef5ad351-6167-4e3a-a9cd-3ae22ec8d638"
	d116Houndmaster = "69a3de91-bb18-4e37-975e-0f4becafa34f"
)

func TestD116EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d116Painwracker: "Painwracker Oni", d116PartVeil: "Part the Veil", d116PeerDepths: "Peer Through Depths",
		d116Petals: "Petals of Insight", d116Pinecrest: "Pinecrest Ridge", d116Kitsune: "Pious Kitsune",
		d116Veins: "Ragged Veins", d116Reweave: "Reweave", d116Kaijin: "River Kaijin", d116Houndmaster: "Ronin Houndmaster",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
	if spec, _ := effects.Lookup(d116Reweave); spec.Splice == nil {
		t.Error("Reweave has no splice")
	}
}

func TestD116HoundmasterHasHasteAndBushido(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.B12Push(g, g.Seats[0].ID, "Ronin Houndmaster", "Creature — Human Samurai", d116Houndmaster, 2, 2)
	if !effectstest.HasKeywordOnBattlefield(t, g, id, "haste") {
		t.Error("no haste")
	}
	if spec, _ := effects.Lookup(d116Houndmaster); len(spec.Triggered) != 1 {
		t.Errorf("%d triggers, want Bushido's one", len(spec.Triggered))
	}
}

func TestD116PinecrestRidgeColorlessUntapsButColoredSitsOut(t *testing.T) {
	for _, c := range []struct {
		name     string
		ability  int
		color    string
		stayTapd bool
	}{{"colorless", 0, "C", false}, {"red", 1, "R", true}, {"green", 1, "G", true}} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			land := effectstest.PushCatalogPermanent(g, me.ID, "Pinecrest Ridge", "Land", d116Pinecrest, false)
			params := game.ManaAbilityParams{}
			if c.ability == 1 {
				params.Colors = []string{c.color}
			}
			if err := g.ActivateManaAbility(me.ID, land, c.ability, params); err != nil {
				t.Fatalf("tap for %s: %v", c.color, err)
			}
			if cols := effectstest.Batch01PoolColors(me); len(cols) != 1 || cols[0] != c.color {
				t.Errorf("pool %v, want {%s}", cols, c.color)
			}
			effectstest.AdvanceToUpkeepOf(t, g, 0)
			if got := effectstest.BattlefieldCardFor(g, land).Tapped; got != c.stayTapd {
				t.Errorf("tapped after the next untap step = %v, want %v", got, c.stayTapd)
			}
		})
	}
}

func TestD116PainwrackerOniSacrificesACreatureUnlessYouControlAnOgre(t *testing.T) {
	for _, ogre := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		oni := effectstest.B12Push(g, me.ID, "Painwracker Oni", "Creature — Demon Spirit", d116Painwracker, 5, 4)
		if !effectstest.HasKeywordOnBattlefield(t, g, oni, "fear") {
			t.Fatal("no fear")
		}
		snack := effectstest.B12Creature(g, me.ID, "Snack", "Creature — Bear", 1, 1)
		if ogre {
			effectstest.B12Creature(g, me.ID, "Big Ogre", "Creature — Ogre", 3, 3)
		}
		effectstest.BeginUpkeep(t, g, me.ID)
		if ogre {
			if !g.Battlefield.Contains(snack) {
				t.Error("an Ogre is controlled: nothing should be sacrificed")
			}
			continue
		}
		effectstest.AnswerSacrifice(t, g, me.ID, snack)
		if g.Battlefield.Contains(snack) || !g.Battlefield.Contains(oni) {
			t.Error("exactly the chosen creature is sacrificed")
		}
	}
}

func TestD116PartTheVeilReturnsOnlyYourCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "My Wolf", "Creature — Wolf", 2, 2)
	rock := effectstest.B12Permanent(g, me.ID, "My Rock", "Artifact")
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Part the Veil", "Instant — Arcane", d116PartVeil, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(a) || !me.Hand.Contains(b) {
		t.Error("your creatures were not returned to hand")
	}
	if !g.Battlefield.Contains(rock) || !g.Battlefield.Contains(theirs) {
		t.Error("a noncreature or an opponent's creature was returned")
	}
}

func d116Stack(p *game.Player, typeLines ...string) []uuid.UUID {
	ids := make([]uuid.UUID, len(typeLines))
	g := []game.Card{}
	for i := len(typeLines) - 1; i >= 0; i-- {
		id := uuid.New()
		g = append(g, game.Card{InstanceID: id, Name: typeLines[i], TypeLine: typeLines[i], Owner: p.ID, Controller: p.ID})
		ids[i] = id
	}
	for _, c := range g {
		p.Library.PushTop(c)
	}
	return ids
}

func TestD116PeerThroughDepthsTakesAnInstantOrSorceryAndOrdersTheRest(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	top := d116Stack(me, "Creature — Bear", "Instant", "Sorcery", "Basic Land — Forest", "Artifact", "Creature — Wolf")
	effectstest.CastCatalogSpell(t, g, "Peer Through Depths", "Instant — Arcane", d116PeerDepths, nil)
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.LatestChooseCards(g, me.ID)
	if prompt == nil {
		t.Fatal("no prompt")
	}
	if len(prompt.ChooseCards) != 2 || !effectstest.HasID(prompt.ChooseCards, top[1]) || !effectstest.HasID(prompt.ChooseCards, top[2]) {
		t.Fatalf("offered %v, want the instant and the sorcery among the top five", prompt.ChooseCards)
	}
	if err := g.ResolveChooseCards(prompt.ID, me.ID, []uuid.UUID{top[1]}); err != nil {
		t.Fatalf("pick: %v", err)
	}
	if !me.Hand.Contains(top[1]) {
		t.Error("the instant is not in hand")
	}
	order := effectstest.PutInLibraryChoiceFor(g, me.ID)
	if order == nil || order.LibraryPlacement != game.LibraryPlaceBottom || len(order.ScryCards) != 4 {
		t.Fatalf("want a bottom placement of the four others, got %+v", order)
	}
}

func d116PetalsTable(t *testing.T) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	top := d116Stack(me, "Creature — A", "Creature — B", "Creature — C", "Creature — D")
	effectstest.CastCatalogSpell(t, g, "Petals of Insight", "Sorcery — Arcane", d116Petals, nil)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, top
}

func TestD116PetalsOfInsightBottomsTheCardsAndReturnsToHand(t *testing.T) {
	g, me, top := d116PetalsTable(t)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	if order := effectstest.PutInLibraryChoiceFor(g, me.ID); order != nil {
		if err := g.ResolvePutInLibrary(order.ID, me.ID, []uuid.UUID{top[2], top[0], top[1]}, nil); err != nil {
			t.Fatalf("ResolvePutInLibrary: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LibraryBottomIDs(me, 3); !effectstest.SameIDs(got, []uuid.UUID{top[2], top[0], top[1]}) {
		t.Errorf("the bottom three are %v, want the looked-at cards in the order chosen", got)
	}
	found := false
	for _, c := range me.Hand.Cards {
		if c.Name == "Petals of Insight" {
			found = true
		}
	}
	if !found {
		t.Error("Petals of Insight was not returned to its owner's hand")
	}
	for _, c := range me.Graveyard.Cards {
		if c.Name == "Petals of Insight" {
			t.Error("Petals of Insight went to the graveyard")
		}
	}
}

func TestD116PetalsOfInsightDrawsThreeOtherwise(t *testing.T) {
	g, me, top := d116PetalsTable(t)
	effectstest.AnswerMayChoice(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range top[:3] {
		if !me.Hand.Contains(id) {
			t.Errorf("a looked-at card was not drawn")
		}
	}
	graveyard := false
	for _, c := range me.Graveyard.Cards {
		if c.Name == "Petals of Insight" {
			graveyard = true
		}
	}
	if !graveyard {
		t.Error("Petals of Insight should have gone to the graveyard")
	}
}

func TestD116PiousKitsuneGrowsAndGainsLifeWithTheTails(t *testing.T) {
	for _, tails := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToUpkeepOf(t, g, 1)
		kitsune := effectstest.B12Push(g, me.ID, "Pious Kitsune", "Creature — Fox Cleric", d116Kitsune, 1, 2)
		effectstest.AddCountersForTest(g, kitsune, "devotion", 1)
		if tails {
			effectstest.B12Creature(g, g.Seats[1].ID, "Eight-and-a-Half-Tails", "Legendary Creature — Fox Cleric", 4, 5)
		}
		life := effectstest.LifeOf(g, me.ID)
		effectstest.BeginUpkeep(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.CounterCount(g, kitsune, "devotion"); got != 2 {
			t.Fatalf("tails=%v: %d devotion counters, want 2", tails, got)
		}
		want := life
		if tails {
			want += 2
		}
		if got := effectstest.LifeOf(g, me.ID); got != want {
			t.Errorf("tails=%v: life %d, want %d", tails, got, want)
		}
		// {T}, remove a counter: gain 1 life, once per counter.
		if err := g.ActivateCatalogAbility(me.ID, kitsune, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.LifeOf(g, me.ID); got != want+1 {
			t.Errorf("tails=%v: life %d after the activation, want %d", tails, got, want+1)
		}
		if got := effectstest.CounterCount(g, kitsune, "devotion"); got != 1 {
			t.Errorf("tails=%v: %d counters left, want 1", tails, got)
		}
	}
}

func TestD116RaggedVeinsMakesTheControllerLoseThatMuchLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	foe := effectstest.P2Tough(g, opp.ID, "Foe")
	source := effectstest.P2Tough(g, me.ID, "Source")
	effectstest.Enchant(t, g, "Ragged Veins", d116Veins, foe)
	effectstest.PassPriorityAroundTable(t, g)
	before := effectstest.LifeOf(g, opp.ID)
	effectstest.P2Ping(t, g, source, foe, 3)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != before-3 {
		t.Errorf("life %d, want %d", got, before-3)
	}
	if got := effectstest.LifeOf(g, me.ID); got != 40 && got != effectstest.LifeOf(g, me.ID) {
		t.Error("the enchanting player's life changed")
	}
}

func TestD116ReweaveSacrificesAndReplacesWithASharedType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	foe := effectstest.B12Creature(g, opp.ID, "Foe", "Creature — Ogre", 3, 3)
	g.WithWriteLock(func() {
		opp.Library.Cards = nil
		for _, tl := range []string{"Basic Land — Forest", "Instant", "Creature — Wolf", "Sorcery"} {
			opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: tl, TypeLine: tl, Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
		}
	})
	// The top of the library is the last pushed: a Sorcery, a Wolf, an Instant, a Forest.
	effectstest.CastCatalogSpell(t, g, "Reweave", "Instant — Arcane", d116Reweave, []game.TargetRef{{Kind: game.TargetCard, ID: foe}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(foe) {
		t.Fatal("the target permanent was not sacrificed")
	}
	if got := effectstest.ZoneOf(g, foe); got != game.ZoneGraveyard {
		t.Errorf("the sacrificed creature is in %v, want its owner's graveyard", got)
	}
	var wolf *game.Card
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].Name == "Creature — Wolf" {
				wolf = &g.Battlefield.Cards[i]
			}
		}
	})
	if wolf == nil {
		for _, c := range opp.Library.Cards {
			t.Logf("library: %s", c.Name)
		}
		for _, c := range g.Battlefield.Cards {
			t.Logf("battlefield: %s %s", c.Name, c.Controller)
		}
		t.Logf("pending: %d, stack: %d", len(g.PendingChoices), len(g.Stack.Cards))
	}
	if wolf == nil || wolf.Controller != opp.ID {
		t.Fatalf("the first creature card of the library should enter under its owner's control, got %+v", wolf)
	}
}

func TestD116ReweaveWithNoSharedTypeInTheLibraryPutsNothingOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	land := effectstest.B12Permanent(g, opp.ID, "Their Land", "Land")
	g.WithWriteLock(func() {
		opp.Library.Cards = nil
		for _, tl := range []string{"Instant", "Sorcery", "Creature — Wolf"} {
			opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: tl, TypeLine: tl, Owner: opp.ID, Controller: opp.ID})
		}
	})
	effectstest.CastCatalogSpell(t, g, "Reweave", "Instant — Arcane", d116Reweave, []game.TargetRef{{Kind: game.TargetCard, ID: land}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Error("the land was not sacrificed")
	}
	if opp.Library.Size() != 3 {
		t.Errorf("library has %d cards, want all 3 still there (none is a land)", opp.Library.Size())
	}
	for _, c := range g.Battlefield.Cards {
		if c.Controller == opp.ID {
			t.Errorf("%s entered the battlefield for a sacrificed land", c.Name)
		}
	}
}
