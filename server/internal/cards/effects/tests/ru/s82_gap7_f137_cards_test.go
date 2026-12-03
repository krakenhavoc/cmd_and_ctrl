package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f137_cards_test.go — S82 GAP7 batch f137 (#6479): the cards on
// seam S7-06, starting-deck provenance and "cards you own named X".

const (
	f137OracleNylea   = "3c8580b0-d0b2-478e-b4fa-3203c4579d23"
	f137OracleRemnant = "ac055429-ae9f-474a-816c-264572992431"
	f137OracleUrsine  = "96a861a4-f216-491d-975a-faf24d4f6f56"
)

func TestF137EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f137OracleNylea: "Nylea's Oracle", f137OracleRemnant: "Unbreakable Remnant",
		f137OracleUrsine: "Ursine Guide", f137OracleUrsine + "#1": "Ranger's Merit",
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

func f137Settle(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for range 8 {
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

func f137Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f137Named(z *game.Zone, name string) int {
	n := 0
	for _, c := range z.Cards {
		if c.Name == name {
			n++
		}
	}
	return n
}

// --- Nylea's Oracle -------------------------------------------------------

// f137Nylea enters Nylea's Oracle (a free cast of the catalog row) with
// devotion `devotion` to green from another permanent and `startingDeck`
// as the player's starting deck size.
func f137Nylea(t *testing.T, devotion string, startingDeck int) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() { me.StartingDeckSize = startingDeck })
	ally := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		Name: "Ally", TypeLine: "Creature — Elf", ManaCost: devotion, Power: 2, Toughness: 2,
		Owner: me.ID, Controller: me.ID, OracleID: "f137-ally",
	})
	id := effectstest.CastCatalogSpell(t, g, "Nylea's Oracle", "Creature — Centaur Druid", f137OracleNylea, nil)
	f137Settle(t, g, me.ID)
	return g, me, ally, id
}

// X is the devotion to green (three here, the Ally's {G}{G}{G}): three Oracles
// are conjured into the library, which is then larger than the starting deck,
// so the creatures you control get +3/+3 and haste.
func TestF137NyleasOracleConjuresAndPumpsWhenTheLibraryIsBigger(t *testing.T) {
	g, me, ally, id := f137Nylea(t, "{G}{G}{G}", 1)
	if got := f137Named(me.Library, "Nylea's Oracle"); got != 3 {
		t.Fatalf("%d Nylea's Oracle in the library, want 3", got)
	}
	for _, c := range me.Library.Cards {
		if c.Name == "Nylea's Oracle" && !c.Conjured {
			t.Error("a conjured Oracle is not marked conjured")
		}
	}
	// The Ally is 2/2 and the Oracle (a bare test row) 0/0 before the +3/+3.
	for who, power := range map[uuid.UUID]int{ally: 5, id: 3} {
		c := f137Card(g, who)
		if c.CurrentPower() != power || c.CurrentToughness() != power || !game.HasKeyword(&c, "haste") {
			t.Errorf("%s: %d/%d haste=%v; want %d/%d with haste", c.Name, c.CurrentPower(), c.CurrentToughness(), game.HasKeyword(&c, "haste"), power, power)
		}
	}
}

// No pump when the library is not bigger than the starting deck, but the
// cards are still conjured.
func TestF137NyleasOracleDoesNotPumpWhenTheLibraryIsNotBigger(t *testing.T) {
	g, me, ally, _ := f137Nylea(t, "{G}{G}{G}", 1000)
	if got := f137Named(me.Library, "Nylea's Oracle"); got != 3 {
		t.Fatalf("%d Nylea's Oracle in the library, want 3", got)
	}
	c := f137Card(g, ally)
	if c.CurrentPower() != 2 || game.HasKeyword(&c, "haste") {
		t.Errorf("Ally is %d/%d haste=%v, want an unpumped 2/2", c.CurrentPower(), c.CurrentToughness(), game.HasKeyword(&c, "haste"))
	}
}

// --- Unbreakable Remnant --------------------------------------------------

// Escaping the Remnant: every card I own named Unbreakable Remnant, in every
// zone (hand, library, graveyard, battlefield, and the spell itself),
// perpetually gets +1/+1; another player's Remnant and a card with another
// name do not.
func TestF137UnbreakableRemnantRaisesEveryOwnedCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mk := func(owner *game.Player) game.Card {
		return game.Card{InstanceID: uuid.New(), Name: "Unbreakable Remnant", TypeLine: "Creature — Spirit Soldier",
			OracleID: f137OracleRemnant, Power: 2, Toughness: 1, Owner: owner.ID, Controller: owner.ID}
	}
	inHand, inLib, onBF, theirs := mk(me), mk(me), mk(me), mk(opp)
	g.WithWriteLock(func() {
		me.Hand.PushTop(inHand)
		me.Library.PushTop(inLib)
		g.Battlefield.PushTop(onBF)
		opp.Hand.PushTop(theirs)
	})
	id := effectstest.SeedGraveyardCard(t, g, "Unbreakable Remnant", "Creature — Spirit Soldier", f137OracleRemnant)
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == id {
				me.Graveyard.Cards[i].Power, me.Graveyard.Cards[i].Toughness = 2, 1
			}
		}
	})
	pay := effectstest.SeedGraveyardFodder(t, g, 2)
	g.WithWriteLock(func() {
		effectstest.FillPoolColored(me, "W", 2)
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: "graveyard", AlternativeCost: "escape", AltCostIDs: pay}); err != nil {
		t.Fatalf("escape cast: %v", err)
	}
	f137Settle(t, g, me.ID)
	for name, who := range map[string]uuid.UUID{"hand": inHand.InstanceID, "library": inLib.InstanceID, "battlefield": onBF.InstanceID, "escaped": id} {
		c := f137Card(g, who)
		if c.CurrentPower() != 3 || c.CurrentToughness() != 2 {
			t.Errorf("my Remnant (%s) is %d/%d, want 3/2", name, c.CurrentPower(), c.CurrentToughness())
		}
	}
	if c := f137Card(g, theirs.InstanceID); c.CurrentPower() != 2 || c.CurrentToughness() != 1 {
		t.Errorf("an opponent's Remnant is %d/%d, want 2/1", c.CurrentPower(), c.CurrentToughness())
	}
}

// Cast from the hand, nothing happens: the trigger is only for a cast from
// the graveyard.
func TestF137UnbreakableRemnantHardCastDoesNotTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	other := game.Card{InstanceID: uuid.New(), Name: "Unbreakable Remnant", TypeLine: "Creature — Spirit Soldier",
		OracleID: f137OracleRemnant, Power: 2, Toughness: 1, Owner: me.ID, Controller: me.ID}
	g.WithWriteLock(func() { me.Hand.PushTop(other) })
	id := effectstest.CastCatalogSpell(t, g, "Unbreakable Remnant", "Creature — Spirit Soldier", f137OracleRemnant, nil)
	f137Settle(t, g, me.ID)
	if c := f137Card(g, other.InstanceID); c.CurrentPower() != 2 {
		t.Errorf("a copy in hand is %d/%d after a hand cast, want 2/1", c.CurrentPower(), c.CurrentToughness())
	}
	_ = id
}

// --- Ursine Guide // Ranger's Merit --------------------------------------

// A spell from my starting deck does nothing; a spell that is not (a conjured
// card) conjures a Bear Cub onto the battlefield and re-prepares the Guide.
func TestF137UrsineGuideConjuresABearCubForANonDeckSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	c := effectstest.PreparationCard(me.ID, f137OracleUrsine, nil,
		game.Face{Name: "Ursine Guide", TypeLine: "Creature — Bear Druid", ManaCost: "{2}{G}", Power: 3, Toughness: 3},
		game.Face{Name: "Ranger's Merit", TypeLine: "Sorcery", ManaCost: "{3}{G}{G}"})
	effectstest.FillPoolColored(me, "G", 3)
	effectstest.CastFromHandAndResolve(t, g, me, c)
	guide := c.InstanceID
	prepared := func() bool {
		var p bool
		g.WithWriteLock(func() { p = g.IsPreparedForEffect(guide) })
		return p
	}
	if !prepared() {
		t.Fatal("the Guide did not enter prepared")
	}
	g.WithWriteLock(func() {
		if err := g.UnprepareForEffect(guide); err != nil {
			t.Fatalf("unprepare: %v", err)
		}
	})
	// A spell from the starting deck (the default) does nothing.
	effectstest.CastCatalogSpell(t, g, "Plain Spell", "Sorcery", "", nil)
	f137Settle(t, g, me.ID)
	if f137BearCubs(g) != 0 || prepared() {
		t.Fatal("a spell from the starting deck conjured a Bear Cub or prepared the Guide")
	}
	// A conjured spell is not from the starting deck.
	spell := game.Card{InstanceID: uuid.New(), Name: "Conjured Spell", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID, NotFromStartingDeck: true, Conjured: true}
	g.WithWriteLock(func() { me.Hand.PushTop(spell) })
	if err := g.CastSpell(me.ID, spell.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	f137Settle(t, g, me.ID)
	if f137BearCubs(g) != 1 {
		t.Fatalf("%d Bear Cubs, want 1", f137BearCubs(g))
	}
	if !prepared() {
		t.Error("the Guide did not become prepared")
	}
}

func f137BearCubs(g *game.Game) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Bear Cub" && c.Conjured {
			n++
		}
	}
	return n
}

// Ranger's Merit: a +1/+1 counter on each Bear I control and trample until
// end of turn; a non-Bear gets nothing.
func TestF137RangersMeritPumpsEachBear(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	b1 := effectstest.PushCatalogPermanent(g, me.ID, "Bear One", "Creature — Bear", "f137-bear", false)
	b2 := effectstest.PushCatalogPermanent(g, me.ID, "Bear Two", "Creature — Bear", "f137-bear", false)
	elf := effectstest.PushCatalogPermanent(g, me.ID, "Elf", "Creature — Elf", "f137-elf", false)
	effectstest.CastCatalogSpell(t, g, "Ranger's Merit", "Sorcery", f137OracleUrsine+"#1", nil)
	f137Settle(t, g, me.ID)
	for _, id := range []uuid.UUID{b1, b2} {
		c := f137Card(g, id)
		if c.CurrentPower() != 2 || !game.HasKeyword(&c, "trample") {
			t.Errorf("%s is %d/%d trample=%v, want 2/2 with trample", c.Name, c.CurrentPower(), c.CurrentToughness(), game.HasKeyword(&c, "trample"))
		}
	}
	if c := f137Card(g, elf); c.CurrentPower() != 1 || game.HasKeyword(&c, "trample") {
		t.Errorf("the Elf is %d/%d trample=%v, want an untouched 1/1", c.CurrentPower(), c.CurrentToughness(), game.HasKeyword(&c, "trample"))
	}
}
