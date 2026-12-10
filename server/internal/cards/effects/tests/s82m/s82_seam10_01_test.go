package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam10_01_test.go — S82 GAP10 seam S10-01 and batch j002 (#6479):
// characteristics that hold in every zone. Each test plays the real catalog
// entry.

const (
	s1001Valko  = "d1dbf5f2-4925-45df-a822-fdb1afd841d3"
	s1001Cygnet = "8562a27c-f858-460c-a57e-2a45edb668b3"
	s1001Bear   = "9a422c31-817d-4a86-b54b-720de3a4c50d"
	s1001Fav    = "d0908840-684a-40fe-a066-88f0f97d010c"
	s1001Dragon = "68a71222-aa93-465f-8f8c-73a241c88ba5"
	s1001Enolc  = "d4b9e533-a46a-4d07-acf0-b018153e2d12"
	s1001Cmdr   = "00000000-0000-4000-8000-00000000e001"
)

func s1001Find(g *game.Game, id uuid.UUID) game.Card {
	var out game.Card
	g.ReadSnapshot(func() {
		if c, ok := g.LookupCardForEffect(id); ok {
			out = c
		}
	})
	return out
}

// --- Valko Indorian, Researcher --------------------------------------------

// Artifacts and enchantments its controller owns become both types in the
// hand, the library, the graveyard and on the battlefield; an opponent's and
// a creature card are untouched. Without Valko they are their printed selves.
func TestS1001ValkoMakesYourArtifactsAndEnchantmentsBothTypesEverywhere(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	relic := effectstest.HandCard(me, "Relic", "Artifact")
	aura := uuid.New()
	grave := uuid.New()
	bear := effectstest.HandCard(me, "Bear", "Creature — Bear")
	theirs := effectstest.HandCard(opp, "Their Relic", "Artifact")
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: aura, Name: "Aura", TypeLine: "Enchantment — Aura", Owner: me.ID, Controller: me.ID})
		me.Graveyard.PushTop(game.Card{InstanceID: grave, Name: "Old Relic", TypeLine: "Artifact", Owner: me.ID, Controller: me.ID})
	})
	onBoard := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Board Relic", TypeLine: "Artifact", Owner: me.ID, Controller: me.ID})
	if s1001Find(g, relic).IsEnchantment() {
		t.Fatal("an artifact is an enchantment before Valko")
	}
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Valko Indorian, Researcher", "Legendary Creature — Human Wizard", s1001Valko, false)
	g.RunStateChecksForTest()
	for _, id := range []uuid.UUID{relic, aura, grave, onBoard} {
		c := s1001Find(g, id)
		if !c.IsArtifact() || !c.IsEnchantment() {
			t.Errorf("%s is not both an artifact and an enchantment", c.Name)
		}
	}
	if c := s1001Find(g, bear); c.IsArtifact() || c.IsEnchantment() {
		t.Error("a creature card became an artifact or an enchantment")
	}
	if c := s1001Find(g, theirs); c.IsEnchantment() {
		t.Error("an opponent's artifact became an enchantment")
	}
}

// "Whenever you cast an artifact or enchantment spell, put a +1/+1 counter
// on Valko Indorian." A creature spell does not count.
func TestS1001ValkoGrowsWhenYouCastAnArtifactOrEnchantment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	valko := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Valko Indorian, Researcher", "Legendary Creature — Human Wizard", s1001Valko, false)
	effectstest.CastFromHandForTest(t, g, me, "Bauble", "Artifact", "{0}", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := s1001Find(g, valko).Counters[game.CounterPlusOne]; got != 1 {
		t.Fatalf("Valko has %d +1/+1 counters after an artifact spell, want 1", got)
	}
	effectstest.CastFromHandForTest(t, g, me, "Zero Bear", "Creature — Bear", "{0}", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := s1001Find(g, valko).Counters[game.CounterPlusOne]; got != 1 {
		t.Fatalf("Valko has %d +1/+1 counters after a creature spell, want still 1", got)
	}
}

// --- Awestruck Cygnet --------------------------------------------------------

func s1001CygnetCard(owner uuid.UUID) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: "Awestruck Cygnet", TypeLine: "Creature — Bird Scout", ManaCost: "{W}",
		Power: 2, Toughness: 1, PrintedPTKnown: true, OracleID: s1001Cygnet, Owner: owner, Controller: owner}
}

func s1001Intensify(g *game.Game, n int, ids ...uuid.UUID) {
	g.WithWriteLock(func() { g.IntensifyForEffect("test", n, ids...) })
}

// In a hand the card is Awestruck Cygnet until its intensity is 3, then
// Radiant Swan, a 4/4 with flying and vigilance, by name too.
func TestS1001CygnetIsRadiantSwanInHandAtIntensityThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	c := s1001CygnetCard(me.ID)
	g.WithWriteLock(func() { me.Hand.PushTop(c) })
	s1001Intensify(g, 2, c.InstanceID)
	got := s1001Find(g, c.InstanceID)
	if eff := got.Effective(); eff.Name != "Awestruck Cygnet" || eff.Power != 2 || game.HasKeyword(&got, "flying") {
		t.Fatalf("at intensity 2: %q %d/%d flying=%v", eff.Name, eff.Power, eff.Toughness, game.HasKeyword(&got, "flying"))
	}
	s1001Intensify(g, 1, c.InstanceID)
	got = s1001Find(g, c.InstanceID)
	eff := got.Effective()
	if eff.Name != "Radiant Swan" || eff.Power != 4 || eff.Toughness != 4 {
		t.Fatalf("at intensity 3: %q %d/%d, want Radiant Swan 4/4", eff.Name, eff.Power, eff.Toughness)
	}
	if !game.HasKeyword(&got, "flying") || !game.HasKeyword(&got, "vigilance") {
		t.Fatal("Radiant Swan in hand lacks flying or vigilance")
	}
	if !game.HasName(got, "Radiant Swan") || game.HasName(got, "Awestruck Cygnet") {
		t.Fatalf("names %v, want only Radiant Swan", game.NamesOf(got))
	}
	// A card that has perpetually lost its abilities has no such ability.
	g.WithWriteLock(func() {
		_ = g.PerpetuallyModifyForEffect(c.InstanceID, "test", game.Mod{Kind: game.ModLoseAllAbilities})
	})
	if n := s1001Find(g, c.InstanceID).Effective().Name; n != "Awestruck Cygnet" {
		t.Fatalf("after losing all abilities the card is %q", n)
	}
}

// On the battlefield the same sentence is the card's statics on itself.
func TestS1001CygnetIsRadiantSwanOnTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.EnterCard(t, g, me.ID, s1001CygnetCard(me.ID))
	s1001Intensify(g, 3, id)
	g.RunStateChecksForTest()
	got := s1001Find(g, id)
	eff := got.Effective()
	if eff.Name != "Radiant Swan" || eff.Power != 4 || eff.Toughness != 4 || !game.HasKeyword(&got, "vigilance") {
		t.Fatalf("permanent at intensity 3: %q %d/%d vigilance=%v", eff.Name, eff.Power, eff.Toughness, game.HasKeyword(&got, "vigilance"))
	}
}

// Another flier entering intensifies every card you own named Awestruck
// Cygnet, in every zone; a Radiant Swan in hand is not named so and stays.
// Once the permanent is Radiant Swan itself, the trigger does nothing.
func TestS1001CygnetIntensifiesCardsYouOwnNamedAwestruckCygnet(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	inHand := s1001CygnetCard(me.ID)
	swan := s1001CygnetCard(me.ID)
	g.WithWriteLock(func() {
		me.Hand.PushTop(inHand)
		me.Hand.PushTop(swan)
	})
	s1001Intensify(g, 3, swan.InstanceID)
	onBoard := effectstest.EnterCard(t, g, me.ID, s1001CygnetCard(me.ID))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Bird", TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Keywords: []string{"flying"}})
	effectstest.PassPriorityAroundTable(t, g)
	g.ReadSnapshot(func() {
		if n := g.IntensityForEffect(onBoard); n != 1 {
			t.Errorf("the permanent's intensity %d, want 1", n)
		}
		if n := g.IntensityForEffect(inHand.InstanceID); n != 1 {
			t.Errorf("the Cygnet in hand's intensity %d, want 1", n)
		}
		if n := g.IntensityForEffect(swan.InstanceID); n != 3 {
			t.Errorf("Radiant Swan in hand's intensity %d, want still 3", n)
		}
	})
	s1001Intensify(g, 2, onBoard)
	g.RunStateChecksForTest()
	effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Bird", TypeLine: "Creature — Bird", Power: 1, Toughness: 1, Keywords: []string{"flying"}})
	effectstest.PassPriorityAroundTable(t, g)
	g.ReadSnapshot(func() {
		if n := g.IntensityForEffect(inHand.InstanceID); n != 1 {
			t.Errorf("a Radiant Swan permanent's trigger intensified the hand to %d", n)
		}
	})
}

// --- deck-choice characteristics (Built Bear, Your Favorite Missing
// Character, The Faction Dragon) -------------------------------------------

// Every bundle a deck choice grants is a catalog bundle.
func TestS1001DeckChoiceGrantsResolve(t *testing.T) {
	for _, k := range []string{
		deck.BuiltBearWardGrant, deck.BuiltBearManaGrant, deck.BuiltBearDrawGrant,
		deck.FavoriteCharacterCounterGrant, deck.FavoriteCharacterSurveilGrant,
		deck.FavoriteCharacterEquipGrant, deck.FavoriteCharacterDamageGrant,
	} {
		if game.CatalogLookup(game.GrantKey(k)) == nil {
			t.Errorf("grant %q does not resolve", k)
		}
	}
}

// s1001Seat seats one deck row through the deck pipeline (ParseText,
// Resolve, ToGameCards) against a one-card index.
func s1001Seat(t *testing.T, c cards.Card, row string) game.Card {
	t.Helper()
	idx := cards.NewIndex()
	idx.Put(c)
	entries, err := deck.ParseText(row)
	if err != nil {
		t.Fatal(err)
	}
	list, err := deck.Resolve(idx, "", entries)
	if err != nil {
		t.Fatal(err)
	}
	for _, gc := range list.ToGameCards() {
		if gc.OracleID == c.OracleID.String() {
			return gc
		}
	}
	t.Fatalf("%s was not seated", c.Name)
	return game.Card{}
}

func s1001Printed(t *testing.T, oracle string) cards.Card {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Fatalf("%s is not registered", oracle)
	}
	return cards.Card{OracleID: uuid.MustParse(oracle), ID: uuid.New(), Name: spec.Name}
}

// A Built Bear circled for deathtouch, mana and the enters draw is seated as
// a {4}{G} (7 points) 2/2 with deathtouch: it draws as it enters and taps for
// any colour.
func TestS1001BuiltBearPlaysItsCircles(t *testing.T) {
	c := s1001Printed(t, s1001Bear)
	c.TypeLine, c.ManaCost, c.Power, c.Toughness, c.Colors = "Creature — Bear", "{1}{G}", "2", "2", []string{"G"}
	c.OracleText = "Legacy (During deckbuilding, circle any number of the following. You can spend 1 point for free. For every 2 points spent beyond that, increase this card's mana cost by {1}.)"
	seated := s1001Seat(t, c, "1 Built Bear {choice: deathtouch, mana, draw}\n")
	if seated.ManaCost != "{4}{G}" {
		t.Fatalf("seated mana cost %s, want {4}{G}", seated.ManaCost)
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	hand := effectstest.HandSize(me)
	seated.Name = "Built Bear"
	id := effectstest.EnterCard(t, g, me.ID, seated)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.HandSize(me); got != hand+1 {
		t.Fatalf("hand %d after it entered, want %d (the enters draw)", got, hand+1)
	}
	got := s1001Find(g, id)
	if !game.HasKeyword(&got, "deathtouch") || game.HasKeyword(&got, "flash") {
		t.Fatal("keywords are not the circled ones")
	}
	rows := game.ManaAbilitiesForCard(got)
	if len(rows) != 1 || rows[0].Produced != "{W|U|B|R|G}" {
		t.Fatalf("mana abilities %+v, want one of any colour", rows)
	}
	// An uncircled bear has none of it.
	plain := s1001Seat(t, c, "1 Built Bear\n")
	plain.Name = "Built Bear"
	pid := effectstest.EnterCard(t, g, me.ID, plain)
	if rows := game.ManaAbilitiesForCard(s1001Find(g, pid)); len(rows) != 0 {
		t.Fatalf("an uncircled bear has mana abilities %+v", rows)
	}
}

// Your Favorite Missing Character with "damage": a {3} Elf with its owner's
// name, white and blue, pinging each opponent on a noncreature spell.
func TestS1001FavoriteCharacterIsWhatItsOwnerChose(t *testing.T) {
	c := s1001Printed(t, s1001Fav)
	c.TypeLine, c.ManaCost, c.Power, c.Toughness = "Legendary Creature", "{3}", "2", "2"
	c.OracleText = "During deckbuilding, choose any two colors, up to three creature types, a new name, and one of the following abilities for this card to have."
	seated := s1001Seat(t, c, "1 Your Favorite Missing Character {choice: W, U, Elf, name=Sir Fluffington, damage}\n")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.EnterCard(t, g, me.ID, seated)
	effectstest.PassPriorityAroundTable(t, g)
	got := s1001Find(g, id)
	if eff := got.Effective(); eff.Name != "Sir Fluffington" || !got.HasSubtype("Elf") || !got.HasColor("W") || !got.HasColor("U") {
		t.Fatalf("on the battlefield: %q %v %v", eff.Name, eff.Subtypes, eff.Colors)
	}
	var opp *game.Player
	for _, p := range g.Seats {
		if p.ID != me.ID {
			opp = p
			break
		}
	}
	life := effectstest.LifeOf(g, opp.ID)
	effectstest.CastFromHandForTest(t, g, me, "Trinket", "Artifact", "{0}", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != life-1 {
		t.Fatalf("opponent at %d after a noncreature spell, want %d", got, life-1)
	}
}

// The Faction Dragon with Abzan: Abzan-watermarked creatures you control get
// +1/+1 and your Abzan-watermarked spells cost {1} less; an Izzet one does
// not, and neither does the dragon itself.
func TestS1001FactionDragonFavoursItsFaction(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	dragon := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "The Faction Dragon",
		TypeLine: "Legendary Creature — Dragon", ManaCost: "{W}{B}{G}", Power: 4, Toughness: 3, OracleID: s1001Dragon,
		DeckChoices: []string{"Abzan"}, Owner: me.ID, Controller: me.ID})
	abzan := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Abzan Bear", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Printed: &game.PrintedFacts{Watermark: "abzan"}, Owner: me.ID, Controller: me.ID})
	izzet := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Izzet Bear", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Printed: &game.PrintedFacts{Watermark: "izzet"}, Owner: me.ID, Controller: me.ID})
	g.RunStateChecksForTest()
	if p := s1001Find(g, abzan).Effective().Power; p != 3 {
		t.Errorf("Abzan creature power %d, want 3", p)
	}
	if p := s1001Find(g, izzet).Effective().Power; p != 2 {
		t.Errorf("Izzet creature power %d, want 2", p)
	}
	if p := s1001Find(g, dragon).Effective().Power; p != 4 {
		t.Errorf("the dragon pumped itself to %d", p)
	}
	cast := func(watermark string) error {
		id := uuid.New()
		g.WithWriteLock(func() {
			me.Hand.PushTop(game.Card{InstanceID: id, Name: "Faction Spell", TypeLine: "Sorcery", ManaCost: "{1}{G}",
				Printed: &game.PrintedFacts{Watermark: watermark}, Owner: me.ID, Controller: me.ID})
		})
		me.ManaPool.AddMana(game.ManaToken{Color: "G"})
		return g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true})
	}
	if err := cast("abzan"); err != nil {
		t.Fatalf("an Abzan spell did not cost {1} less: %v", err)
	}
	if err := cast("izzet"); err == nil {
		t.Fatal("an Izzet spell cost {1} less")
	}
}

// The seated Faction Dragon's mana cost is the faction's in every zone, and
// so are its colours.
func TestS1001FactionDragonSeatsTheFactionsCost(t *testing.T) {
	c := s1001Printed(t, s1001Dragon)
	c.TypeLine, c.Power, c.Toughness = "Legendary Creature — Dragon", "4", "3"
	c.OracleText = "Flying\nIf The Faction Dragon is your commander, choose a faction during deck building. This card's mana cost is that faction's mana symbols."
	seated := s1001Seat(t, c, "Commander\n1 The Faction Dragon {choice: Temur}\n")
	if seated.ManaCost != "{U}{R}{G}" || !slices.Equal(seated.Colors, []string{"U", "R", "G"}) || !seated.IsCommander {
		t.Fatalf("seated %s %v commander=%v", seated.ManaCost, seated.Colors, seated.IsCommander)
	}
}

// --- Enolc, Perfect Clone ----------------------------------------------------

func s1001EnolcGame(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	s803Install(t, s803Card(s1001Cmdr, "Commander Bear", "Legendary Creature — Bear", "{1}{G}", 3, 3))
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		me.Command.PushTop(game.Card{InstanceID: uuid.New(), Name: "Commander Bear", TypeLine: "Legendary Creature — Bear",
			ManaCost: "{1}{G}", Power: 3, Toughness: 3, OracleID: s1001Cmdr, IsCommander: true, Owner: me.ID, Controller: me.ID})
	})
	effectstest.AdvanceToMain(t, g)
	return g, me
}

func s1001EnolcInHand(g *game.Game, p *game.Player, commander bool) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Hand.PushTop(game.Card{InstanceID: id, Name: "Enolc, Perfect Clone", TypeLine: "Legendary Creature — Shapeshifter",
			OracleID: s1001Enolc, IsCommander: commander, Owner: p.ID, Controller: p.ID})
	})
	return id
}

// In the 99 Enolc is cast as a copy of one of its owner's commanders: the
// prompt offers their names only, it costs the commander's cost, and it
// resolves as that commander.
func TestS1001EnolcIsCastAsACopyOfYourCommander(t *testing.T) {
	g, me := s1001EnolcGame(t)
	enolc := s1001EnolcInHand(g, me, false)
	if err := g.PerformSpecialAction(me.ID, enolc, game.SpecialActionCastAsChosen, game.SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	if vocab := s825Choose(t, g, me.ID, "Commander Bear"); !slices.Equal(vocab, []string{"Commander Bear"}) {
		t.Fatalf("offered %v, want only the commander", vocab)
	}
	effectstest.B06AddMana(me, "G", "C")
	if err := g.CastSpell(me.ID, enolc, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast as the commander: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, zone := s825Where(g, enolc); zone != game.ZoneBattlefield || c.Name != "Commander Bear" || c.Power != 3 || c.IsCommander {
		t.Fatalf("resolved as %q %d/%d in %s (commander %v)", c.Name, c.Power, c.Toughness, zone, c.IsCommander)
	}
}

// A commander Enolc has no such permission, and the permission is Enolc's
// own: another card is not reached by an Enolc on the battlefield.
func TestS1001EnolcPermissionIsItsOwnAndNotACommanders(t *testing.T) {
	g, me := s1001EnolcGame(t)
	cmdEnolc := s1001EnolcInHand(g, me, true)
	if err := g.PerformSpecialAction(me.ID, cmdEnolc, game.SpecialActionCastAsChosen, game.SpecialActionParams{}); err == nil {
		t.Error("a commander Enolc was declared as a copy of a commander")
	}
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Enolc, Perfect Clone", "Legendary Creature — Shapeshifter", s1001Enolc, false)
	bear := s825Hand(g, me, "Some Bear", "Creature — Bear", "{1}{G}", "G")
	if err := g.PerformSpecialAction(me.ID, bear, game.SpecialActionCastAsChosen, game.SpecialActionParams{}); err == nil {
		t.Error("Enolc's permission reached another card")
	}
}
