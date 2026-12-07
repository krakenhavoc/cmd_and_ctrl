package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8_g005_cards_test.go — S82 GAP8 batch g005 (#6479): the cards of
// seam S8-01 (perpetual kinds II).

const (
	g005CharmerOracle   = "d1352515-228e-4cab-8db7-d9e3b2b58054"
	g005ArchitectOracle = "46827b9f-611a-4fb5-a892-687e7e2c5f58"
	g005PartitionOracle = "8c03643f-a0f2-4645-afc5-4c3f0f2da104"
	g005PrizeOracle     = "8266de7b-1105-41ed-977d-576d6634bc58"
	g005AbsorbOracle    = "3010f11c-8ee1-4854-96d2-ae33ea3fe4e8"
	g005FormulaOracle   = "4025bdca-9985-4b3b-a440-993d474310e3"
	g005WhelpOracle     = "87a6c8f4-505e-4e5e-831a-5fb02dffd005"
	g005GeistOracle     = "192e6f26-242e-4ae5-b9df-532044c9e92b"
	g005ArsonistOracle  = "36187467-1940-483b-a0fb-d5647d6808aa"
	g005GreenOracle     = "345185bb-acab-4c25-9dfa-97cd59085825"
	g005SpineOracle     = "77673184-b102-4119-bace-18b4676c9057"
	g005MazeOracle      = "75d9c775-bf04-4690-923c-c99a3fbbca32"
	g005RunebladeOracle = "86f730e9-8fcd-46cc-a93a-e7aa81ea0256"
)

func TestG005EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		g005CharmerOracle: "Fountainport Charmer", g005ArchitectOracle: "Hydroponics Architect",
		g005PartitionOracle: "Thought Partition", g005PrizeOracle: "Plunderer's Prize",
		g005AbsorbOracle: "Absorb Energy", g005FormulaOracle: "Discover the Formula",
		g005WhelpOracle: "Fearsome Whelp", g005GeistOracle: "Geistchanneler",
		g005ArsonistOracle: "Construction Arsonist", g005GreenOracle: "Guildpact Greenwalker",
		g005SpineOracle: "Lurking Spinecrawler", g005MazeOracle: "Mapping the Maze",
		g005RunebladeOracle: "Runeblade Raiser",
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

// --- helpers --------------------------------------------------------------------

func g005Hand(p *game.Player, name, typeLine, cost string) uuid.UUID {
	c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID}
	p.Hand.PushTop(c)
	return c.InstanceID
}

func g005Library(p *game.Player, name, typeLine, cost string) uuid.UUID {
	c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, Owner: p.ID, Controller: p.ID}
	p.Library.PushTop(c)
	return c.InstanceID
}

func g005Find(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

// g005Price is what casting the card from its hand would charge, as a mana
// value.
func g005Price(t *testing.T, g *game.Game, p *game.Player, id uuid.UUID) int {
	t.Helper()
	price, err := g.PriceCast(p.ID, g005Find(g, id), game.CastSpellParams{})
	if err != nil {
		t.Fatalf("PriceCast: %v", err)
	}
	return price.Total.ManaValue()
}

func g005EmptyLibrary(p *game.Player) {
	for p.Library.Size() > 0 {
		_, _ = p.Library.PopTop()
	}
}

// --- Fountainport Charmer, Fearsome Whelp, Geistchanneler -------------------------

func TestG005CharmerMakesCreatureCardsInHandCheaper(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := g005Hand(me, "Hand Bear", "Creature — Bear", "{2}{G}")
	spell := g005Hand(me, "Hand Spell", "Sorcery", "{2}{U}")
	effectstest.CastAndResolveCreature(t, g, "Fountainport Charmer", "Creature — Frog Bard", g005CharmerOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if got := g005Price(t, g, me, bear); got != 2 {
		t.Errorf("the creature card costs %d, want 2", got)
	}
	if got := g005Price(t, g, me, spell); got != 3 {
		t.Errorf("the sorcery costs %d, want 3 (only creature cards)", got)
	}
}

func TestG005WhelpMakesDragonCardsCheaperAtYourEndStep(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Fearsome Whelp", "Creature — Dragon", g005WhelpOracle, false)
	dragon := g005Hand(me, "Hand Dragon", "Creature — Dragon", "{4}{R}")
	bear := g005Hand(me, "Hand Bear", "Creature — Bear", "{4}{R}")
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if got := g005Price(t, g, me, dragon); got != 4 {
		t.Errorf("the Dragon card costs %d, want 4", got)
	}
	if got := g005Price(t, g, me, bear); got != 5 {
		t.Errorf("the Bear costs %d, want 5", got)
	}
}

func TestG005GeistchannelerReducesAChosenBigInstantByTwo(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	big := g005Hand(me, "Big Instant", "Instant", "{3}{U}")
	small := g005Hand(me, "Small Instant", "Instant", "{1}{U}")
	effectstest.CastAndResolveCreature(t, g, "Geistchanneler", "Creature — Human Wizard", g005GeistOracle)
	effectstest.PassPriorityAroundTable(t, g)
	var offered []uuid.UUID
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceChooseCards {
			offered = c.ChooseCards
		}
	}
	if slices.Contains(offered, small) || !slices.Contains(offered, big) {
		t.Fatalf("offered %v: only the instant with mana value 3 or greater", offered)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, big)
	effectstest.PassPriorityAroundTable(t, g)
	if got := g005Price(t, g, me, big); got != 2 {
		t.Errorf("the chosen instant costs %d, want 2", got)
	}
}

// --- Absorb Energy, Discover the Formula -------------------------------------------

func TestG005AbsorbEnergyCountersAndCheapensCardsSharingAType(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	creature := g005Hand(me, "Hand Bear", "Creature — Bear", "{3}")
	sorcery := g005Hand(me, "Hand Sorcery", "Sorcery", "{3}")
	target := effectstest.CastCatalogSpell(t, g, "Bear Spell", "Creature — Bear", "", nil)
	effectstest.CastCatalogSpell(t, g, "Absorb Energy", "Instant", g005AbsorbOracle, effectstest.CardRefs(target))
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InGraveyard(me, target) {
		t.Fatalf("the spell is in %s, want the graveyard", effectstest.ZoneOf(g, target))
	}
	if got := g005Price(t, g, me, creature); got != 2 {
		t.Errorf("the creature card costs %d, want 2", got)
	}
	if got := g005Price(t, g, me, sorcery); got != 3 {
		t.Errorf("the sorcery costs %d, want 3", got)
	}
}

func TestG005DiscoverTheFormulaSeeksThreeAndCheapensNonlandCards(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	g005EmptyLibrary(me)
	var sought []uuid.UUID
	for i := 0; i < 3; i++ {
		sought = append(sought, g005Library(me, "Library Spell", "Sorcery", "{2}"))
	}
	g005Library(me, "Library Land", "Land", "")
	held := g005Hand(me, "Hand Spell", "Instant", "{2}")
	land := g005Hand(me, "Hand Land", "Land", "")
	effectstest.CastCatalogSpell(t, g, "Discover the Formula", "Instant", g005FormulaOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range append(sought, held) {
		if !effectstest.InHand(me, id) {
			t.Fatalf("card %s is in %s, want the hand", id, effectstest.ZoneOf(g, id))
		}
		if got := g005Price(t, g, me, id); got != 1 {
			t.Errorf("a nonland card costs %d, want 1", got)
		}
	}
	if n := len(g005Find(g, land).Perpetual); n != 0 {
		t.Errorf("the land has %d perpetual changes", n)
	}
}

// --- Plunderer's Prize ----------------------------------------------------------------

func g005CastPrize(t *testing.T, g *game.Game, me *game.Player, x int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Plunderer's Prize", TypeLine: "Sorcery", ManaCost: "{X}{U}",
		OracleID: g005PrizeOracle, Owner: me.ID, Controller: me.ID})
	colors := []string{"U"}
	for i := 0; i < x; i++ {
		colors = append(colors, "C")
	}
	effectstest.B06AddMana(me, colors...)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{XValue: x}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func TestG005PlunderersPrizeReturnsAndCostsMoreWhenTheArtifactIsSmaller(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	g005EmptyLibrary(me)
	relic := g005Library(me, "Small Relic", "Artifact", "{1}")
	g005Library(me, "Big Relic", "Artifact", "{5}")
	prize := g005CastPrize(t, g, me, 2)
	if effectstest.ZoneOf(g, relic) != game.ZoneBattlefield {
		t.Fatalf("the relic is in %s, want the battlefield", effectstest.ZoneOf(g, relic))
	}
	if !effectstest.InHand(me, prize) {
		t.Fatalf("the spell is in %s, want its owner's hand", effectstest.ZoneOf(g, prize))
	}
	if got := g005Price(t, g, me, prize); got != 2 {
		t.Errorf("the returned spell costs %d at X=0, want 2 ({U} and {1} more)", got)
	}
}

func TestG005PlunderersPrizeStaysInTheGraveyardWhenTheArtifactIsX(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	g005EmptyLibrary(me)
	relic := g005Library(me, "Relic", "Artifact", "{2}")
	prize := g005CastPrize(t, g, me, 2)
	if effectstest.ZoneOf(g, relic) != game.ZoneBattlefield {
		t.Fatalf("the relic is in %s, want the battlefield", effectstest.ZoneOf(g, relic))
	}
	if !effectstest.InGraveyard(me, prize) {
		t.Fatalf("the spell is in %s, want the graveyard", effectstest.ZoneOf(g, prize))
	}
	if n := len(g005Find(g, prize).Perpetual); n != 0 {
		t.Errorf("the spell has %d perpetual changes, want none", n)
	}
}

// --- Thought Partition ----------------------------------------------------------------

func TestG005ThoughtPartitionMakesAChosenCardWhiteAndCostFive(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	drake := g005Hand(opp, "Their Drake", "Creature — Drake", "{1}{U}{U}")
	land := g005Hand(opp, "Their Island", "Basic Land — Island", "")
	effectstest.CastCatalogSpell(t, g, "Thought Partition", "Sorcery", g005PartitionOracle, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.OpenVariant(t, g)
	if slices.Contains(c.DiscardOptions, land) {
		t.Fatal("the land was offered: only nonland cards are revealed")
	}
	if err := g.ResolvePendingChoice(c.ID, me.ID, []uuid.UUID{drake}); err != nil {
		t.Fatalf("resolve the pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InHand(opp, drake) {
		t.Fatalf("the card is in %s, want their hand", effectstest.ZoneOf(g, drake))
	}
	card := g005Find(g, drake)
	if got := card.CurrentManaCost(); got != "{5}" {
		t.Errorf("mana cost %q, want {5}", got)
	}
	if mv := card.ManaValue(); mv != 5 {
		t.Errorf("mana value %d, want 5", mv)
	}
	if got := card.EffectiveColors(); !slices.Equal(got, []string{"W"}) {
		t.Errorf("colours %v, want [W]", got)
	}
}

// --- Hydroponics Architect ------------------------------------------------------------

func TestG005HydroponicsArchitectMakesALibraryLandABasicIslandThatDraws(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	g005EmptyLibrary(me)
	land := g005Library(me, "Test Wastes", "Land", "")
	for i := 0; i < 3; i++ {
		g005Library(me, "Library Spell", "Sorcery", "{2}")
	}
	arch := effectstest.PushCatalogPermanent(g, me.ID, "Hydroponics Architect", "Creature — Insect", g005ArchitectOracle, false)
	effectstest.AttackWithTrigger(t, g, arch, opp.ID, uuid.Nil)
	c := g005Find(g, land)
	ch := c.Effective()
	if !slices.Contains(ch.Supertypes, "Basic") || !slices.Contains(ch.Subtypes, "Island") || !slices.Contains(ch.Types, "Land") {
		t.Fatalf("the land is %v %v %v, want a basic Island land", ch.Supertypes, ch.Types, ch.Subtypes)
	}
	hand := me.Hand.Size()
	g.WithWriteLock(func() {
		if err := g.PutCardsFromLibraryOntoBattlefieldKeyedForEffect([]uuid.UUID{land}, game.LibraryEntryOptions{Controller: me.ID}, game.KeyedTail{}); err != nil {
			t.Fatalf("put onto the battlefield: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d after the land entered, want %d (it draws a card)", got, hand+1)
	}
	if !slices.Contains(g005Find(g, land).Effective().Subtypes, "Island") {
		t.Error("the land is not an Island on the battlefield")
	}
	landCard := g005Find(g, land)
	if rows := game.ManaAbilitiesOf(&landCard); len(rows) == 0 {
		t.Error("the basic Island has no mana ability")
	}
}

// --- Guildpact Greenwalker ------------------------------------------------------------

func TestG005GreenwalkerIncorporatesAndGrowsAChosenCreature(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	bear := g005Hand(me, "Hand Bear", "Creature — Bear", "{2}{U}")
	effectstest.CastAndResolveCreature(t, g, "Guildpact Greenwalker", "Creature — Plant Rhino", g005GreenOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	c := g005Find(g, bear)
	if got := c.CurrentManaCost(); got != "{3}{U}{G}" {
		t.Errorf("mana cost %q, want {3}{U}{G}", got)
	}
	if got := c.EffectiveColors(); !slices.Equal(got, []string{"U", "G"}) {
		t.Errorf("colours %v, want [U G]", got)
	}
	if p, tt := c.CurrentPower(), c.CurrentToughness(); p != 6 || tt != 6 {
		t.Errorf("P/T %d/%d, want 6/6", p, tt)
	}
	if got := g005Price(t, g, me, bear); got != 5 {
		t.Errorf("cast price %d, want 5", got)
	}
}

func g005GreenwalkerWards(t *testing.T, colors []string) bool {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Guildpact Greenwalker", "Creature — Plant Rhino", g005GreenOracle, false)
	victim := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == victim {
				g.Battlefield.Cards[i].Colors = colors
			}
		}
	})
	g.BumpLayerVersionForTest()
	effectstest.AdvanceToMain(t, g)
	if err := g.PassPriority(); err != nil {
		t.Fatalf("PassPriority: %v", err)
	}
	effectstest.CastAtWardedCreature(t, g, opp, victim)
	for i := 0; i < 8 && !effectstest.HasPayUnlessFor(g, opp.ID); i++ {
		if err := g.PassPriority(); err != nil {
			break
		}
	}
	return effectstest.HasPayUnlessFor(g, opp.ID)
}

func TestG005GreenwalkerWardsOnlyMulticoloredCreatures(t *testing.T) {
	if !g005GreenwalkerWards(t, []string{"U", "G"}) {
		t.Error("no ward prompt for a spell aimed at a multicolored creature I control")
	}
	if g005GreenwalkerWards(t, []string{"G"}) {
		t.Error("a monocolored creature has ward")
	}
}

// --- Construction Arsonist, Lurking Spinecrawler -----------------------------------------

func TestG005ArsonistGrantsACastTriggerAndPumpsForEachColor(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	spell := g005Hand(me, "Hand Sorcery", "Sorcery", "{U}")
	arsonist := effectstest.CastAndResolveCreature(t, g, "Construction Arsonist", "Creature — Goblin Rogue Wizard", g005ArsonistOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, spell)
	effectstest.PassPriorityAroundTable(t, g)
	if got := g005Find(g, spell).CurrentManaCost(); got != "{U}{R}" {
		t.Fatalf("mana cost %q, want {U}{R}", got)
	}
	lives := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		lives[p.ID] = p.Life
	}
	before := g005Find(g, arsonist)
	effectstest.B06AddMana(me, "U", "R")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		want := lives[p.ID] - 2
		if p.ID == me.ID {
			want = lives[p.ID]
		}
		if p.Life != want {
			t.Errorf("seat %s life %d, want %d", p.Name, p.Life, want)
		}
	}
	after := g005Find(g, arsonist)
	if dp, dt := after.CurrentPower()-before.CurrentPower(), after.CurrentToughness()-before.CurrentToughness(); dp != 2 || dt != 2 {
		t.Errorf("Arsonist got +%d/+%d, want +2/+2 (two colours)", dp, dt)
	}
}

func TestG005SpinecrawlerGrantsAnEdictAndDrainsForEachColor(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	spell := g005Hand(me, "Hand Sorcery", "Sorcery", "{R}")
	foe := effectstest.PushVanillaCreature(g, opp.ID, "Foe", 2, 2)
	effectstest.CastAndResolveCreature(t, g, "Lurking Spinecrawler", "Creature — Horror", g005SpineOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, spell)
	effectstest.PassPriorityAroundTable(t, g)
	c := g005Find(g, spell)
	if got := c.EffectiveColors(); !slices.Equal(got, []string{"R", "B"}) {
		t.Fatalf("colours %v, want [R B]", got)
	}
	myLife, oppLife := me.Life, opp.Life
	others := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		if p.ID != me.ID && p.ID != opp.ID {
			others[p.ID] = p.Hand.Size()
		}
	}
	effectstest.B06AddMana(me, "R", "B", "C")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
	for i := 0; i < 6; i++ {
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.SacrificeChoiceFor(g, opp.ID) != nil {
			effectstest.AnswerSacrifice(t, g, opp.ID, foe)
		}
		for id := range others {
			if effectstest.DiscardChoiceFor(g, id) != nil {
				effectstest.DiscardFromHand(t, g, id)
			}
		}
	}
	if effectstest.ZoneOf(g, foe) == game.ZoneBattlefield {
		t.Error("the opponent's creature was not sacrificed")
	}
	for _, p := range g.Seats {
		if n, ok := others[p.ID]; ok && p.Hand.Size() != n-1 {
			t.Errorf("seat %s with no creature has %d cards, want %d (it discards)", p.Name, p.Hand.Size(), n-1)
		}
	}
	if me.Life != myLife+2 || opp.Life != oppLife-2 {
		t.Errorf("life me %d opp %d, want %d and %d (two colours)", me.Life, opp.Life, myLife+2, oppLife-2)
	}
}

// --- Mapping the Maze ----------------------------------------------------------------

func TestG005MappingTheMazeIncorporatesAGraveyardCardAndReturnsIt(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	red := game.Card{InstanceID: uuid.New(), Name: "Yard Shock", TypeLine: "Instant", ManaCost: "{R}", Owner: me.ID, Controller: me.ID}
	me.Graveyard.PushTop(red)
	effectstest.CastCatalogSpell(t, g, "Mapping the Maze", "Instant", g005MazeOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, red.InstanceID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, red.InstanceID)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InHand(me, red.InstanceID) {
		t.Fatalf("the card is in %s, want the hand", effectstest.ZoneOf(g, red.InstanceID))
	}
	if got := g005Find(g, red.InstanceID).CurrentManaCost(); got != "{R}{U}" {
		t.Errorf("mana cost %q, want {R}{U}", got)
	}
	hand := me.Hand.Size()
	effectstest.B06AddMana(me, "R", "U")
	if err := g.CastSpell(me.ID, red.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != hand {
		t.Errorf("hand %d after casting it, want %d (it left and its cast trigger drew one)", got, hand)
	}
}

// --- Runeblade Raiser ------------------------------------------------------------------

func TestG005RunebladeRaiserReturnsOnceThenStaysDead(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	raiser := effectstest.PushCatalogPermanent(g, me.ID, "Runeblade Raiser", "Creature — Human Warrior", g005RunebladeOracle, false)
	kill := func() {
		g.WithWriteLock(func() {
			if err := g.DestroyPermanentForEffect(raiser); err != nil {
				t.Fatalf("destroy: %v", err)
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
	}
	kill()
	if effectstest.ZoneOf(g, raiser) != game.ZoneBattlefield {
		t.Fatalf("after its first death the Raiser is in %s, want the battlefield", effectstest.ZoneOf(g, raiser))
	}
	c := g005Find(g, raiser)
	if !c.Tapped {
		t.Error("it came back untapped: it enters tapped")
	}
	if len(c.Perpetual) != 1 || c.Perpetual[0].Mod.Kind != game.ModLoseOwnAbility {
		t.Fatalf("perpetual %+v, want the loss of its dies trigger", c.Perpetual)
	}
	kill()
	if !effectstest.InGraveyard(me, raiser) {
		t.Fatalf("after its second death the Raiser is in %s, want the graveyard", effectstest.ZoneOf(g, raiser))
	}
}
