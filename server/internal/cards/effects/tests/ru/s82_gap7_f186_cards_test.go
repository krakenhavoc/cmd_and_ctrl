package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f186_cards_test.go — S82 GAP7 batch f186 (#6479): the cards
// built on seam S7-13, conjure a duplicate (the ones that need no
// prismatic and no incorporate).

const (
	f186ReflectionsOracle = "d9dfd295-0ed0-4b2e-b2d3-50f6052537da"
	f186GhoulcallerOracle = "95886816-e0b7-40a6-a631-6ba62ccc54cb"
	f186DoubleOracle      = "bca4c3f2-f723-474a-94d8-c3aaa37518b9"
	f186ScannerOracle     = "3840aac2-75bf-4e7b-bb8e-38073d7a2471"
	f186AssimilatorOracle = "d4e974a2-492b-40d6-bcb6-1242a5e2eb47"
	f186NashiOracle       = "acbdac9b-55b5-455d-858d-3b329f52aa09"
)

func TestF186EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f186ReflectionsOracle: "Sinister Reflections", f186GhoulcallerOracle: "Veteran Ghoulcaller",
		f186DoubleOracle: "Holographic Double", f186ScannerOracle: "Semblance Scanner",
		f186AssimilatorOracle: "Sheoldred's Assimilator", f186NashiOracle: "Nashi, Illusion Gadgeteer",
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

func f186Card(g *game.Game, id uuid.UUID) (game.Card, bool) {
	var c game.Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
	})
	return c, ok
}

func f186Conjured(z *game.Zone, name string) []game.Card {
	var out []game.Card
	if z == nil {
		return nil
	}
	for _, c := range z.Cards {
		if c.Conjured && c.Name == name {
			out = append(out, c)
		}
	}
	return out
}

func f186Settle(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for i := 0; i < 8; i++ {
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

func f186HandCard(me *game.Player, name, typeLine string, p, tt int) uuid.UUID {
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Power: p, Toughness: tt, Owner: me.ID, Controller: me.ID})
	return id
}

// --- Sinister Reflections ------------------------------------------------

// Two nontoken creatures I control are duplicated into my hand, with the
// original's perpetual change; the originals stay; a token and an
// opponent's creature are illegal targets.
func TestF186SinisterReflectionsDuplicatesUpToTwoNontokenCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	a := effectstest.B12Permanent(g, me.ID, "Alpha Bear", "Creature — Bear")
	b := effectstest.B12Permanent(g, me.ID, "Beta Wolf", "Creature — Wolf")
	tok := effectstest.B12Permanent(g, me.ID, "Goblin", "Token Creature — Goblin")
	theirs := effectstest.B12Permanent(g, opp.ID, "Their Elk", "Creature — Elk")
	g.WithWriteLock(func() {
		if err := g.PerpetuallyModifyForEffect(a, "test", game.ModifyPTMod(2, 2)); err != nil {
			t.Fatalf("perpetual: %v", err)
		}
	})
	for _, bad := range []uuid.UUID{tok, theirs} {
		if err := effectstest.CastCatalogSpellErrStrict(t, g, "Sinister Reflections", "Instant", f186ReflectionsOracle,
			[]game.TargetRef{{Kind: game.TargetCard, ID: bad}}); err == nil {
			t.Errorf("target %s was accepted", bad)
		}
	}
	effectstest.CastCatalogSpell(t, g, "Sinister Reflections", "Instant", f186ReflectionsOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: a}, {Kind: game.TargetCard, ID: b}})
	f186Settle(t, g, me.ID)
	da, db := f186Conjured(me.Hand, "Alpha Bear"), f186Conjured(me.Hand, "Beta Wolf")
	if len(da) != 1 || len(db) != 1 {
		t.Fatalf("duplicates: %d Alpha Bear, %d Beta Wolf; want one each", len(da), len(db))
	}
	if da[0].Owner != me.ID || len(da[0].Perpetual) != 1 {
		t.Errorf("Alpha duplicate owner %v, perpetual %v; want mine, carrying the +2/+2", da[0].Owner, da[0].Perpetual)
	}
	if !g.Battlefield.Contains(a) || !g.Battlefield.Contains(b) {
		t.Error("an original left the battlefield")
	}
}

// With no target the spell does nothing.
func TestF186SinisterReflectionsWithNoTargetDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	before := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Sinister Reflections", "Instant", f186ReflectionsOracle, nil)
	f186Settle(t, g, me.ID)
	if me.Hand.Size() != before {
		t.Errorf("hand %d → %d, want unchanged", before, me.Hand.Size())
	}
}

// --- Veteran Ghoulcaller -------------------------------------------------

func TestF186VeteranGhoulcallerDuplicatesCardsReturnedFromTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Veteran Ghoulcaller", "Creature — Human Rogue", f186GhoulcallerOracle, false)
	dead := effectstest.PushGraveyardPermanent(me, "Hill Giant", "Creature — Giant", "{3}{R}")
	g.RunStateChecksForTest()
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, dead); err != nil {
		t.Fatalf("move: %v", err)
	}
	f186Settle(t, g, me.ID)
	if n := len(f186Conjured(me.Hand, "Hill Giant")); n != 1 {
		t.Fatalf("%d duplicates after a card came back from my graveyard, want 1 (and the duplicate must not retrigger)", n)
	}
	if !me.Hand.Contains(dead) {
		t.Error("the returned card is not in hand")
	}
	// A card from the library does not count.
	lib := uuid.New()
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: lib, Name: "Grizzly Bears", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	})
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	f186Settle(t, g, me.ID)
	if n := len(f186Conjured(me.Hand, "Grizzly Bears")); n != 0 {
		t.Errorf("a drawn card was duplicated (%d)", n)
	}
}

// --- Holographic Double --------------------------------------------------

func TestF186HolographicDoubleDuplicatesAChosenCreatureCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := f186HandCard(me, "Grizzly Bears", "Creature — Bear", 2, 2)
	f186HandCard(me, "Shock", "Instant", 0, 0)
	g.WithWriteLock(func() {
		if err := g.PerpetuallyModifyForEffect(bear, "test", game.ModifyPTMod(1, 1)); err != nil {
			t.Fatalf("perpetual: %v", err)
		}
	})
	double := effectstest.LciSTActivateFromHand(t, g, "Holographic Double", "Creature — Illusion", f186DoubleOracle, "{U}", 0)
	if !g.Exile.Contains(double) {
		t.Fatal("the cost did not exile the Double from the hand")
	}
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.LatestChooseCards(g, me.ID)
	if prompt == nil || !slices.Equal(prompt.ChooseCards, []uuid.UUID{bear}) {
		t.Fatalf("prompt %+v; want only the creature card in hand", prompt)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	f186Settle(t, g, me.ID)
	dups := f186Conjured(me.Hand, "Grizzly Bears")
	if len(dups) != 1 || len(dups[0].Perpetual) != 1 || !me.Hand.Contains(bear) {
		t.Fatalf("duplicates %d, original still in hand %v; want one duplicate with the perpetual change and the original kept", len(dups), me.Hand.Contains(bear))
	}
}

func TestF186HolographicDoubleWithNoCreatureCardDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	f186HandCard(me, "Shock", "Instant", 0, 0)
	effectstest.LciSTActivateFromHand(t, g, "Holographic Double", "Creature — Illusion", f186DoubleOracle, "{U}", 0)
	before := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestChooseCards(g, me.ID) != nil || me.Hand.Size() != before {
		t.Error("asked for or conjured a card with no creature card in hand")
	}
}

// --- Semblance Scanner ---------------------------------------------------

// The Scanner's combat damage to a player duplicates the Scanner; a token
// dealing the damage while equipped duplicates nothing.
func TestF186SemblanceScannerDuplicatesItselfOrTheEquippedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	scanner := effectstest.PushCatalogPermanent(g, me.ID, "Semblance Scanner", "Artifact Creature — Equipment Shapeshifter", f186ScannerOracle, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == scanner {
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = 3, 2
			}
		}
	})
	effectstest.DealCombatDamageToPlayer(g, scanner, opp.ID, 3)
	f186Settle(t, g, me.ID)
	if n := len(f186Conjured(me.Hand, "Semblance Scanner")); n != 1 {
		t.Fatalf("%d duplicates of the Scanner after it hit a player, want 1", n)
	}

	// A token carrying the Scanner deals the damage: nothing to duplicate.
	tok := effectstest.B12Permanent(g, me.ID, "Goblin", "Token Creature — Goblin")
	f186Attach(t, g, scanner, tok)
	effectstest.DealCombatDamageToPlayer(g, tok, opp.ID, 1)
	f186Settle(t, g, me.ID)
	if n := len(f186Conjured(me.Hand, "Goblin")); n != 0 {
		t.Errorf("a token was duplicated (%d)", n)
	}

	// A nontoken creature carrying it: its own printed card is duplicated.
	bear := effectstest.B12Permanent(g, me.ID, "Grizzly Bears", "Creature — Bear")
	f186Attach(t, g, scanner, bear)
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 2)
	f186Settle(t, g, me.ID)
	if n := len(f186Conjured(me.Hand, "Grizzly Bears")); n != 1 {
		t.Errorf("%d duplicates of the equipped creature, want 1", n)
	}
}

// --- Sheoldred's Assimilator ---------------------------------------------

func f186Assimilator(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	id := effectstest.PushCatalogPermanent(g, me.ID, "Sheoldred's Assimilator", "Creature — Phyrexian Horror", f186AssimilatorOracle, false)
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventETB, CardID: id}) })
}

func TestF186AssimilatorExilesAndMayConjureIntoTheTopFive(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for i := 0; i < 12; i++ {
		g.WithWriteLock(func() {
			me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
		})
	}
	dead := effectstest.PushGraveyardPermanent(opp, "Hill Giant", "Creature — Giant", "{3}{R}")
	f186Assimilator(t, g, me)
	effectstest.PickCard(t, g, me.ID, dead)
	f186Settle(t, g, me.ID)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	f186Settle(t, g, me.ID)
	if !g.Exile.Contains(dead) {
		t.Fatal("the targeted card was not exiled")
	}
	pos := -1
	for i, c := range me.Library.Cards {
		if c.Conjured && c.Name == "Hill Giant" {
			pos = len(me.Library.Cards) - 1 - i // 0 is the top
		}
	}
	if pos < 0 || pos > 4 {
		t.Fatalf("duplicate at depth %d of my library, want within the top five", pos)
	}
}

func TestF186AssimilatorMayDecline(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	dead := effectstest.PushGraveyardPermanent(opp, "Hill Giant", "Creature — Giant", "{3}{R}")
	f186Assimilator(t, g, me)
	effectstest.PickCard(t, g, me.ID, dead)
	f186Settle(t, g, me.ID)
	effectstest.AnswerMayChoice(t, g, me.ID, false)
	f186Settle(t, g, me.ID)
	if !g.Exile.Contains(dead) || len(f186Conjured(me.Library, "Hill Giant")) != 0 {
		t.Error("declining still conjured, or the card was not exiled")
	}
}

// --- Nashi, Illusion Gadgeteer -------------------------------------------

func TestF186NashiConjuresANonlandDuplicateWithFlash(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushGraveyardPermanent(me, "Grizzly Bears", "Creature — Bear", "{1}{G}")
	forest := effectstest.PushGraveyardPermanent(me, "Forest", "Basic Land — Forest", "")
	id := effectstest.PushCatalogPermanent(g, me.ID, "Nashi, Illusion Gadgeteer", "Legendary Creature — Rat Rogue", f186NashiOracle, false)
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventETB, CardID: id}) })
	f186Settle(t, g, me.ID)
	if p := effectstest.LatestChooseCards(g, me.ID); p == nil || len(p.ChooseCards) != 2 {
		t.Fatalf("prompt %+v; want a choice among my two graveyard cards", p)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	f186Settle(t, g, me.ID)
	dups := f186Conjured(me.Hand, "Grizzly Bears")
	if len(dups) != 1 {
		t.Fatalf("%d duplicates, want 1", len(dups))
	}
	if c, _ := f186Card(g, dups[0].InstanceID); !slices.Contains(c.PerpetualKeywords, "flash") {
		t.Error("the nonland duplicate did not perpetually gain flash")
	}
	if !me.Graveyard.Contains(bear) {
		t.Error("the original left the graveyard")
	}

	// A land duplicate does not gain flash.
	g2 := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g2)
	me2 := g2.Seats[g2.Turn.ActiveSeat]
	forest2 := effectstest.PushGraveyardPermanent(me2, "Forest", "Basic Land — Forest", "")
	id2 := effectstest.PushCatalogPermanent(g2, me2.ID, "Nashi, Illusion Gadgeteer", "Legendary Creature — Rat Rogue", f186NashiOracle, false)
	g2.WithWriteLock(func() { g2.EmitEvent(game.Event{Kind: game.EventETB, CardID: id2}) })
	f186Settle(t, g2, me2.ID)
	effectstest.AnswerChooseCards(t, g2, me2.ID, forest2)
	f186Settle(t, g2, me2.ID)
	lands := f186Conjured(me2.Hand, "Forest")
	if len(lands) != 1 {
		t.Fatalf("%d duplicate Forests, want 1", len(lands))
	}
	if c, _ := f186Card(g2, lands[0].InstanceID); slices.Contains(c.PerpetualKeywords, "flash") {
		t.Error("a land duplicate gained flash")
	}
	_ = forest
}

func f186Attach(t *testing.T, g *game.Game, equipment, host uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(equipment, game.TargetRef{Kind: game.TargetCard, ID: host}); err != nil {
			t.Fatalf("attach: %v", err)
		}
	})
}
