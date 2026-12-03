package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f134_test.go — GAP7 batch f134, the heist cards, and seam S7-05
// (heist.go): three random nonland cards of the target opponent's library,
// one exiled face down and castable with mana of any type.

const (
	f134PolterheistOracle = "dbf193a5-c131-4073-b6a7-1768260f136e"
	f134AxavarOracle      = "161c6317-f4b6-45a2-98ac-6340a374eac5"
	f134GraveExpOracle    = "8f39065f-0b29-43ec-94bd-73027ce7f0cb"
	f134GrenzoOracle      = "d257eb29-2a47-47f1-a6fa-21eaaf1540b1"
	f134LootmongerOracle  = "84b3464c-412f-473f-b428-4a8bafd8718e"
	f134AvenOracle        = "6676e0c5-ae42-47ae-8cb7-78c30db9fbcb"
	f134GetawayOracle     = "c822665a-b577-4e20-802a-18dbcd29cce8"
	f134WeaveOracle       = "bd581eb6-1a12-4985-9a41-65c5c322d849"
)

// f134Library replaces p's library with `lands` lands and `spells` {U}
// instants, interleaved, and returns the instants' IDs.
func f134Library(p *game.Player, lands, spells int) []uuid.UUID {
	p.Library.Cards = nil
	var ids []uuid.UUID
	for i := 0; i < lands || i < spells; i++ {
		if i < lands {
			l := game.NewCard("Island", p.ID)
			l.TypeLine = "Basic Land — Island"
			p.Library.PushTop(l)
		}
		if i < spells {
			c := game.NewCard("Stolen Insight "+string(rune('A'+i)), p.ID)
			c.TypeLine = "Instant"
			c.ManaCost = "{U}"
			p.Library.PushTop(c)
			ids = append(ids, c.InstanceID)
		}
	}
	return ids
}

// f134HeistPrompt is the open heist pick owed by chooser: a choose-cards
// prompt over library cards.
func f134HeistPrompt(g *game.Game, chooser uuid.UUID) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c == nil || c.Kind != game.PendingChoiceChooseCards || c.Chooser != chooser || len(c.ChooseCards) == 0 {
			continue
		}
		if z := g.FindCardZoneForEffect(c.ChooseCards[0]); z != nil && z.Kind == game.ZoneLibrary {
			return c
		}
	}
	return nil
}

// f134EnterGrenzo casts Grenzo and answers its enters trigger's target with
// opp, leaving the heist pick open.
func f134EnterGrenzo(t *testing.T, g *game.Game, opp uuid.UUID) uuid.UUID {
	t.Helper()
	id := effectstest.CastHoldCreature(t, g, "Grenzo, Crooked Jailer", "Legendary Creature — Goblin Rogue", f134GrenzoOracle, 6, 4)
	effectstest.AnswerPickTargetPlayer(t, g, opp)
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func f134Contains(ids []uuid.UUID, id uuid.UUID) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

func TestF134HeistLooksAtThreeRandomNonlandCardsAndExilesOneFaceDown(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	spells := f134Library(opp, 6, 5)
	f134EnterGrenzo(t, g, opp.ID)

	pick := f134HeistPrompt(g, me.ID)
	if pick == nil {
		t.Fatal("no heist pick is open")
	}
	if len(pick.ChooseCards) != 3 || pick.ChooseMin != 1 || pick.ChooseMax != 1 {
		t.Fatalf("heist offers %d cards (min %d, max %d), want exactly one of three", len(pick.ChooseCards), pick.ChooseMin, pick.ChooseMax)
	}
	for _, id := range pick.ChooseCards {
		if !f134Contains(spells, id) {
			t.Fatalf("heist offered %s, which is not a nonland card", id)
		}
		c, _ := g.LookupCardForEffect(id)
		if !c.IsKnownTo(me.ID) {
			t.Errorf("the heister cannot see offered card %s", c.Name)
		}
		if c.IsKnownTo(g.Seats[2].ID) {
			t.Errorf("a third seat can see offered card %s", c.Name)
		}
	}
	var land uuid.UUID
	for _, c := range opp.Library.Cards {
		if c.IsLand() {
			land = c.InstanceID
		}
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{land}); err == nil {
		t.Fatal("a land was accepted as the heisted card")
	}
	took, left := pick.ChooseCards[0], pick.ChooseCards[1:]
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{took}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	if z := effectstest.E2Zone(g, took); z != game.ZoneExile {
		t.Fatalf("heisted card is in %q, want exile", z)
	}
	effectstest.E2AssertFaceDownFor(t, g, took, me.ID)
	perm := effectstest.E2Permission(g, took)
	if perm == nil || perm.Player != me.ID || !perm.CastOnly || !perm.AnyType {
		t.Errorf("permission %+v, want an any-type cast grant to the heister", perm)
	}
	for _, id := range left {
		if z := effectstest.E2Zone(g, id); z != game.ZoneLibrary {
			t.Errorf("a card left behind is in %q, want the library", z)
		}
		c, _ := g.LookupCardForEffect(id)
		if c.IsKnownTo(me.ID) {
			t.Errorf("the heister still knows %s, left behind in the library", c.Name)
		}
	}
	if got := len(opp.Library.Cards); got != 10 {
		t.Errorf("library has %d cards, want 10 (nothing but the heisted card moved)", got)
	}
}

func TestF134HeistedCardIsCastWithManaOfAnyType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f134Library(opp, 0, 1)
	f134EnterGrenzo(t, g, opp.ID)
	if f134HeistPrompt(g, me.ID) != nil {
		t.Fatal("a library with one nonland card asked a question")
	}
	var took uuid.UUID
	for _, c := range g.Exile.Cards {
		if c.Owner == opp.ID {
			took = c.InstanceID
		}
	}
	if took == uuid.Nil {
		t.Fatal("the only nonland card was not heisted")
	}
	// Grenzo's {0} is spent on the first spell this turn; use it up with
	// a heisted {U} instant paid by red mana instead: pay with {R}, decline
	// the free offer.
	effectstest.ApaMana(me, "R")
	if err := g.CastSpell(me.ID, took, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("the heisted {U} instant could not be cast with {R}: %v", err)
	}
}

func TestF134HeistWithNoNonlandCardDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f134Library(opp, 5, 0)
	f134EnterGrenzo(t, g, opp.ID)
	if f134HeistPrompt(g, me.ID) != nil {
		t.Fatal("a library of lands offered a heist pick")
	}
	if got := len(opp.Library.Cards); got != 5 {
		t.Errorf("library has %d cards, want 5", got)
	}
}

func TestF134GrenzoHeistsAgainAtYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f134Library(opp, 2, 6)
	effectstest.B43Catalog(g, me.ID, "Grenzo, Crooked Jailer", "Legendary Creature — Goblin Rogue", f134GrenzoOracle, 6, 4)
	effectstest.AdvanceToMain(t, g)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if f134HeistPrompt(g, me.ID) == nil {
		t.Fatal("Grenzo did not heist at its controller's upkeep")
	}
}

func TestF134GrenzoPaysZeroOnceEachTurnForASpellYouDontOwn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B43Catalog(g, me.ID, "Grenzo, Crooked Jailer", "Legendary Creature — Goblin Rogue", f134GrenzoOracle, 6, 4)
	effectstest.AdvanceToMain(t, g)
	spell := func(owner uuid.UUID, cost string) uuid.UUID {
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Spell " + cost, TypeLine: "Instant", ManaCost: cost, Owner: owner, Controller: me.ID})
		return id
	}
	free := game.CastSpellParams{Strict: true, AlternativeCost: "granted-zero-not-owned-mv3-once-each-turn"}
	if err := g.CastSpell(me.ID, spell(me.ID, "{1}{U}"), free); err == nil {
		t.Error("a spell you own was cast for {0}")
	}
	if err := g.CastSpell(me.ID, spell(opp.ID, "{3}{U}"), free); err == nil {
		t.Error("a mana value 4 spell you don't own was cast for {0}")
	}
	if err := g.CastSpell(me.ID, spell(opp.ID, "{2}{U}"), free); err != nil {
		t.Fatalf("a mana value 3 spell you don't own was not cast for {0}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.CastSpell(me.ID, spell(opp.ID, "{U}"), free); err == nil {
		t.Error("Grenzo's {0} was used twice in one turn")
	}
}

func TestF134TriumphantGetawayHeistsTwiceAndDrainsOnASpellYouDontOwn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f134Library(opp, 3, 6)
	effectstest.AdvanceToMain(t, g)
	effectstest.Pr7bCastNow(t, g, "Triumphant Getaway", "Enchantment", f134GetawayOracle, game.CastSpellParams{})
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)

	first := f134HeistPrompt(g, me.ID)
	if first == nil {
		t.Fatal("no first heist pick")
	}
	took1 := first.ChooseCards[0]
	if err := g.ResolveChooseCards(first.ID, me.ID, []uuid.UUID{took1}); err != nil {
		t.Fatalf("first pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	second := f134HeistPrompt(g, me.ID)
	if second == nil {
		t.Fatal("no second heist pick: \"twice\" heisted once")
	}
	if f134Contains(second.ChooseCards, took1) || len(second.ChooseCards) != 3 {
		t.Fatalf("second heist offers %v, want three cards without the first one taken", second.ChooseCards)
	}
	took2 := second.ChooseCards[0]
	if err := g.ResolveChooseCards(second.ID, me.ID, []uuid.UUID{took2}); err != nil {
		t.Fatalf("second pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{took1, took2} {
		if z := effectstest.E2Zone(g, id); z != game.ZoneExile {
			t.Errorf("heisted card in %q, want exile", z)
		}
	}

	lifeMe, lifeOpp := me.Life, opp.Life
	effectstest.ApaMana(me, "B")
	if err := g.CastSpell(me.ID, took1, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("cast heisted card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != lifeMe+2 || opp.Life != lifeOpp-2 {
		t.Errorf("life %d/%d, want %d/%d after casting a spell you don't own", me.Life, opp.Life, lifeMe+2, lifeOpp-2)
	}
}

func TestF134ImpetuousLootmongerDiscardsThenHeistsAndMakesTreasure(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f134Library(opp, 1, 4)
	effectstest.CastHoldCreature(t, g, "Impetuous Lootmonger", "Creature — Human Rogue", f134LootmongerOracle, 2, 2)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if f134HeistPrompt(g, me.ID) != nil {
		t.Fatal("the heist came before the discard")
	}
	discard := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID)
	if discard == nil {
		t.Fatal("no discard prompt")
	}
	if err := g.ResolveChooseCards(discard.ID, me.ID, discard.ChooseCards[:1]); err != nil {
		t.Fatalf("discard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := f134HeistPrompt(g, me.ID)
	if pick == nil {
		t.Fatal("no heist after the discard")
	}
	took := pick.ChooseCards[0]
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{took}); err != nil {
		t.Fatalf("heist pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	before := effectstest.B43TokensNamed(g, me.ID, "Treasure")
	effectstest.ApaMana(me, "R")
	if err := g.CastSpell(me.ID, took, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("cast heisted card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.B43TokensNamed(g, me.ID, "Treasure"); got != before+1 {
		t.Fatalf("%d Treasures, want %d", got, before+1)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Treasure" && c.Controller == me.ID && !c.Tapped {
			t.Error("the Treasure entered untapped")
		}
	}
	// A spell you own makes none.
	own := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: own, Name: "My Bolt", TypeLine: "Instant", ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
	effectstest.ApaMana(me, "R")
	if err := g.CastSpell(me.ID, own, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast own spell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.B43TokensNamed(g, me.ID, "Treasure"); got != before+1 {
		t.Errorf("a spell you own made a Treasure (%d)", got)
	}
}

func TestF134ThievingAvenHeistsOnCombatDamageAndGrowsOnAStolenSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f134Library(opp, 2, 4)
	aven := effectstest.B43Catalog(g, me.ID, "Thieving Aven", "Creature — Bird Rogue", f134AvenOracle, 1, 4)
	effectstest.AttackWith(t, g, opp.ID, aven)
	effectstest.AnswerPickTargetPlayerIfOpen(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	pick := f134HeistPrompt(g, me.ID)
	if pick == nil {
		t.Fatal("combat damage did not heist")
	}
	took := pick.ChooseCards[0]
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{took}); err != nil {
		t.Fatalf("heist pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.ApaMana(me, "G")
	if err := g.CastSpell(me.ID, took, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("cast heisted card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := g.LookupCardForEffect(aven)
	if got := c.Counters[game.CounterPlusOne]; got != 1 {
		t.Errorf("Thieving Aven has %d +1/+1 counters, want 1", got)
	}
}

func TestF134PolterheistHeistsWhenItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f134Library(opp, 2, 4)
	p := effectstest.B43Catalog(g, me.ID, "Polterheist", "Creature — Spirit", f134PolterheistOracle, 3, 3)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(p, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AnswerPickTargetPlayerIfOpen(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if f134HeistPrompt(g, me.ID) == nil {
		t.Fatal("Polterheist's attack did not heist")
	}
}

func TestF134AxavarHeistsAtEndStepOnlyWithVoid(t *testing.T) {
	run := func(void bool) *game.PendingChoice {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		f134Library(opp, 2, 4)
		effectstest.B43Catalog(g, me.ID, "Axavar, Fate Thief", "Legendary Creature — Drix Pirate", f134AxavarOracle, 4, 3)
		effectstest.AdvanceToMain(t, g)
		if void {
			effectstest.E2Destroy(t, g, effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2))
		}
		effectstest.AdvanceTo(t, g, game.StepEnd)
		effectstest.AnswerPickTargetPlayerIfOpen(t, g, opp.ID)
		effectstest.PassPriorityAroundTable(t, g)
		if d := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID); d != nil && f134HeistPrompt(g, me.ID) == nil {
			if err := g.ResolveChooseCards(d.ID, me.ID, d.ChooseCards[:1]); err != nil {
				t.Fatalf("discard: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
		}
		return f134HeistPrompt(g, me.ID)
	}
	if run(false) != nil {
		t.Error("Axavar heisted with no nonland permanent gone and no warp")
	}
	if run(true) == nil {
		t.Error("Axavar did not heist after a nonland permanent left the battlefield")
	}
}

func TestF134GraveExpectationsExilesOpponentsGraveyardCardsAndGainsThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	a := effectstest.PushGraveyardPermanent(opp, "Old Bear", "Creature — Bear", "{1}{G}")
	b := effectstest.PushGraveyardPermanent(opp, "Old Wolf", "Creature — Wolf", "{1}{G}")
	life := me.Life
	effectstest.P1g3CastModal(t, g, "Grave Expectations", "Instant", f134GraveExpOracle, []int{1},
		effectstest.P1g3ModeCard(a, 0), effectstest.P1g3ModeCard(b, 0))
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if z := effectstest.E2Zone(g, id); z != game.ZoneExile {
			t.Errorf("graveyard card in %q, want exile", z)
		}
	}
	if me.Life != life+3 {
		t.Errorf("life %d, want %d", me.Life, life+3)
	}
}

func TestF134GraveExpectationsHeistMode(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f134Library(opp, 2, 4)
	effectstest.AdvanceToMain(t, g)
	effectstest.P1g3CastModal(t, g, "Grave Expectations", "Instant", f134GraveExpOracle, []int{0},
		game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID, Mode: 0})
	effectstest.PassPriorityAroundTable(t, g)
	if f134HeistPrompt(g, me.ID) == nil {
		t.Fatal("the heist bullet did not heist")
	}
}

func TestF134WeaveTheNightmareChoosesTwoOnlyWithAStolenPermanent(t *testing.T) {
	cast := func(stolen bool) (error, *game.Game, uuid.UUID) {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		f134Library(opp, 2, 4)
		effectstest.AdvanceToMain(t, g)
		if stolen {
			effectstest.PushStolenForTest(g, opp.ID, me.ID, "Borrowed Relic", "")
		}
		victim := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 4, 4)
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Weave the Nightmare", TypeLine: "Instant", OracleID: f134WeaveOracle, ManaCost: "{1}{U}{B}", Owner: me.ID, Controller: me.ID})
		effectstest.ApaMana(me, "U", "B", "B")
		err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Modes: []int{0, 1}, Targets: []game.TargetRef{
			{Kind: game.TargetPlayer, ID: opp.ID, Mode: 0},
			{Kind: game.TargetCard, ID: victim, Mode: 1},
		}})
		return err, g, victim
	}
	if err, _, _ := cast(false); err == nil {
		t.Error("two modes were chosen with no permanent you don't own")
	}
	err, g, victim := cast(true)
	if err != nil {
		t.Fatalf("two modes refused with a permanent you don't own: %v", err)
	}
	me := g.Seats[0]
	effectstest.PassPriorityAroundTable(t, g)
	pick := f134HeistPrompt(g, me.ID)
	if pick == nil {
		t.Fatal("the heist bullet did not heist")
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, pick.ChooseCards[:1]); err != nil {
		t.Fatalf("heist pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(victim) {
		t.Error("the 4/4 survived -5/-5")
	}
}
