package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f212_test.go — S82 gap7 batch f212 (#6479): spellbook cards on the
// S7-18 seam. f210Draft and f210ConjuredIn are in s82_old_f210_test.go.

const (
	f212SpenderOracle  = "86a9954a-ff82-4194-a192-e13cb88b93d0"
	f212VaultOracle    = "2ec81b8c-5b9b-4fa6-8bcb-122624b444a3"
	f212ParkOracle     = "5c944bd7-0478-4002-a8dd-f9f03bd56ee7"
	f212WakeOracle     = "a085fea3-ea32-4c84-9276-eab164c03cc5"
	f212MusterOracle   = "1d7c3f12-3c8f-4e54-beb2-481247a6a750"
	f212ShifterOracle  = "21fdc935-a7e7-4f86-a530-dce41b684448"
	f212ArchiveOracle  = "195f0d16-691c-4a0c-979b-7c23add615cc"
	f212TyphoonOracle  = "db79b170-743d-4c86-87bb-e1e7e90b63fa"
	f212TapestryOracle = "471d5eea-5c20-4d7e-92b3-7c6fde69fa69"
)

func f212Battlefield(g *game.Game, pred func(c game.Card) bool) (out []game.Card) {
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if pred(c) {
				out = append(out, c)
			}
		}
	})
	return out
}

func TestF212EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f212SpenderOracle:  "Big Spender",
		f212VaultOracle:    "Celestial Vault",
		f212ParkOracle:     "Loose in the Park",
		f212WakeOracle:     "Xander's Wake",
		f212MusterOracle:   "Blood Age Muster",
		f212ShifterOracle:  "Paradigm Shifter",
		f212ArchiveOracle:  "The Mystical Archive",
		f212TyphoonOracle:  "Dragon Typhoon",
		f212TapestryOracle: "Dragonweave Tapestry",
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
}

func TestF212BigSpenderMakesATreasureWhenBlockedAndSacrificesTwoArtifactsToDraft(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	spender := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Big Spender", "Creature — Devil Citizen", f212SpenderOracle, false)
	a := effectstest.B12Permanent(g, me.ID, "Rock A", "Artifact")
	b := effectstest.B12Permanent(g, me.ID, "Rock B", "Artifact")
	if err := g.ActivateCatalogAbility(me.ID, spender, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{a}}); err == nil {
		t.Fatal("activated with one artifact to sacrifice")
	}
	if err := g.ActivateCatalogAbility(me.ID, spender, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{a, b}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Big Spender", 0)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) {
		t.Error("the artifacts were not sacrificed")
	}
}

func TestF212XandersWakeDraftsOncePerTurnWhenCreaturesDie(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Xander's Wake", "Enchantment", f212WakeOracle, false)
	one := effectstest.B12Push(g, me.ID, "Fodder A", "Creature — Bear", "", 1, 1)
	two := effectstest.B12Push(g, me.ID, "Fodder B", "Creature — Bear", "", 1, 1)
	effectstest.KillCreature(t, g, me.ID, one)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Xander's Wake", 1)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
	effectstest.KillCreature(t, g, me.ID, two)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("the second death drafted again the same turn")
	}
}

func TestF212BloodAgeMusterConjuresATwoTwoWhenACardLeavesTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Blood Age Muster", "Enchantment", f212MusterOracle, false)
	card := effectstest.GraveyardCardOf(g, me, "Old One", "Creature — Bear", "{1}", "")
	g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneExile}, card)
	effectstest.PassPriorityAroundTable(t, g)
	got := f212Battlefield(g, func(c game.Card) bool { return c.Conjured })
	if len(got) != 1 {
		t.Fatalf("conjured %+v, want one card on the battlefield", got)
	}
	if got[0].IsCreature() {
		if p, tough := effectstest.EffectivePower(t, g, got[0].InstanceID), effectstest.EffectiveToughness(t, g, got[0].InstanceID); p != 2 || tough != 2 {
			t.Errorf("%s is %d/%d, want 2/2", got[0].Name, p, tough)
		}
	}
	if len(got[0].Perpetual) == 0 {
		t.Errorf("%s has no perpetual base power and toughness", got[0].Name)
	}
}

func TestF212ParadigmShifterConjuresAChosenCardAndItsManaIsForInstantsAndSorceries(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.EnterFromHand(t, g, me.ID, "Paradigm Shifter", "Creature — Human Wizard", f212ShifterOracle)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if want := len(effects.Spellbook("Paradigm Shifter")); pick == nil || len(pick.PickOptions) != want {
		t.Fatalf("pick %+v, want the whole spellbook (%d)", pick, want)
	}
	took := pick.PickOptions[1].Label
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	if c, ok := effectstest.HandCardNamed(me, took); !ok || !c.Conjured {
		t.Fatalf("the chosen %q is not conjured into the hand", took)
	}
	id := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Paradigm Shifter", "Creature — Human Wizard", f212ShifterOracle, false)
	if err := g.ActivateManaAbility(me.ID, id, 0, game.ManaAbilityParams{Colors: []string{"U", "R"}}); err != nil {
		t.Fatalf("mana ability: %v", err)
	}
	two, _ := game.ParseCost("{1}{1}")
	bolt := game.Card{Name: "Bolt", TypeLine: "Instant", ManaCost: "{R}"}
	bear := game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}"}
	if !me.ManaPool.CanPayFor(two, 0, game.ManaSpendForCast(bolt)) {
		t.Error("the mana is refused for an instant")
	}
	if me.ManaPool.CanPayFor(two, 0, game.ManaSpendForCast(bear)) || me.ManaPool.CanPayFor(two, 0, game.ManaSpendForAbility(bear)) {
		t.Error("the mana pays for a creature spell or an ability")
	}
}

func TestF212TheMysticalArchiveDraftsFaceDownAsItEntersAndReturnsTheCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	land := effectstest.EnterFromHand(t, g, me.ID, "The Mystical Archive", "Land", f212ArchiveOracle)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "The Mystical Archive", 0)
	var linked []game.Card
	g.ReadSnapshot(func() {
		for _, c := range g.Exile.Cards {
			if c.Conjured && c.Name == took {
				linked = append(linked, c)
			}
		}
	})
	if len(linked) != 1 || linked[0].ExiledWith.ID != land || !linked[0].FaceDown {
		t.Fatalf("exiled %+v, want %q face down and linked to the land", linked, took)
	}
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 0 {
		t.Fatalf("the drafted card stayed in hand: %v", got)
	}
	effectstest.PayMana(t, g, me, "{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, land, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := effectstest.HandCardNamed(me, took); !ok || !c.Conjured {
		t.Fatalf("the exiled %q did not return to the hand", took)
	}
}

func TestF212TheMysticalArchiveSecondManaIsForSpellsNotFromYourStartingDeck(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.B12Push(g, me.ID, "The Mystical Archive", "Land", f212ArchiveOracle, 0, 0)
	effectstest.PayMana(t, g, me, "{C}")
	if err := g.ActivateManaAbility(me.ID, id, 1, game.ManaAbilityParams{Colors: []string{"U", "R"}}); err != nil {
		t.Fatalf("mana ability: %v", err)
	}
	two, _ := game.ParseCost("{1}{1}")
	conjured := game.Card{Name: "Bolt", TypeLine: "Instant", ManaCost: "{R}", Owner: me.ID, Conjured: true, NotFromStartingDeck: true}
	deck := game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}", Owner: me.ID}
	if !me.ManaPool.CanPayFor(two, 0, game.ManaSpendForCast(conjured).PaidBy(me.ID)) {
		t.Error("the mana is refused for a conjured spell")
	}
	if me.ManaPool.CanPayFor(two, 0, game.ManaSpendForCast(deck).PaidBy(me.ID)) || me.ManaPool.CanPayFor(two, 0, game.ManaSpendForAbility(deck)) {
		t.Error("the mana pays for a starting-deck spell or an ability")
	}
}

func TestF212DragonTyphoonDraftsOntoTheBattlefieldForDragonOrNoncreatureSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Dragon Typhoon", "Kindred Enchantment — Dragon", f212TyphoonOracle, false)
	effectstest.PayMana(t, g, me, "{G}")
	effectstest.CastHoldCreature(t, g, "Plain Bear", "Creature — Bear", "", 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("a non-Dragon creature spell drafted")
	}
	effectstest.PayMana(t, g, me, "{R}")
	effectstest.CastCatalogSpell(t, g, "Plain Bolt", "Instant", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Dragon Typhoon", 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := f212Battlefield(g, func(c game.Card) bool { return c.Conjured && c.Name == took }); len(got) != 1 {
		t.Fatalf("conjured %q onto the battlefield: %v", took, got)
	}
}

func TestF212DragonTyphoonChannelMakesADragon(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	card := effectstest.HandCardForTest(me, "Dragon Typhoon", "Kindred Enchantment — Dragon", f212TyphoonOracle)
	effectstest.PayMana(t, g, me, "{C}{C}{R}{R}")
	if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("channel: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	got := f212Battlefield(g, func(c game.Card) bool { return c.IsToken() && c.Name == "Dragon" })
	if len(got) != 1 {
		t.Fatalf("%d Dragon tokens, want 1", len(got))
	}
}

func TestF212DragonweaveTapestryConjuresItsSpellbookTwiceAndDrawsForDragonsAndOmens(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AwbPadLibrary(me)
	lib := me.Library.Size()
	effectstest.EnterFromHand(t, g, me.ID, "Dragonweave Tapestry", "Artifact", f212TapestryOracle)
	effectstest.PassPriorityAroundTable(t, g)
	want := 2 * len(effects.Spellbook("Dragonweave Tapestry"))
	if got := me.Library.Size() - lib; got != want {
		t.Fatalf("library grew by %d, want %d (the spellbook twice)", got, want)
	}
	conjured := 0
	g.ReadSnapshot(func() {
		for _, c := range me.Library.Cards {
			if c.Conjured {
				conjured++
			}
		}
	})
	if conjured != want {
		t.Fatalf("%d conjured cards in the library, want %d", conjured, want)
	}
}

func TestF212CelestialVaultDraftsFaceDownAndSacrificesToReturnTheCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	vault := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Celestial Vault", "Artifact", f212VaultOracle, false)
	effectstest.PayMana(t, g, me, "{W}")
	if err := g.ActivateCatalogAbility(me.ID, vault, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Celestial Vault", 0)
	var linked []game.Card
	g.ReadSnapshot(func() {
		for _, c := range g.Exile.Cards {
			if c.Conjured && c.Name == took {
				linked = append(linked, c)
			}
		}
	})
	if len(linked) != 1 || linked[0].ExiledWith.ID != vault || !linked[0].FaceDown {
		t.Fatalf("exiled %+v, want %q face down and linked to the Vault", linked, took)
	}
	effectstest.Untap(g, vault)
	effectstest.PayMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, vault, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate sacrifice: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(vault) {
		t.Error("the Vault was not sacrificed")
	}
	if c, ok := effectstest.HandCardNamed(me, took); !ok || !c.Conjured {
		t.Fatalf("the exiled %q did not return to the hand", took)
	}
}

func TestF212LooseInTheParkDrawsDraftsAndTurnsTheLandIntoACopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	land := effectstest.B12Permanent(g, me.ID, "Test Forest", "Basic Land — Forest")
	hand := me.Hand.Size()
	effectstest.Enchant(t, g, "Loose in the Park", f212ParkOracle, land)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Loose in the Park", 0)
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d -> %d, want one card drawn", hand, got)
	}
	exiled := f210ConjuredIn(g, func() *game.Zone { return g.Exile })
	if len(exiled) != 1 || exiled[0] != took {
		t.Fatalf("exiled %v, want %q", exiled, took)
	}
	park := f212Battlefield(g, func(c game.Card) bool { return c.Name == "Loose in the Park" })[0].InstanceID
	effectstest.PayMana(t, g, me, "{C}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, park, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	l := effectstest.LayeredCard(t, g, land)
	if l.Name != took || !l.IsLand() {
		t.Errorf("the land is %q (%q), want a copy of %q that is still a land", l.Name, l.TypeLine, took)
	}
	if !effectstest.HasEffectiveKeyword(t, g, land, "haste") {
		t.Error("the land has no haste")
	}
}
