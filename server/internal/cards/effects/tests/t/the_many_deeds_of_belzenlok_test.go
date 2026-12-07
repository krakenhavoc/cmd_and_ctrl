package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Many Deeds of Belzenlok (Mystery Booster 2 playtest): each chapter
// exiles up to one target Saga card from a graveyard and copies that card's
// chapter ability of the same number (game/saga_chapter_copy.go).

const (
	manyDeedsOracle      = "db99d574-b082-4383-b7f4-70ae7b2c8a37"
	manyDeedsKorvold     = "bcae7f20-b601-4669-b3a7-c32ed0c6b9d3" // I, II: Treasure; III: target opponent
	manyDeedsEldest      = "44ed4c0c-a012-4895-a547-b04150553bba" // II: each opponent discards; III: reanimate target
	manyDeedsNightDoctor = "a9c1fa95-34a8-42ef-af2f-1394df23cad8" // two chapters only
)

func TestManyDeedsOfBelzenlokIsFull(t *testing.T) {
	s, ok := effects.Lookup(manyDeedsOracle)
	if !ok || s.Completeness != effects.CompletenessFull || len(s.Caveats) != 0 {
		t.Fatalf("registered Full with no caveats: %+v", s)
	}
	n := 0
	for _, tr := range s.Triggered {
		if tr.Chapter > 0 {
			n++
		}
	}
	if n != 3 {
		t.Errorf("%d chapter abilities, want 3", n)
	}
}

// manyDeedsSetup puts the Saga on the battlefield with no lore counter.
func manyDeedsSetup(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	saga := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "The Many Deeds of Belzenlok", TypeLine: "Enchantment — Saga",
		OracleID: manyDeedsOracle, Owner: me.ID, Controller: me.ID,
	})
	return g, me, opp, saga
}

// manyDeedsChapter adds one lore counter, fires that chapter and picks
// `pick` for its target (uuid.Nil: none, the "up to one").
func manyDeedsChapter(t *testing.T, g *game.Game, me *game.Player, saga, pick uuid.UUID) {
	t.Helper()
	var err error
	g.WithWriteLock(func() { err = g.AddCounterByForEffect(me.ID, saga, game.CounterLore, 1) })
	if err != nil {
		t.Fatalf("lore counter: %v", err)
	}
	p := effectstest.PassUntilPickTarget(t, g, me.ID)
	if p == nil {
		t.Fatal("the chapter asks for its target")
	}
	var refs []game.TargetRef
	if pick != uuid.Nil {
		refs = append(refs, game.TargetRef{Kind: game.TargetCard, ID: pick})
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, refs); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
}

// Chapter I exiles Korvold and the Noble Thief from a graveyard and copies
// its chapter I: a Treasure for the Belzenlok controller.
func TestManyDeedsChapterICopiesTheExiledSagasChapterI(t *testing.T) {
	g, me, opp, saga := manyDeedsSetup(t)
	korvold := effectstest.GyCard(opp, "Korvold and the Noble Thief", "Enchantment — Saga", "{3}{R}", manyDeedsKorvold)
	manyDeedsChapter(t, g, me, saga, korvold)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, korvold) {
		t.Fatal("the targeted Saga card is exiled")
	}
	if n := effectstest.B27CountNamed(g, me.ID, "Treasure"); n != 1 {
		t.Errorf("%d Treasures for you, want 1 (Korvold's chapter I, copied)", n)
	}
	if n := effectstest.B27CountNamed(g, opp.ID, "Treasure"); n != 0 {
		t.Errorf("the card's owner got %d Treasures; the copy is yours", n)
	}
}

// Chapter II copies The Eldest Reborn's chapter II: each of YOUR opponents
// discards, and you do not.
func TestManyDeedsChapterIICopiesChapterIIForYou(t *testing.T) {
	g, me, opp, saga := manyDeedsSetup(t)
	eldest := effectstest.GyCard(opp, "The Eldest Reborn", "Enchantment — Saga", "{4}{B}", manyDeedsEldest)
	manyDeedsChapter(t, g, me, saga, uuid.Nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(eldest) {
		t.Fatal("chapter I with no target chosen exiles nothing")
	}
	hands := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		hands[p.ID] = p.Hand.Size()
	}
	manyDeedsChapter(t, g, me, saga, eldest)
	if hands[opp.ID] == 0 {
		t.Fatal("the opponent needs a card in hand for this test")
	}
	for i := 0; i < 32; i++ {
		answered := false
		for _, p := range g.Seats {
			if effectstest.DiscardChoiceFor(g, p.ID) != nil {
				effectstest.DiscardFromHand(t, g, p.ID)
				answered = true
			}
		}
		if answered {
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if !effectstest.InExile(g, eldest) {
		t.Fatal("the targeted Saga card is exiled")
	}
	for _, p := range g.Seats {
		want := hands[p.ID] - 1
		if p.ID == me.ID {
			want = hands[p.ID]
		}
		if hands[p.ID] > 0 && p.Hand.Size() != want {
			t.Errorf("seat %v hand %d → %d, want %d (each of your opponents discards)", p.ID, hands[p.ID], p.Hand.Size(), want)
		}
	}
}

// Chapter III copies The Eldest Reborn's chapter III, and the copy chooses
// its own target as it goes on the stack: the creature card returns under
// your control.
func TestManyDeedsChapterIIICopyChoosesItsOwnTarget(t *testing.T) {
	g, me, opp, saga := manyDeedsSetup(t)
	eldest := effectstest.GyCard(opp, "The Eldest Reborn", "Enchantment — Saga", "{4}{B}", manyDeedsEldest)
	bear := uuid.New()
	opp.Graveyard.PushTop(game.Card{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
	manyDeedsChapter(t, g, me, saga, uuid.Nil)
	effectstest.PassPriorityAroundTable(t, g)
	manyDeedsChapter(t, g, me, saga, uuid.Nil)
	effectstest.PassPriorityAroundTable(t, g)
	manyDeedsChapter(t, g, me, saga, eldest)
	// The copy's own target walk.
	p := effectstest.PassUntilPickTarget(t, g, me.ID)
	if p == nil {
		t.Fatal("the copied chapter III asks for its own target")
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, []game.TargetRef{{Kind: game.TargetCard, ID: bear}}); err != nil {
		t.Fatalf("copy target: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.LookupBattlefield(g, bear)
	if !ok || c.Controller != me.ID {
		t.Fatalf("the creature card returns under your control (on battlefield %v)", ok)
	}
	if !effectstest.InExile(g, eldest) {
		t.Error("the targeted Saga card is exiled")
	}
}

// A Saga card with no chapter III (The Night of the Doctor has two) is
// exiled and nothing is copied.
func TestManyDeedsChapterIIIOfATwoChapterSagaCopiesNothing(t *testing.T) {
	g, me, opp, saga := manyDeedsSetup(t)
	night := effectstest.GyCard(opp, "The Night of the Doctor", "Enchantment — Saga", "{4}{W}{W}", manyDeedsNightDoctor)
	creature := effectstest.SeedBear(g, opp.ID)
	manyDeedsChapter(t, g, me, saga, uuid.Nil)
	effectstest.PassPriorityAroundTable(t, g)
	manyDeedsChapter(t, g, me, saga, uuid.Nil)
	effectstest.PassPriorityAroundTable(t, g)
	manyDeedsChapter(t, g, me, saga, night)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, night) {
		t.Fatal("the targeted Saga card is exiled")
	}
	if _, ok := effectstest.LookupBattlefield(g, creature); !ok {
		t.Error("nothing was copied, yet the creature is gone")
	}
	if !effectstest.StackFullyEmpty(g) {
		t.Error("a copy went on the stack for a chapter the card does not have")
	}
}
