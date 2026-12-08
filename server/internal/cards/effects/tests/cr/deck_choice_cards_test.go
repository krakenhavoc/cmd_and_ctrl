package testscr

import (
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 seam S9-07 (#6479): cards that read the choice their owner made for
// them while building the deck (game.Card.DeckChoices).

const (
	crypticSpiresOracle      = "6d6a25fb-0432-4c7d-b0e6-e787ddc71218"
	unknownEventShoresOracle = "625b6f34-50d5-4195-96a2-2b03ecfa534f"
)

// deckChoiceLand puts a land card with a deck choice in seat 0's hand,
// plays it, and returns its ID.
func deckChoiceLand(t *testing.T, g *game.Game, name, oracle string, choice ...string) uuid.UUID {
	t.Helper()
	effectstest.AangAdvanceToMain(t, g, 0)
	p := g.Seats[0]
	id := uuid.New()
	p.Hand.PushTop(game.Card{
		InstanceID: id, Name: name, TypeLine: "Land", OracleID: oracle,
		Owner: p.ID, Controller: p.ID, DeckChoices: choice,
	})
	if err := g.CastSpell(p.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("play %s: %v", name, err)
	}
	return id
}

// Cryptic Spires enters tapped and taps for either circled colour, as one
// two-option pick; an uncircled colour is refused.
func TestCrypticSpiresTapsForEitherCircledColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	spires := deckChoiceLand(t, g, "Cryptic Spires", crypticSpiresOracle, "U", "R")
	if !effectstest.B13Tapped(t, g, spires) {
		t.Error("Cryptic Spires entered untapped")
	}
	effectstest.Untap(g, spires)
	if err := g.ActivateManaAbility(me.ID, spires, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	pick := effectstest.PendingOfKind(g, game.PendingChoiceMana)
	if pick == nil || !reflect.DeepEqual(pick.ColorOptions, []string{"U", "R"}) {
		t.Fatalf("mana pick = %+v, want {U} or {R}", pick)
	}
	if err := g.ResolveManaChoice(pick.ID, me.ID, "G"); err == nil {
		t.Error("an uncircled colour was accepted")
	}
	if err := g.ResolveManaChoice(pick.ID, me.ID, "R"); err != nil {
		t.Fatalf("ResolveManaChoice: %v", err)
	}
	if got := effectstest.PoolColors(me); !reflect.DeepEqual(got, []string{"R"}) {
		t.Errorf("pool = %v, want [R]", got)
	}
}

// Unknown Event Shores: {T} adds the chosen colour straight into the pool;
// {1}, {T} adds any colour.
func TestUnknownEventShoresTapsForTheChosenColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	shores := deckChoiceLand(t, g, "Unknown Event Shores", unknownEventShoresOracle, "G")
	if effectstest.B13Tapped(t, g, shores) {
		t.Error("Unknown Event Shores entered tapped")
	}
	if err := g.ActivateManaAbility(me.ID, shores, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility: %v", err)
	}
	if p := effectstest.PendingOfKind(g, game.PendingChoiceMana); p != nil {
		t.Fatalf("a one-colour ability asked %+v", p)
	}
	if got := effectstest.PoolColors(me); !reflect.DeepEqual(got, []string{"G"}) {
		t.Errorf("pool = %v, want [G]", got)
	}

	// The second ability costs {1}: with the {G} in the pool it pays and
	// offers any colour.
	effectstest.Untap(g, shores)
	if err := g.ActivateManaAbility(me.ID, shores, 1, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("ActivateManaAbility {1},{T}: %v", err)
	}
	pick := effectstest.PendingOfKind(g, game.PendingChoiceMana)
	if pick == nil || !reflect.DeepEqual(pick.ColorOptions, game.AllColors) {
		t.Fatalf("mana pick = %+v, want any colour", pick)
	}
	if err := g.ResolveManaChoice(pick.ID, me.ID, "B"); err != nil {
		t.Fatalf("ResolveManaChoice: %v", err)
	}
	if got := effectstest.PoolColors(me); !reflect.DeepEqual(got, []string{"B"}) {
		t.Errorf("pool = %v, want [B] (the {G} paid the {1})", got)
	}
}

// A card no deck named a choice for (a copy, a test card) taps for nothing.
func TestDeckChoiceLandWithNoChoiceAddsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	shores := deckChoiceLand(t, g, "Unknown Event Shores", unknownEventShoresOracle)
	_ = g.ActivateManaAbility(me.ID, shores, 0, game.ManaAbilityParams{})
	if got := effectstest.PoolColors(me); len(got) != 0 {
		t.Errorf("pool = %v, want empty", got)
	}
}

const generationalHistorianOracle = "409fc553-a5e2-44fa-87eb-cd88eded5a75"

// historianOnBattlefield puts The Generational Historian with a chosen
// year (or none) on seat 0's battlefield.
func historianOnBattlefield(g *game.Game, year ...string) uuid.UUID {
	me := g.Seats[0]
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "The Generational Historian", TypeLine: "Legendary Creature — Human Druid",
		OracleID: generationalHistorianOracle, Power: 1, Toughness: 2, Owner: me.ID, Controller: me.ID,
		DeckChoices: year,
	})
}

// releasedSpell puts a creature spell whose printing was released on date
// into p's hand.
func releasedSpell(p *game.Player, cost, date string) uuid.UUID {
	id := uuid.New()
	var printed *game.PrintedFacts
	if date != "" {
		printed = &game.PrintedFacts{ReleasedAt: date}
	}
	p.Hand.PushTop(game.Card{
		InstanceID: id, Name: "Old Bear", TypeLine: "Creature — Bear", ManaCost: cost,
		Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID, Printed: printed,
	})
	return id
}

// A spell released in the chosen year costs {1} less, whoever casts it; one
// released in another year, or a card with no printing, does not.
func TestGenerationalHistorianDiscountsSpellsOfTheChosenYear(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	historianOnBattlefield(g, "2004")

	spell := releasedSpell(me, "{2}{G}", "2004-10-01")
	effectstest.FloatForTest(g, me, "GC")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("a 2004 spell with {1} less, paid with {G}{C}: %v", err)
	}

	other := releasedSpell(me, "{2}{G}", "2005-01-01")
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.FloatForTest(g, me, "GC")
	if err := g.CastSpell(me.ID, other, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a 2005 spell was discounted in a 2004 game")
	}
	noPrint := releasedSpell(me, "{2}{G}", "")
	if err := g.CastSpell(me.ID, noPrint, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a card with no printing was discounted")
	}
}

// In the 1990s the spell also costs {W}{U}{B}{R}{G} less, colours only:
// {1}{U}{U}{R} becomes {U}.
func TestGenerationalHistorianNinetiesReduceColoredMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	historianOnBattlefield(g, "1997")
	spell := releasedSpell(me, "{1}{U}{U}{R}", "1997-06-09")
	effectstest.FloatForTest(g, me, "U")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("{1}{U}{U}{R} less {1} and {W}{U}{B}{R}{G}, paid with {U}: %v", err)
	}
	// The colours-only part takes nothing off generic mana: {4} less {1}
	// is {3}, and {U}{U} does not pay it.
	big := releasedSpell(me, "{4}", "1997-06-09")
	effectstest.FloatForTest(g, me, "UU")
	if err := g.CastSpell(me.ID, big, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("the colour reduction came off generic mana")
	}
}

// A Historian with no year (not the commander) changes nothing.
func TestGenerationalHistorianWithNoYearDiscountsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	historianOnBattlefield(g)
	spell := releasedSpell(me, "{1}{G}", "1997-06-09")
	effectstest.FloatForTest(g, me, "G")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a Historian with no year discounted a spell")
	}
}

const theMysteryBoosterOracle = "a5cd0907-4889-4fe3-b86d-c0d2df4d7674"

// The Mystery Booster's attack trigger looks at fifteen cards and offers
// only a Mystery Booster or playtest printing; declined, all fifteen go to
// the bottom and the sixteenth is on top.
func TestTheMysteryBoosterOffersMysteryBoosterOrPlaytestSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mb := effectstest.B12Push(g, me.ID, "The Mystery Booster", "Legendary Artifact Creature — Booster", theMysteryBoosterOracle, 4, 4)
	g.WithWriteLock(func() { me.Library.Cards = nil })
	cards := []game.Card{
		{Name: "Booster Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Printed: &game.PrintedFacts{SetName: "Mystery Booster 2"}},
		{Name: "Playtest Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Printed: &game.PrintedFacts{SetName: "Unknown Event", PromoTypes: []string{"playtest"}}},
		{Name: "Plain Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2, Printed: &game.PrintedFacts{SetName: "Alpha"}},
		{Name: "Unprinted Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2},
		{Name: "Booster Land", TypeLine: "Land", Printed: &game.PrintedFacts{SetName: "Mystery Booster"}},
	}
	for len(cards) < 15 {
		cards = append(cards, game.Card{Name: "Filler", TypeLine: "Land"})
	}
	cards = append(cards, game.Card{Name: "Sixteenth", TypeLine: "Creature — Bear", ManaCost: "{1}", Printed: &game.PrintedFacts{SetName: "Mystery Booster 2"}})
	lib := effectstest.TrekB48Library(me, cards...)
	effectstest.DeclareAttack(t, g, opp.ID, mb)
	effectstest.PassPriorityAroundTable(t, g)
	offer := effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, lib[0])
	if !effectstest.HasID(offer.DiscardOptions, lib[1]) {
		t.Error("the playtest card was not offered")
	}
	for _, no := range []uuid.UUID{lib[2], lib[3], lib[4], lib[15]} {
		if effectstest.HasID(offer.DiscardOptions, no) {
			t.Errorf("card %s was offered though it is not a Mystery Booster or playtest spell in the top fifteen", no)
		}
	}
	effectstest.DeclineResolutionCast(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(me.Library.Cards); n != 16 || me.Library.Cards[n-1].InstanceID != lib[15] {
		t.Errorf("library not reordered: %d cards, want the sixteenth on top", n)
	}
}

// Accepted, the spell is cast without paying its mana cost.
func TestTheMysteryBoosterCastsTheChosenSpellFree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mb := effectstest.B12Push(g, me.ID, "The Mystery Booster", "Legendary Artifact Creature — Booster", theMysteryBoosterOracle, 4, 4)
	g.WithWriteLock(func() { me.Library.Cards = nil })
	lib := effectstest.TrekB48Library(me,
		game.Card{Name: "Booster Giant", TypeLine: "Creature — Giant", ManaCost: "{5}{G}{G}", Power: 7, Toughness: 7, Printed: &game.PrintedFacts{SetName: "Mystery Booster"}},
		game.Card{Name: "Filler", TypeLine: "Land"},
	)
	effectstest.DeclareAttack(t, g, opp.ID, mb)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, lib[0])
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, lib[0], game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("free cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, lib[0]); !ok {
		t.Error("the Mystery Booster giant was not cast for free")
	}
}

const strixhavenLorwynRoverOracle = "db0c209c-f17e-4897-9989-05e17dbaf261"

func roverOnBattlefield(g *game.Game, choice ...string) uuid.UUID {
	me := g.Seats[0]
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "The Strixhaven-Lorwyn Rover", TypeLine: "Legendary Artifact Creature — Construct",
		OracleID: strixhavenLorwynRoverOracle, Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID,
		DeckChoices: choice,
	})
}

// A creature spell of the chosen type is copied: two Kithkin end on the
// battlefield, one a token.
func TestRoverCopiesACreatureSpellOfTheChosenType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	roverOnBattlefield(g, "Lorehold", "Kithkin")
	kithkin := effectstest.HandCardFull(me, "Kithkin Soldier", "Creature — Kithkin Soldier", "{W}", "", []string{"W"})
	effectstest.FloatForTest(g, me, "W")
	if err := g.CastSpell(me.ID, kithkin, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(effectstest.BattlefieldIDsNamed(g, "Kithkin Soldier")); n != 2 {
		t.Errorf("%d Kithkin Soldiers on the battlefield, want 2 (the spell and its copy)", n)
	}
}

// A spell that matches neither half is not copied: a Kithkin needs the
// type, a white-and-red instant the college, a mono-white instant both
// colours.
func TestRoverMatchesOnlyItsChoice(t *testing.T) {
	rover := game.Card{DeckChoices: []string{"Lorehold", "Kithkin"}}
	for _, tc := range []struct {
		spell game.Card
		want  bool
	}{
		{game.Card{TypeLine: "Instant", Colors: []string{"W", "R"}}, true},
		{game.Card{TypeLine: "Sorcery", Colors: []string{"W", "U", "R"}}, true},
		{game.Card{TypeLine: "Instant", Colors: []string{"W"}}, false},
		{game.Card{TypeLine: "Creature — Elf", Colors: []string{"W", "R"}}, false},
		{game.Card{TypeLine: "Creature — Kithkin", Colors: []string{"G"}}, true},
		{game.Card{TypeLine: "Tribal Instant — Kithkin", Colors: []string{"G"}}, false},
	} {
		if got := effects.RoverSpellMatches(tc.spell, rover); got != tc.want {
			t.Errorf("%s %v: %v, want %v", tc.spell.TypeLine, tc.spell.Colors, got, tc.want)
		}
	}
	if effects.RoverSpellMatches(game.Card{TypeLine: "Creature — Kithkin"}, game.Card{}) {
		t.Error("a Rover with no choice matched")
	}
}

const wondrousArchitectOracle = "dec02f68-8094-4d02-92fa-d3470277a348"

// architectPool is a catalog card pool holding the Architect's six
// artifacts, Chaos Orb included, so the test sees that the draw never
// reaches it.
type architectPool struct{ cards []game.Card }

func (p architectPool) CatalogCardFacts() []game.CatalogCardFacts {
	var out []game.CatalogCardFacts
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p architectPool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func installArchitectPool(t *testing.T) {
	t.Helper()
	var cs []game.Card
	for id, name := range map[string]string{
		"397f53f7-f801-4442-a778-2f26ac246b62": "Dark Sphere",
		"2aa2f96b-5784-4767-b9ea-b8d9222cb1de": "Aladdin's Lamp",
		"39ee576a-0803-4063-9c84-f2b537e4d44c": "Jayemdae Tome",
		"edb455f4-8dc9-4b7c-b25c-cb51b7dfbb41": "Chaos Orb",
		"99d4d99d-cf56-45aa-aa39-a250695612f2": "Time Vault",
		"6ad8011d-3471-4369-9d68-b264cc027487": "Sol Ring",
	} {
		cs = append(cs, game.Card{Name: name, OracleID: id, TypeLine: "Artifact"})
	}
	prev := game.CatalogCardPool
	game.CatalogCardPool = architectPool{cs}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

func architectTokens(g *game.Game, who uuid.UUID) []string {
	var out []string
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Controller == who {
			out = append(out, c.Name)
		}
	}
	return out
}

// Entering makes one token copy of a listed artifact, never Chaos Orb (Q9).
func TestWondrousArchitectEntersMakesARandomArtifactCopy(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 15; i++ {
		installArchitectPool(t)
		g := effectstest.NewCatalogGame(t)
		effectstest.CastCatalogSpell(t, g, "The Wondrous Architect", "Legendary Artifact Creature — Construct", wondrousArchitectOracle, nil)
		effectstest.MonSettle(t, g)
		toks := architectTokens(g, g.Seats[0].ID)
		if len(toks) != 1 {
			t.Fatalf("%d tokens, want 1", len(toks))
		}
		if toks[0] == "Chaos Orb" {
			t.Fatal("Chaos Orb was copied; Q9 leaves it out of the pool")
		}
		seen[toks[0]] = true
	}
	if len(seen) < 2 {
		t.Errorf("the same artifact every time over 15 games: %v", seen)
	}
}

// Attacking makes another.
func TestWondrousArchitectAttacksMakesAnotherCopy(t *testing.T) {
	installArchitectPool(t)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	arch := effectstest.B12Push(g, me.ID, "The Wondrous Architect", "Legendary Artifact Creature — Construct", wondrousArchitectOracle, 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, arch)
	effectstest.PassPriorityAroundTable(t, g)
	if toks := architectTokens(g, me.ID); len(toks) != 1 {
		t.Errorf("tokens after the attack: %v, want one", toks)
	}
}

// Every card this seam built is registered Full with no caveats.
func TestDeckChoiceCardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		crypticSpiresOracle:                    "Cryptic Spires",
		unknownEventShoresOracle:               "Unknown Event Shores",
		generationalHistorianOracle:            "The Generational Historian",
		theMysteryBoosterOracle:                "The Mystery Booster",
		strixhavenLorwynRoverOracle:            "The Strixhaven-Lorwyn Rover",
		wondrousArchitectOracle:                "The Wondrous Architect",
		"b890b2d4-4baa-4be6-996f-5333a4a767c8": "Awoken Nephilim",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

// Awoken Nephilim is seated as the Nephilim it names with Legendary added
// (deck.List.seatedCard): on the battlefield it is legendary, and the
// named card's catalog entry runs its abilities.
func TestAwokenNephilimSeatedAsALegendaryCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	const glintEye = "Glint-Eye Nephilim"
	def, ok := effects.Lookup("d6b6d965-1401-4566-adb3-90b03218af8d")
	if !ok {
		t.Fatalf("%s is not a catalog card", glintEye)
	}
	id := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: glintEye, TypeLine: "Legendary Creature — Nephilim",
		OracleID: def.OracleID, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	c := effectstest.B12Card(t, g, id)
	if !c.HasSupertype("Legendary") {
		t.Error("the seated copy is not legendary")
	}
	if got, ok := effects.Lookup(c.OracleID); !ok || got.Name != glintEye {
		t.Errorf("the seated copy runs %q, want %s's entry", got.Name, glintEye)
	}
}

// An instant that is both the college's colours is copied once; a
// mono-white instant is not copied.
func TestRoverCopiesAnInstantOfBothCollegeColors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		colors []string
		cost   string
		want   int
	}{
		{"Boros Trick", []string{"W", "R"}, "{R}{W}", 1},
		{"White Trick", []string{"W"}, "{W}", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			roverOnBattlefield(g, "Lorehold", "Kithkin")
			spell := effectstest.HandCardFull(me, tc.name, "Instant", tc.cost, "", tc.colors)
			effectstest.FloatForTest(g, me, strings.Join(tc.colors, ""))
			if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true}); err != nil {
				t.Fatalf("cast: %v", err)
			}
			for i := 0; i < 3; i++ {
				effectstest.PassPriorityAroundTable(t, g)
			}
			copied := 0
			for _, ev := range g.Events {
				if ev.Kind == game.EventSpellCopied {
					copied++
				}
			}
			if copied != tc.want {
				t.Errorf("%d spell copies, want %d", copied, tc.want)
			}
		})
	}
}
