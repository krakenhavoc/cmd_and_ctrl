package game

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
)

// type_equivalence_test.go — S82 seam S10-02 (#6479): a commander's "choose two
// creature types ... treat those two types like they're the same among your
// creatures and creature cards everywhere" (type_equivalence.go).

const (
	s1002General = "test-s1002-general"
	s1002Plain   = "test-s1002-plain"
)

func s1002Catalog(t *testing.T) {
	t.Helper()
	withCatalogDefs(t, map[string]*CardDef{
		s1002General: {Pregame: &ConspiracyPregame{CommanderTypeEquivalence: true}},
		s1002Plain:   {},
	})
}

// s1002Game starts a two-seat game whose seat 0 commander carries `key`; with
// inLibrary, the card carrying it is a library card instead and seat 0's
// commander is plain.
func s1002Game(t *testing.T, key string, inLibrary bool) *Game {
	t.Helper()
	g := NewGame()
	for i := range 2 {
		deck := buildTestDeck(fmt.Sprintf("Commander %d", i+1))
		if i == 0 {
			if inLibrary {
				deck[1].OracleID = key
			} else {
				deck[0].OracleID = key
			}
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(3, 4))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g
}

// s1002Choose answers the open type prompt of `p` with `word`.
func s1002Choose(t *testing.T, g *Game, p *Player, word string) {
	t.Helper()
	pick := openTypePrompt(g, p.ID)
	if pick == nil {
		t.Fatalf("no creature-type prompt open for seat %d", p.Seat)
	}
	if err := g.ResolveCreatureTypeChoice(pick.ID, p.ID, word); err != nil {
		t.Fatalf("ResolveCreatureTypeChoice(%q): %v", word, err)
	}
}

// s1002Equivalent starts the game and makes seat 0's Elf and Goblin the same.
func s1002Equivalent(t *testing.T) *Game {
	t.Helper()
	s1002Catalog(t)
	g := s1002Game(t, s1002General, false)
	me := g.Seats[0]
	s1002Choose(t, g, me, "elf")
	s1002Choose(t, g, me, "Goblin")
	return g
}

func s1002Recompute(g *Game) {
	g.WithWriteLock(func() {
		g.layerVersion.Add(1)
		g.recomputeLayersLocked()
	})
}

// The deal waits for both types; the second may not be the first; the record
// is the canonical pair, and the hands are dealt once it is complete.
func TestS1002TheChoiceHoldsTheDealAndIsRecorded(t *testing.T) {
	s1002Catalog(t)
	g := s1002Game(t, s1002General, false)
	me, opp := g.Seats[0], g.Seats[1]
	if openTypePrompt(g, opp.ID) != nil {
		t.Error("the seat with a plain commander was asked")
	}
	if me.Hand.Size() != 0 || g.PendingDealSeat == nil {
		t.Fatalf("a hand was dealt (%d) before the types were chosen", me.Hand.Size())
	}
	s1002Choose(t, g, me, "elf")
	if me.Hand.Size() != 0 {
		t.Fatal("the deal went on after only one type")
	}
	pick := openTypePrompt(g, me.ID)
	if pick == nil {
		t.Fatal("no prompt for the second type")
	}
	if err := g.ResolveCreatureTypeChoice(pick.ID, me.ID, "Elf"); err == nil {
		t.Error("the second type may not be the first")
	}
	s1002Choose(t, g, me, "goblin")
	if me.Hand.Size() != OpeningHandSize || opp.Hand.Size() != OpeningHandSize {
		t.Errorf("hands %d and %d after the answers, want %d", me.Hand.Size(), opp.Hand.Size(), OpeningHandSize)
	}
	got := TypeEquivalencesOf(me)
	if len(got) != 1 || got[0].A != "Elf" || got[0].B != "Goblin" {
		t.Errorf("record %+v, want Elf ~ Goblin", got)
	}
	if len(TypeEquivalencesOf(opp)) != 0 {
		t.Error("the opponent has a record")
	}
}

// "if this creature is your commander": the same card in the library asks
// nothing, and the hands are dealt at once.
func TestS1002OnlyACommanderAsks(t *testing.T) {
	s1002Catalog(t)
	g := s1002Game(t, s1002General, true)
	for _, p := range g.Seats {
		if openTypePrompt(g, p.ID) != nil {
			t.Errorf("seat %d was asked", p.Seat)
		}
		if p.Hand.Size() != OpeningHandSize {
			t.Errorf("seat %d hand %d, want %d", p.Seat, p.Hand.Size(), OpeningHandSize)
		}
	}
}

// On the battlefield: the player's creatures of either type are of both, both
// ways; an opponent's are not; a noncreature permanent of the type is not
// ("among your creatures"); a creature of neither type gains nothing.
func TestS1002TheBattlefieldReadsTheEquivalence(t *testing.T) {
	g := s1002Equivalent(t)
	me, opp := g.Seats[0], g.Seats[1]
	elf := pushTyped(t, g, me, "Llanowar Elves", "Creature — Elf Druid", "", 1, 1)
	gob := pushTyped(t, g, me, "Goblin Piker", "Creature — Goblin Warrior", "", 2, 1)
	bear := pushTyped(t, g, me, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	oppElf := pushTyped(t, g, opp, "Elvish Mystic", "Creature — Elf Druid", "", 1, 1)
	kindred := pushTyped(t, g, me, "Elvish Tribal Thing", "Kindred Enchantment — Elf", "", 0, 0)
	s1002Recompute(g)
	check := func(id uuid.UUID, sub string, want bool) {
		t.Helper()
		var c *Card
		g.WithWriteLock(func() { c = findBattlefieldCard(g, id) })
		if got := c.HasSubtype(sub); got != want {
			t.Errorf("%s HasSubtype(%s) = %v, want %v", c.Name, sub, got, want)
		}
	}
	check(elf, "Goblin", true)
	check(elf, "Druid", true)
	check(gob, "Elf", true)
	check(bear, "Elf", false)
	check(bear, "Goblin", false)
	check(oppElf, "Goblin", false)
	check(kindred, "Goblin", false)
}

// Off the battlefield: the player's creature cards in a hand, a library and a
// graveyard read it; an opponent's do not; a card that changes zones keeps
// reading it.
func TestS1002CreatureCardsEverywhereReadTheEquivalence(t *testing.T) {
	g := s1002Equivalent(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := NewCard("Goblin Card", me.ID)
	mine.TypeLine = "Creature — Goblin"
	theirs := NewCard("Their Goblin", opp.ID)
	theirs.TypeLine = "Creature — Goblin"
	lib := NewCard("Library Elf", me.ID)
	lib.TypeLine = "Creature — Elf"
	g.WithWriteLock(func() {
		me.Hand.PushTop(mine)
		opp.Hand.PushTop(theirs)
		me.Library.PushTop(lib)
	})
	s1002Recompute(g)
	read := func(id uuid.UUID, sub string) bool {
		var ok bool
		g.WithWriteLock(func() { ok = g.findCardByIDLocked(id).HasSubtype(sub) })
		return ok
	}
	if !read(mine.InstanceID, "Elf") {
		t.Error("my Goblin card in hand is not an Elf")
	}
	if !read(lib.InstanceID, "Goblin") {
		t.Error("my Elf card in the library is not a Goblin")
	}
	if read(theirs.InstanceID, "Elf") {
		t.Error("the opponent's Goblin card is an Elf")
	}
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneHand, Owner: me.ID}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, mine.InstanceID); err != nil {
		t.Fatalf("MoveCardByID: %v", err)
	}
	s1002Recompute(g)
	if !read(mine.InstanceID, "Elf") {
		t.Error("my Goblin card in the graveyard is not an Elf")
	}
}

// The open prompt is a restore point, and the record survives a snapshot.
func TestS1002TheChoiceAndTheRecordSurviveARestore(t *testing.T) {
	s1002Catalog(t)
	g := s1002Game(t, s1002General, false)
	me := g.Seats[0]
	s1002Choose(t, g, me, "Elf")
	restored := strictRestoreMidPrompt(t, g)
	rme := restored.Seats[0]
	s1002Choose(t, restored, rme, "Goblin")
	if rme.Hand.Size() != OpeningHandSize {
		t.Errorf("restored hand %d, want %d", rme.Hand.Size(), OpeningHandSize)
	}
	again := strictRestoreMidPrompt(t, restored)
	got := TypeEquivalencesOf(again.Seats[0])
	if len(got) != 1 || got[0].A != "Elf" || got[0].B != "Goblin" {
		t.Errorf("restored record %+v, want Elf ~ Goblin", got)
	}
}

// Two records chain, and a changeling gains nothing it lacked.
func TestS1002RecordsChain(t *testing.T) {
	ch := &Characteristic{Subtypes: []string{"Elf"}}
	if !addEquivalentSubtypes(ch, []TypeEquivalence{{A: "Goblin", B: "Wizard"}, {A: "Elf", B: "Goblin"}}) {
		t.Fatal("nothing added")
	}
	if !typeListHas(ch.Subtypes, "Goblin") || !typeListHas(ch.Subtypes, "Wizard") {
		t.Errorf("subtypes %v, want Elf, Goblin and Wizard", ch.Subtypes)
	}
	all := &Characteristic{AllCreatureTypes: true}
	if addEquivalentSubtypes(all, []TypeEquivalence{{A: "Elf", B: "Goblin"}}) {
		t.Error("a changeling was given a type")
	}
	if addEquivalentSubtypes(&Characteristic{Subtypes: []string{"Elf"}}, []TypeEquivalence{{A: "Elf"}}) {
		t.Error("a half-made record added a type")
	}
}
