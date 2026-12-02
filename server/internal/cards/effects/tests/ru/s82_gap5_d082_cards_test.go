package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap5_d082_cards_test.go — Time Spiral and Planar Chaos cards of gap batch
// d082 (#5595, S82). Every test plays the real catalog entry through the engine.

const (
	d082Detritivore  = "ba5fa5ca-f72d-49dd-9f86-e6e1292f5bf0"
	d082Dichotomancy = "6d23f074-d84c-429b-9322-adc731f54a5b"
	d082Dreamscape   = "c2550f1a-b662-43e7-a0b2-843025739a8f"
	d082Dunerider    = "934808a1-31d9-4b82-9626-5f1286a52f1d"
	d082DustElemntal = "4d08e822-6535-44b7-a100-e5e1e8f5c3e3"
	d082Erratic      = "26e01261-2cf1-4746-b066-c2e65e7882d7"
	d082FatalFrenzy  = "332ccaac-e3f2-4c49-824b-ebbef8a81447"
	d082Firefright   = "9a0bb238-f832-4b37-97ae-520899798e7a"
	d082FrozenAether = "32452ccf-88c7-41d6-93e5-15d31f29726d"
	d082Behemoth     = "844f1fb4-81d2-4a2a-9de7-20e6bf37d77b"
)

func TestD082EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d082Detritivore:  "Detritivore",
		d082Dichotomancy: "Dichotomancy",
		d082Dreamscape:   "Dreamscape Artist",
		d082Dunerider:    "Dunerider Outlaw",
		d082DustElemntal: "Dust Elemental",
		d082Erratic:      "Erratic Mutation",
		d082FatalFrenzy:  "Fatal Frenzy",
		d082Firefright:   "Firefright Mage",
		d082FrozenAether: "Frozen Aether",
		d082Behemoth:     "Fungal Behemoth",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func d082Exile(g *game.Game, me *game.Player, name, typeLine, manaCost, oracle string, counters int, t *testing.T) uuid.UUID {
	id := uuid.New()
	g.Exile.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: manaCost, OracleID: oracle, Owner: me.ID, Controller: me.ID})
	effectstest.PutCounters(t, g, id, game.CounterTime, counters)
	return id
}

func TestD082DetritivoreCountsNonbasicLandsInOpponentsGraveyards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	empty := effectstest.B12Push(g, me.ID, "Detritivore", "Creature — Lhurgoyf", d082Detritivore, 0, 0)
	if p, th := effectstest.PtOf(t, g, empty); p != 0 || th != 0 {
		t.Fatalf("with empty graveyards it is %d/%d, want 0/0", p, th)
	}
	g = effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B38Graveyard(g, opp.ID, "Nonbasic One", "Land", "", 0, 0)
	effectstest.B38Graveyard(g, opp.ID, "Nonbasic Two", "Land — Island Swamp", "", 0, 0)
	effectstest.B38Graveyard(g, opp.ID, "Basic", "Basic Land — Island", "", 0, 0)
	effectstest.B38Graveyard(g, opp.ID, "Not A Land", "Creature — Bear", "{1}", 2, 2)
	effectstest.B38Graveyard(g, me.ID, "My Nonbasic", "Land", "", 0, 0)
	id := effectstest.B12Push(g, me.ID, "Detritivore", "Creature — Lhurgoyf", d082Detritivore, 0, 0)
	if p, th := effectstest.PtOf(t, g, id); p != 2 || th != 2 {
		t.Errorf("it is %d/%d, want 2/2 (two nonbasic lands in an opponent's graveyard)", p, th)
	}
}

func TestD082DetritivoreSuspendsForXAndDestroysANonbasicLandPerTimeCounter(t *testing.T) {
	sa := effectstest.SuspendOf(d082Detritivore)
	if sa == nil || !sa.CountersFromX || sa.Cost != "{X}{3}{R}" {
		t.Fatalf("suspend offer %+v, want Suspend X—{X}{3}{R}", sa)
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	nonbasic := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Tarn", TypeLine: "Land"})
	basic := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Isle", TypeLine: "Basic Land — Island"})
	id := d082Exile(g, me, "Detritivore", "Creature — Lhurgoyf", "{2}{R}{R}", d082Detritivore, 2, t)
	effectstest.CrRemove(t, g, id, game.CounterTime, 1)
	effectstest.B04WaitForPick(t, g, me.ID)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: basic}); err == nil {
		t.Fatal("a basic land was accepted as the target")
	}
	effectstest.PickTriggerTarget(t, g, me.ID, nonbasic)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(nonbasic) || !g.Battlefield.Contains(basic) {
		t.Errorf("nonbasic land on battlefield %v, basic land on battlefield %v; want it destroyed and the basic left", g.Battlefield.Contains(nonbasic), g.Battlefield.Contains(basic))
	}
}

func TestD082DichotomancyFetchesACardPerTappedNonlandPermanent(t *testing.T) {
	sa := effectstest.SuspendOf(d082Dichotomancy)
	if sa == nil || sa.Counters != 3 || sa.Cost != "{1}{U}{U}" {
		t.Fatalf("suspend offer %+v, want Suspend 3—{1}{U}{U}", sa)
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	tapped := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Tapped Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Tapped: true})
	_ = tapped
	effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Untapped Elk", TypeLine: "Creature — Elk", Power: 2, Toughness: 2})
	effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Tapped Forest", TypeLine: "Basic Land — Forest", Tapped: true})
	effectstest.SeedSearchLibrary(opp,
		game.Card{Name: "Tapped Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
		game.Card{Name: "Tapped Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
		game.Card{Name: "Untapped Elk", TypeLine: "Creature — Elk", Power: 2, Toughness: 2},
		game.Card{Name: "Tapped Forest", TypeLine: "Basic Land — Forest"},
	)
	effectstest.CastCatalogSpell(t, g, "Dichotomancy", "Sorcery", d082Dichotomancy, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("the caster was not asked to search")
	}
	for _, name := range []string{"Untapped Elk", "Tapped Forest"} {
		if effectstest.SearchOptionNamed(g, c, name) != uuid.Nil {
			t.Errorf("%s was offered, but nothing tapped and nonland has that name", name)
		}
	}
	effectstest.AnswerSearchNamed(t, g, me.ID, "Tapped Bear")
	mine := 0
	g.ReadSnapshot(func() {
		for _, card := range g.Battlefield.Cards {
			if card.Name == "Tapped Bear" && card.Controller == me.ID {
				mine++
			}
		}
	})
	if mine != 1 {
		t.Errorf("%d Tapped Bears under my control, want the one fetched", mine)
	}
}

func TestD082DreamscapeArtistPaysAllFourCostsAndFetchesTwoBasics(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	artist := effectstest.PushCatalogPermanent(g, me.ID, "Dreamscape Artist", "Creature — Human Spellshaper", d082Dreamscape, false)
	land := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Fodder Land", TypeLine: "Basic Land — Island"})
	spare := effectstest.PushCatalogHandCard(me, "Spare", "Instant", "")
	effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Forest A", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Forest B", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Forest C", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Not Basic", TypeLine: "Land"},
	)
	effectstest.ApaMana(me, "U", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, artist, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{land}}); err == nil {
		t.Fatal("activated without discarding a card")
	}
	effectstest.ApaMana(me, "U", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, artist, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{spare}}); err == nil {
		t.Fatal("activated without sacrificing a land")
	}
	if err := g.ActivateCatalogAbility(me.ID, artist, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{spare}, SacrificeIDs: []uuid.UUID{land}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if g.Battlefield.Contains(land) || !me.Graveyard.Contains(spare) {
		t.Fatal("the land was not sacrificed or the card not discarded as costs")
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	if effectstest.SearchOptionNamed(g, c, "Not Basic") != uuid.Nil {
		t.Error("a nonbasic land was offered")
	}
	effectstest.AnswerSearchNamed(t, g, me.ID, "Forest A", "Forest B")
	a, b := effectstest.FindBattlefieldByName(g, "Forest A"), effectstest.FindBattlefieldByName(g, "Forest B")
	if a == uuid.Nil || b == uuid.Nil {
		t.Fatal("the two basic lands did not enter the battlefield")
	}
	for _, id := range []uuid.UUID{a, b} {
		if effectstest.B16Tapped(t, g, id) {
			t.Error("a fetched land entered tapped")
		}
	}
}

func TestD082DuneriderOutlawGrowsOnlyAfterHittingAnOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	outlaw := effectstest.B12Push(g, me.ID, "Dunerider Outlaw", "Creature — Human Rebel Rogue", d082Dunerider, 1, 1)
	effectstest.AssertKeywords(t, g, outlaw, "protection from green")
	effectstest.AdvanceToMain(t, g)
	// Damage to its own controller is not damage to an opponent.
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(outlaw, me.ID, 1) })
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, outlaw); p != 1 || th != 1 {
		t.Fatalf("it is %d/%d after hurting only its controller, want 1/1", p, th)
	}
	g2 := effectstest.NewCatalogGame(t)
	me2, opp2 := g2.Seats[0], g2.Seats[1]
	outlaw2 := effectstest.B12Push(g2, me2.ID, "Dunerider Outlaw", "Creature — Human Rebel Rogue", d082Dunerider, 1, 1)
	effectstest.AdvanceToMain(t, g2)
	g2.WithWriteLock(func() { _ = g2.DealDamageToPlayerForEffect(outlaw2, opp2.ID, 1) })
	effectstest.AdvanceTo(t, g2, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g2)
	if p, th := effectstest.PtOf(t, g2, outlaw2); p != 2 || th != 2 {
		t.Errorf("it is %d/%d after hurting an opponent, want 2/2", p, th)
	}
	_ = opp
}

func TestD082DustElementalReturnsThreeCreaturesYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 2, 2)
	c := effectstest.B12Creature(g, me.ID, "Bear C", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	elemental := effectstest.B38CastCreature(t, g, "Dust Elemental", "Creature — Elemental", d082DustElemntal, 6, 6)
	effectstest.AssertKeywords(t, g, elemental, "flash", "flying", "fear")
	effectstest.AnswerOwnPermanents(t, g, me.ID, a, b, elemental)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b, elemental} {
		if g.Battlefield.Contains(id) || !effectstest.HandHasID(me, id) {
			t.Errorf("%v was not returned to its owner's hand", id)
		}
	}
	if !g.Battlefield.Contains(c) || !g.Battlefield.Contains(theirs) {
		t.Error("a creature that was not chosen left the battlefield")
	}
}

func TestD082DustElementalWithFewerThanThreeReturnsThemAll(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	a := effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
	elemental := effectstest.B38CastCreature(t, g, "Dust Elemental", "Creature — Elemental", d082DustElemntal, 6, 6)
	effectstest.AnswerOwnPermanents(t, g, me.ID, a, elemental)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(elemental) {
		t.Error("with only two creatures, both should have returned")
	}
}

func d082SeedLibrary(me *game.Player, cards ...game.Card) []uuid.UUID {
	return effectstest.SeedSearchLibrary(me, cards...)
}

func TestD082ErraticMutationGivesPlusXMinusXAndBottomsTheRevealedCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 5)
	// Top first: two lands, the nonland card, then a card that stays unrevealed.
	ids := d082SeedLibrary(me,
		game.Card{Name: "Land A", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Land B", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Nonland", TypeLine: "Creature — Bear", ManaCost: "{2}{G}"},
		game.Card{Name: "Deep", TypeLine: "Creature — Bear", ManaCost: "{1}"},
	)
	landA, landB, nonland, deep := ids[0], ids[1], ids[2], ids[3]
	effectstest.CastCatalogSpell(t, g, "Erratic Mutation", "Instant", d082Erratic, effectstest.CardTarget(victim))
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, victim); p != 5 || th != 2 {
		t.Errorf("the creature is %d/%d, want 5/2 (+3/-3 for the mana value 3 card)", p, th)
	}
	ch := effectstest.PutInLibraryChoiceFor(g, me.ID)
	if ch == nil {
		t.Fatal("no prompt to order the revealed cards")
	}
	if err := g.ResolvePutInLibrary(ch.ID, me.ID, []uuid.UUID{landB, nonland, landA}, nil); err != nil {
		t.Fatalf("ResolvePutInLibrary: %v", err)
	}
	// The unrevealed card is now on top; the three revealed ones sit under it,
	// the first in my order the shallowest.
	if got := effectstest.LibraryBottomIDs(me, 4); !effectstest.SameIDs(got, []uuid.UUID{deep, landB, nonland, landA}) {
		t.Errorf("bottom of the library %v, want %v", got, []uuid.UUID{deep, landB, nonland, landA})
	}
	if me.Library.Size() != 4 {
		t.Errorf("library has %d cards, want 4", me.Library.Size())
	}
}

func TestD082FatalFrenzyDoublesPowerGivesTrampleAndSacrificesAtEnd(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 3, 3)
	other := effectstest.B12Creature(g, me.ID, "Other", "Creature — Bear", 2, 2)
	opp := g.Seats[1]
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	if err := effectstest.CastCatalogSpellErr(t, g, "Fatal Frenzy", "Instant", d082FatalFrenzy, effectstest.CardTarget(theirs)); err == nil {
		t.Error("Fatal Frenzy accepted a creature I do not control")
	}
	effectstest.CastCatalogSpell(t, g, "Fatal Frenzy", "Instant", d082FatalFrenzy, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, bear); p != 6 || th != 3 {
		t.Errorf("the creature is %d/%d, want 6/3", p, th)
	}
	if !effectstest.HasKeywordOf(g, bear, "trample") {
		t.Error("the creature did not gain trample")
	}
	if p, _ := effectstest.PtOf(t, g, other); p != 2 {
		t.Error("another creature was pumped")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) || !me.Graveyard.Contains(bear) {
		t.Error("the creature was not sacrificed at the beginning of the end step")
	}
	if !g.Battlefield.Contains(other) {
		t.Error("another creature was sacrificed")
	}
}

func TestD082FirefrightMageLimitsBlockersToArtifactAndRedCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mage := effectstest.PushCatalogPermanent(g, me.ID, "Firefright Mage", "Creature — Goblin Spellshaper", d082Firefright, false)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	spare := effectstest.PushCatalogHandCard(me, "Spare", "Instant", "")
	plain := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Plain Blocker", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Colors: []string{"G"}})
	red := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Red Blocker", TypeLine: "Creature — Goblin", Power: 1, Toughness: 1, Colors: []string{"R"}})
	golem := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Golem Blocker", TypeLine: "Artifact Creature — Golem", Power: 1, Toughness: 1})
	effectstest.ApaMana(me, "R", "C")
	effectstest.ApaActivate(t, g, me, mage, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(attacker), DiscardIDs: []uuid.UUID{spare}})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(spare) {
		t.Fatal("the card was not discarded")
	}
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(plain, attacker); err == nil {
		t.Error("a green nonartifact creature blocked it")
	}
	if err := g.DeclareBlocker(red, attacker); err != nil {
		t.Errorf("a red creature could not block it: %v", err)
	}
	if err := g.DeclareBlocker(golem, attacker); err != nil {
		t.Errorf("an artifact creature could not block it: %v", err)
	}
}

func TestD082FrozenAetherTapsOnlyOpponentsArtifactsCreaturesAndLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	// The Aether is seat 1's; seat 0 is the active player, so it is their opponent.
	effectstest.PushCatalogPermanent(g, g.Seats[1].ID, "Frozen Aether", "Enchantment", d082FrozenAether, false)
	land := effectstest.PlayLandFromHand(t, g, "Forest", "")
	if !effectstest.HmlTapped(t, g, land) {
		t.Error("an opponent's land entered untapped")
	}
	bear := effectstest.CastHoldCreature(t, g, "Bear", "Creature — Bear", "", 2, 2)
	if !g.Battlefield.Contains(bear) || !effectstest.HmlTapped(t, g, bear) {
		t.Error("an opponent's creature did not enter tapped")
	}
	rock := effectstest.CastHoldCreature(t, g, "Rock", "Artifact", "", 0, 0)
	if !g.Battlefield.Contains(rock) || !effectstest.HmlTapped(t, g, rock) {
		t.Error("an opponent's artifact did not enter tapped")
	}
}

func TestD082FrozenAetherLeavesItsControllersOwnUntapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Frozen Aether", "Enchantment", d082FrozenAether, false)
	land := effectstest.PlayLandFromHand(t, g, "Forest", "")
	if effectstest.HmlTapped(t, g, land) {
		t.Error("its controller's own land entered tapped")
	}
}

func TestD082FungalBehemothCountsPlusOneCountersAndGrowsACreatureOnEachTick(t *testing.T) {
	sa := effectstest.SuspendOf(d082Behemoth)
	if sa == nil || !sa.CountersFromX || sa.Cost != "{X}{G}{G}" {
		t.Fatalf("suspend offer %+v, want Suspend X—{X}{G}{G}", sa)
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	beh := effectstest.B12Push(g, me.ID, "Fungal Behemoth", "Creature — Fungus", d082Behemoth, 0, 0)
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	if p, th := effectstest.PtOf(t, g, beh); p != 0 || th != 0 {
		t.Fatalf("with no counters it is %d/%d, want 0/0", p, th)
	}
	effectstest.PutCounters(t, g, mine, game.CounterPlusOne, 2)
	effectstest.PutCounters(t, g, theirs, game.CounterPlusOne, 5)
	if p, th := effectstest.PtOf(t, g, beh); p != 2 || th != 2 {
		t.Errorf("it is %d/%d, want 2/2 (only my creatures' counters count)", p, th)
	}
	// From exile: each time counter removed offers a +1/+1 counter on a target.
	exiled := d082Exile(g, me, "Fungal Behemoth", "Creature — Fungus", "{3}{G}", d082Behemoth, 3, t)
	effectstest.CrRemove(t, g, exiled, game.CounterTime, 1)
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickTriggerTarget(t, g, me.ID, mine)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, beh); p != 3 || th != 3 {
		t.Errorf("it is %d/%d after a counter landed on my creature, want 3/3", p, th)
	}
}
