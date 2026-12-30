package aiseat_test

import (
	"context"
	"math/rand/v2"
	"reflect"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

// own_deck_test.go holds ADR 0247 §1's fairness line: the decklist a bot
// seat is told is its own deck and nothing else. No card another seat
// owns, no library order, no token.

// secretDeck is a deck whose every name is one no other test deck uses,
// so a leak of it into another seat's list is visible by name.
func secretDeck(owner uuid.UUID) []game.Card {
	deck := []game.Card{}
	cmdr := game.NewCommander("Secret Commander", owner)
	cmdr.TypeLine = "Legendary Creature — Spy"
	cmdr.ManaCost = "{2}{U}"
	deck = append(deck, cmdr)
	for i := 0; i < 14; i++ {
		c := game.NewCard("Island", owner)
		c.TypeLine = "Basic Land — Island"
		deck = append(deck, c)
	}
	for i := 0; i < 16; i++ {
		c := game.NewCard("Secret Plan", owner)
		c.TypeLine = "Sorcery"
		c.ManaCost = "{3}{U}"
		deck = append(deck, c)
	}
	return deck
}

// newSecretRoom seats monoRedDeck at seat 0 and secretDeck at seat 1.
func newSecretRoom(t *testing.T) *ws.Room {
	t.Helper()
	g := game.NewGame()
	if _, err := g.AddPlayer("Bot0", monoRedDeck(uuid.Nil)); err != nil {
		t.Fatalf("AddPlayer: %v", err)
	}
	if _, err := g.AddPlayer("Bot1", secretDeck(uuid.Nil)); err != nil {
		t.Fatalf("AddPlayer: %v", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(7, 8))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return ws.NewRoom(g, testLogger(), "")
}

var secretNames = map[string]bool{"Secret Commander": true, "Island": true, "Secret Plan": true}

func checkOwnRedDeck(t *testing.T, deck []aiseat.DeckCard) {
	t.Helper()
	want := map[string]aiseat.DeckCard{
		"Bear":           {Name: "Bear", ManaValue: 2, Count: 10},
		"Commander Bear": {Name: "Commander Bear", ManaValue: 3, Count: 1},
		"Lightning Bolt": {Name: "Lightning Bolt", ManaValue: 1, Count: 6},
		"Mountain":       {Name: "Mountain", Land: true, Count: 14},
	}
	if !sort.SliceIsSorted(deck, func(i, j int) bool { return deck[i].Name < deck[j].Name }) {
		t.Errorf("the list is not sorted by name, so it could carry an order: %+v", deck)
	}
	got := map[string]aiseat.DeckCard{}
	for _, d := range deck {
		if secretNames[d.Name] {
			t.Errorf("another seat's card %q reached this seat's decklist", d.Name)
		}
		if _, dup := got[d.Name]; dup {
			t.Errorf("%q is listed twice", d.Name)
		}
		got[d.Name] = d
	}
	if len(got) != len(want) {
		t.Errorf("decklist = %+v, want %+v", deck, want)
	}
	for name, w := range want {
		if !reflect.DeepEqual(got[name], w) {
			t.Errorf("%s = %+v, want %+v", name, got[name], w)
		}
	}
}

// TestOwnDeckOfIsTheSeatsOwnCardsOnly: the list counts every card the
// seat owns wherever it is, and no card another seat owns, even one in
// the seat's own hand; tokens are not part of a deck.
func TestOwnDeckOfIsTheSeatsOwnCardsOnly(t *testing.T) {
	room := newSecretRoom(t)
	g := room.Game
	me, them := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		// One of the other seat's library cards in this seat's hand (a
		// steal), and a token this seat owns on the battlefield.
		stolen := them.Library.Cards[0]
		them.Library.Cards = them.Library.Cards[1:]
		me.Hand.Cards = append(me.Hand.Cards, stolen)
		tok := game.NewCard("Goblin", me.ID)
		tok.TypeLine = "Token Creature — Goblin"
		g.Battlefield.Cards = append(g.Battlefield.Cards, tok)
		// And one of this seat's cards in exile: still its own.
		mine := me.Library.Cards[0]
		me.Library.Cards = me.Library.Cards[1:]
		g.Exile.Cards = append(g.Exile.Cards, mine)
	})
	checkOwnRedDeck(t, aiseat.OwnDeckOf(g, me.ID))
	for _, d := range aiseat.OwnDeckOf(g, them.ID) {
		if !secretNames[d.Name] {
			t.Errorf("seat 1's list holds %q, which it does not own", d.Name)
		}
	}
	if got := aiseat.OwnDeckOf(g, uuid.New()); len(got) != 0 {
		t.Errorf("a seat that is not at the table is told %+v", got)
	}
}

// TestOwnDeckOfDoesNotDependOnLibraryOrder: two shuffles of the same
// deck give the same list, so the list says nothing about the order.
func TestOwnDeckOfDoesNotDependOnLibraryOrder(t *testing.T) {
	a, b := newSecretRoom(t).Game, newSecretRoom(t).Game
	b.WithWriteLock(func() {
		lib := b.Seats[0].Library.Cards
		for i, j := 0, len(lib)-1; i < j; i, j = i+1, j-1 {
			lib[i], lib[j] = lib[j], lib[i]
		}
	})
	da, db := aiseat.OwnDeckOf(a, a.Seats[0].ID), aiseat.OwnDeckOf(b, b.Seats[0].ID)
	if len(da) != len(db) {
		t.Fatalf("%+v != %+v", da, db)
	}
	for i := range da {
		if !reflect.DeepEqual(da[i], db[i]) {
			t.Errorf("entry %d: %+v != %+v", i, da[i], db[i])
		}
	}
}

// deckReader is a scripted policy that records SetOwnDeck.
type deckReader struct {
	scripted
	mu    sync.Mutex
	calls int
	seat  uuid.UUID
	deck  []aiseat.DeckCard
	early bool // SetOwnDeck came after a decision
	dec   int
}

func (d *deckReader) Decide(ctx context.Context, in aiseat.Input) (aiseat.Decision, error) {
	d.mu.Lock()
	d.dec++
	d.mu.Unlock()
	return d.scripted.Decide(ctx, in)
}

func (d *deckReader) SetOwnDeck(seat uuid.UUID, deck []aiseat.DeckCard) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.calls++
	d.seat, d.deck = seat, deck
	d.early = d.dec > 0
}

// wrapped is a wrapper policy, as rules.Filter and model.Policy are.
type wrapped struct{ inner aiseat.Policy }

func (w wrapped) Name() string { return "wrapped" }
func (w wrapped) Decide(ctx context.Context, in aiseat.Input) (aiseat.Decision, error) {
	return w.inner.Decide(ctx, in)
}
func (w wrapped) Unwrap() aiseat.Policy { return w.inner }

// TestRunnerTellsThePolicyItsOwnDeckOnce: through a wrapper, before its
// first decision, once, with its own seat and its own cards only.
func TestRunnerTellsThePolicyItsOwnDeckOnce(t *testing.T) {
	room := newSecretRoom(t)
	g := room.Game
	bot := g.Seats[0]
	pol := &deckReader{scripted: scripted{prefer: []string{"Keep"}}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	startBot(t, ctx, room, bot.ID, wrapped{inner: pol}, aiseat.Config{MaxThink: time.Second}, nil, testLogger())
	waitFor(t, "a decision", func() bool {
		pol.mu.Lock()
		defer pol.mu.Unlock()
		return pol.dec >= 1
	})
	waitFor(t, "the hand kept", func() bool { return handKept(g, bot.ID) })
	pol.mu.Lock()
	defer pol.mu.Unlock()
	if pol.calls != 1 {
		t.Fatalf("SetOwnDeck called %d times, want 1", pol.calls)
	}
	if pol.early {
		t.Errorf("SetOwnDeck came after the first decision")
	}
	if pol.seat != bot.ID {
		t.Errorf("told seat %s, want %s", pol.seat, bot.ID)
	}
	checkOwnRedDeck(t, pol.deck)
}

// TestOwnDeckOfMarksTheSeatsWipes (#8470): a card of the seat's own deck
// whose catalog row declares a board sweep is a Wipe; a sweep of
// attacking creatures only (Aetherize) and a plain card are not, and a
// wipe another seat owns, even one in this seat's library, is not listed.
func TestOwnDeckOfMarksTheSeatsWipes(t *testing.T) {
	const (
		oracleDayOfJudgment = "d057289d-5e28-43d5-8ff3-4a1bc723477d"
		oracleAetherize     = "7c779721-cd1b-4696-9ae9-68ccc284ed2a"
	)
	room := newSecretRoom(t)
	g := room.Game
	me, them := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		doj := game.NewCard("Day of Judgment", me.ID)
		doj.OracleID, doj.TypeLine, doj.ManaCost = oracleDayOfJudgment, "Sorcery", "{2}{W}{W}"
		aeth := game.NewCard("Aetherize", me.ID)
		aeth.OracleID, aeth.TypeLine, aeth.ManaCost = oracleAetherize, "Instant", "{3}{U}"
		theirs := game.NewCard("Their Day of Judgment", them.ID)
		theirs.OracleID, theirs.TypeLine, theirs.ManaCost = oracleDayOfJudgment, "Sorcery", "{2}{W}{W}"
		me.Library.Cards = append(me.Library.Cards, doj, aeth, theirs)
	})
	got := map[string]aiseat.DeckCard{}
	for _, d := range aiseat.OwnDeckOf(g, me.ID) {
		got[d.Name] = d
	}
	if !got["Day of Judgment"].Wipe {
		t.Errorf("Day of Judgment = %+v, want a Wipe", got["Day of Judgment"])
	}
	if got["Aetherize"].Wipe {
		t.Errorf("Aetherize (attacking creatures only) = %+v, want no Wipe", got["Aetherize"])
	}
	if got["Bear"].Wipe || got["Mountain"].Wipe {
		t.Errorf("a plain card is a Wipe: %+v %+v", got["Bear"], got["Mountain"])
	}
	if _, leak := got["Their Day of Judgment"]; leak {
		t.Errorf("another seat's wipe in this seat's library reached its list")
	}
}

// TestOwnDeckOfCarriesPrintedMiracleCosts (#9590): a card whose catalog
// row prints miracle carries its cost, and a card without one carries "".
func TestOwnDeckOfCarriesPrintedMiracleCosts(t *testing.T) {
	const oracleTerminus = "3dd196b6-a85a-4e3e-bb57-ec34241f8117"
	room := newSecretRoom(t)
	g := room.Game
	me := g.Seats[0]
	g.WithWriteLock(func() {
		term := game.NewCard("Terminus", me.ID)
		term.OracleID, term.TypeLine, term.ManaCost = oracleTerminus, "Sorcery", "{4}{W}{W}"
		me.Library.Cards = append(me.Library.Cards, term)
	})
	got := map[string]aiseat.DeckCard{}
	for _, d := range aiseat.OwnDeckOf(g, me.ID) {
		got[d.Name] = d
	}
	if got["Terminus"].Miracle != "{W}" {
		t.Errorf("Terminus = %+v, want Miracle {W}", got["Terminus"])
	}
	if got["Bear"].Miracle != "" {
		t.Errorf("a plain card carries a miracle: %+v", got["Bear"])
	}
}

// TestOwnDeckOfCarriesGrantedMiracleCosts (#9590): Aminatou, Veil Piercer
// in the seat's own deck gives each enchantment card of it miracle at its
// mana cost less {4}; a creature gets none, and another seat's Aminatou
// grants nothing to this seat's list.
func TestOwnDeckOfCarriesGrantedMiracleCosts(t *testing.T) {
	const oracleAminatou = "bf45f5ee-4d5f-4920-b612-b5492c2f035d"
	room := newSecretRoom(t)
	g := room.Game
	me, them := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		ami := game.NewCard("Aminatou, Veil Piercer", me.ID)
		ami.OracleID, ami.TypeLine, ami.ManaCost = oracleAminatou, "Legendary Creature — Human Wizard", "{1}{W}{U}{B}"
		arch := game.NewCard("Archetype of Imagination", me.ID)
		arch.TypeLine, arch.ManaCost = "Enchantment Creature — Human Wizard", "{4}{U}{U}"
		me.Library.Cards = append(me.Library.Cards, ami, arch)
		theirs := game.NewCard("Aminatou, Veil Piercer", them.ID)
		theirs.OracleID, theirs.TypeLine, theirs.ManaCost = oracleAminatou, "Legendary Creature — Human Wizard", "{1}{W}{U}{B}"
		them.Library.Cards = append(them.Library.Cards, theirs)
	})
	got := map[string]aiseat.DeckCard{}
	for _, d := range aiseat.OwnDeckOf(g, me.ID) {
		got[d.Name] = d
	}
	if c := got["Archetype of Imagination"].MiracleBy["Aminatou, Veil Piercer"]; c != "{U}{U}" {
		t.Errorf("Archetype of Imagination = %+v, want miracle {U}{U} by Aminatou", got["Archetype of Imagination"])
	}
	if got["Bear"].MiracleBy != nil {
		t.Errorf("a creature carries a granted miracle: %+v", got["Bear"])
	}
	for _, d := range aiseat.OwnDeckOf(g, them.ID) {
		if d.MiracleBy != nil {
			t.Errorf("the other seat's %s is granted a miracle by a list that has no enchantment: %+v", d.Name, d)
		}
	}
}

// TestOwnDeckOfMarksTheSeatsAnyCardTutors (#8588): a card whose catalog
// row declares a search for any card is TutorsAnyCard; a tutor whose
// search names a card type (Mystical Tutor) is not, and another seat's
// tutor is not listed.
func TestOwnDeckOfMarksTheSeatsAnyCardTutors(t *testing.T) {
	const (
		oracleDemonicTutor  = "82004860-e589-4e38-8d61-8c0210e4ea39"
		oracleMysticalTutor = "fb81f95c-70f8-4eb7-8d15-15d0ae23ec03"
	)
	room := newSecretRoom(t)
	g := room.Game
	me, them := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		dt := game.NewCard("Demonic Tutor", me.ID)
		dt.OracleID, dt.TypeLine, dt.ManaCost = oracleDemonicTutor, "Sorcery", "{1}{B}"
		mt := game.NewCard("Mystical Tutor", me.ID)
		mt.OracleID, mt.TypeLine, mt.ManaCost = oracleMysticalTutor, "Instant", "{U}"
		theirs := game.NewCard("Their Demonic Tutor", them.ID)
		theirs.OracleID, theirs.TypeLine, theirs.ManaCost = oracleDemonicTutor, "Sorcery", "{1}{B}"
		me.Library.Cards = append(me.Library.Cards, dt, mt, theirs)
	})
	got := map[string]aiseat.DeckCard{}
	for _, d := range aiseat.OwnDeckOf(g, me.ID) {
		got[d.Name] = d
	}
	if !got["Demonic Tutor"].TutorsAnyCard {
		t.Errorf("Demonic Tutor = %+v, want TutorsAnyCard", got["Demonic Tutor"])
	}
	if got["Mystical Tutor"].TutorsAnyCard {
		t.Errorf("Mystical Tutor (instant or sorcery only) = %+v, want no TutorsAnyCard", got["Mystical Tutor"])
	}
	if _, leak := got["Their Demonic Tutor"]; leak {
		t.Errorf("another seat's tutor in this seat's library reached its list")
	}
}

// TestOwnDeckOfMarksWhatTheSeatsSpellsReturn (#8549): a creature one of the
// seat's own reanimation spells would take carries its printed body and
// those spells' names. Persist takes no legendary creature, a creature no
// spell returns is not marked, and another seat's creature and spell name
// nothing.
func TestOwnDeckOfMarksWhatTheSeatsSpellsReturn(t *testing.T) {
	const (
		oraclePersist = "367d4cf2-270f-4236-af10-7d5e8ea8c9fe"
		oracleRites   = "d48e1545-7997-45ed-83a1-aee45b3d3d20"
	)
	list := func(t *testing.T, spells func(me, them uuid.UUID) []game.Card) map[string]aiseat.DeckCard {
		room := newSecretRoom(t)
		g := room.Game
		me, them := g.Seats[0], g.Seats[1]
		g.WithWriteLock(func() {
			wurm := game.NewCard("Big Wurm", me.ID)
			wurm.TypeLine, wurm.ManaCost, wurm.Power, wurm.Toughness, wurm.Keywords = "Creature — Wurm", "{7}", 6, 5, []string{"trample"}
			king := game.NewCard("Old King", me.ID)
			king.TypeLine, king.ManaCost, king.Power, king.Toughness = "Legendary Creature — Human", "{6}", 7, 7
			theirs := game.NewCard("Their Wurm", them.ID)
			theirs.TypeLine, theirs.ManaCost, theirs.Power, theirs.Toughness = "Creature — Wurm", "{7}", 6, 6
			me.Library.Cards = append(me.Library.Cards, wurm, king, theirs)
			me.Library.Cards = append(me.Library.Cards, spells(me.ID, them.ID)...)
		})
		got := map[string]aiseat.DeckCard{}
		for _, d := range aiseat.OwnDeckOf(g, me.ID) {
			got[d.Name] = d
		}
		if _, leak := got["Their Wurm"]; leak {
			t.Error("another seat's creature reached this seat's list")
		}
		return got
	}
	spell := func(name, oracle string, owner uuid.UUID) game.Card {
		c := game.NewCard(name, owner)
		c.OracleID, c.TypeLine, c.ManaCost = oracle, "Sorcery", "{1}{B}"
		return c
	}

	got := list(t, func(me, _ uuid.UUID) []game.Card {
		return []game.Card{spell("Persist", oraclePersist, me), spell("Unburial Rites", oracleRites, me)}
	})
	wurm := aiseat.DeckCard{Name: "Big Wurm", ManaValue: 7, Creature: true, Power: 6, Toughness: 5, Keywords: []string{"trample"},
		ReturnedBy: []string{"Persist", "Unburial Rites"}, Count: 1}
	if !reflect.DeepEqual(got["Big Wurm"], wurm) {
		t.Errorf("Big Wurm = %+v, want %+v", got["Big Wurm"], wurm)
	}
	if k := got["Old King"]; !reflect.DeepEqual(k.ReturnedBy, []string{"Unburial Rites"}) {
		t.Errorf("Old King is returned by %v, want Unburial Rites alone", k.ReturnedBy)
	}

	got = list(t, func(_, them uuid.UUID) []game.Card { return []game.Card{spell("Unburial Rites", oracleRites, them)} })
	if w := got["Big Wurm"]; w.Creature || w.ReturnedBy != nil {
		t.Errorf("with only another seat's Unburial Rites, Big Wurm = %+v, want nothing marked", w)
	}
}

// deckWatch is an observer that records the told decklist and whether it
// came before the seat's first window (#9968).
type deckWatch struct {
	mu      sync.Mutex
	windows int
	decks   int
	late    bool
	game    uuid.UUID
	seat    uuid.UUID
	deck    []aiseat.DeckCard
}

func (w *deckWatch) Observe(aiseat.DecisionEvent) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.windows++
}

func (w *deckWatch) ObserveOwnDeck(game, seat uuid.UUID, deck []aiseat.DeckCard) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.decks++
	w.late = w.windows > 0
	w.game, w.seat, w.deck = game, seat, deck
}

// TestRunnerRecordsTheToldDeckOnce9968: the observer is handed the list
// the policy was told, once, before the seat's first window; a policy
// that is told no list has none recorded.
func TestRunnerRecordsTheToldDeckOnce9968(t *testing.T) {
	for _, reads := range []bool{true, false} {
		room := newSecretRoom(t)
		g := room.Game
		bot := g.Seats[0]
		sc := &scripted{prefer: []string{"Keep"}}
		var pol aiseat.Policy = sc
		var reader *deckReader
		if reads {
			reader = &deckReader{scripted: scripted{prefer: []string{"Keep"}}}
			pol = wrapped{inner: reader}
		}
		watch := &deckWatch{}
		ctx, cancel := context.WithCancel(context.Background())
		startBot(t, ctx, room, bot.ID, pol, aiseat.Config{MaxThink: time.Second, Observer: watch}, nil, testLogger())
		waitFor(t, "a window observed", func() bool {
			watch.mu.Lock()
			defer watch.mu.Unlock()
			return watch.windows >= 1
		})
		waitFor(t, "the hand kept", func() bool { return handKept(g, bot.ID) })
		cancel()
		watch.mu.Lock()
		if !reads {
			if watch.decks != 0 {
				t.Errorf("a policy told no list: %d own-deck records, want 0", watch.decks)
			}
			watch.mu.Unlock()
			continue
		}
		if watch.decks != 1 {
			t.Fatalf("%d own-deck records, want 1", watch.decks)
		}
		if watch.late {
			t.Errorf("the own-deck record came after the seat's first window")
		}
		if watch.game != room.ID() || watch.seat != bot.ID {
			t.Errorf("recorded game %s seat %s, want %s %s", watch.game, watch.seat, room.ID(), bot.ID)
		}
		checkOwnRedDeck(t, watch.deck)
		reader.mu.Lock()
		if !reflect.DeepEqual(reader.deck, watch.deck) {
			t.Errorf("recorded %+v, the policy was told %+v", watch.deck, reader.deck)
		}
		reader.mu.Unlock()
		watch.mu.Unlock()
	}
}

// TestOwnDeckOfCarriesTheSeatsEntersSelfMills (#10201): a card whose own
// enters row declares a self-mill carries it, read off the catalog row as
// a wipe is, so a cast from exile, where the view shows no rows, still
// reads it. A card with no such row carries none.
func TestOwnDeckOfCarriesTheSeatsEntersSelfMills(t *testing.T) {
	const (
		oracleDeadbridgeChant = "506667b1-7922-4959-a5b3-0f8abe8c3615"
		oracleDemonicTutor    = "82004860-e589-4e38-8d61-8c0210e4ea39"
	)
	room := newSecretRoom(t)
	g := room.Game
	me := g.Seats[0]
	g.WithWriteLock(func() {
		dc := game.NewCard("Deadbridge Chant", me.ID)
		dc.OracleID, dc.TypeLine, dc.ManaCost = oracleDeadbridgeChant, "Enchantment", "{4}{B}{G}"
		dt := game.NewCard("Demonic Tutor", me.ID)
		dt.OracleID, dt.TypeLine, dt.ManaCost = oracleDemonicTutor, "Sorcery", "{1}{B}"
		g.Exile.Cards = append(g.Exile.Cards, dc)
		me.Library.Cards = append(me.Library.Cards, dt)
	})
	got := map[string]aiseat.DeckCard{}
	for _, d := range aiseat.OwnDeckOf(g, me.ID) {
		got[d.Name] = d
	}
	if d := got["Deadbridge Chant"]; d.EntersSelfMills != 10 || d.RecurringSelfMills != 0 {
		t.Errorf("Deadbridge Chant = %+v, want EntersSelfMills 10 and no recurring mill", d)
	}
	if d := got["Demonic Tutor"]; d.EntersSelfMills != 0 || d.RecurringSelfMills != 0 {
		t.Errorf("Demonic Tutor = %+v, want no self-mill", d)
	}
}
