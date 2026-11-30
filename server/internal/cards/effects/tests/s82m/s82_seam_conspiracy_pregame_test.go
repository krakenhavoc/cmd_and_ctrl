package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_conspiracy_pregame_test.go — the S82 conspiracy-pregame seam
// (#5458; ADR 0227's 2026-11-30 amendment): Emissary's Ploy, Sovereign's
// Realm, Worldknit, Backup Plan and Advantageous Proclamation, each played
// from the real catalog entry through the engine. Advantageous Proclamation's
// deck-size rule and Sovereign's Realm's "can't have basic land cards" are the
// lobby's deck checker's (internal/deck/conspiracy_deck_test.go).
//
//	315.5a Abilities of conspiracy cards may affect the start-of-game
//	       procedure.

const (
	seamPloy         = "88e936c3-cab9-430f-baa1-930ff557cbf6"
	seamRealm        = "c100a597-8186-4b07-b34a-e1eca2146838"
	seamWorldknit    = "652f6d90-b158-4f9b-a15e-3e677905331d"
	seamBackupPlan   = "6f14f61f-e533-4541-b861-4dbaf0d88833"
	seamProclamation = "86373537-7424-416a-8d89-cc38f6538458"
)

func TestSeamConspiracyPregameEveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		seamPloy: "Emissary's Ploy", seamRealm: "Sovereign's Realm", seamWorldknit: "Worldknit",
		seamBackupPlan: "Backup Plan", seamProclamation: "Advantageous Proclamation",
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

func seamOptionPick(t *testing.T, g *game.Game, chooser uuid.UUID) *game.PendingChoice {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceOptionPick && c.Chooser == chooser {
			return c
		}
	}
	t.Fatal("no option pick is open")
	return nil
}

func seamSideCard(name, typeLine string) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, IsSideboard: true}
}

func seamConspiracy(t *testing.T, g *game.Game, p *game.Player, name string) game.Card {
	t.Helper()
	for _, c := range g.ConspiraciesOf(p.ID) {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("%s is not in the command zone", name)
	return game.Card{}
}

// --- Emissary's Ploy -----------------------------------------------------------

// "Before drawing your opening hand, choose 1, 2, or 3. You may spend mana as
// though it were mana of any color to cast creature spells with mana value
// equal to the chosen number."
func TestSeamEmissarysPloyChoosesBeforeTheDealAndWidensThatManaValue(t *testing.T) {
	g := oldB360Table(t, map[int][]game.Card{0: {oldB360Card("Emissary's Ploy", seamPloy)}})
	me := g.Seats[0]
	if me.Hand.Size() != 0 {
		t.Fatal("a hand was dealt before the number was chosen")
	}
	pick := seamOptionPick(t, g, me.ID)
	if err := g.ResolveOptionPick(pick.ID, me.ID, 1); err != nil { // 2
		t.Fatalf("choose 2: %v", err)
	}
	if got := seamConspiracy(t, g, me, "Emissary's Ploy").ChosenNumber; got != 2 {
		t.Fatalf("chosen number %d, want 2", got)
	}
	oldB360Begin(t, g)
	// Mana value 3 with red mana only: not covered.
	big := effectstest.HandSpell(me, "Big Bear", "Creature — Bear", "{2}{G}")
	effectstest.FillPoolColored(me, "R", 3)
	if err := g.CastSpell(me.ID, big, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("a mana value 3 creature was cast with red mana under the number 2")
	}
	// A noncreature spell of mana value 2: not covered.
	growth := effectstest.HandSpell(me, "Green Trick", "Instant", "{1}{G}")
	if err := g.CastSpell(me.ID, growth, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("a noncreature spell was cast with red mana")
	}
	// Mana value 2 creature: red pays its {G}.
	bear := effectstest.HandSpell(me, "Grizzly Bears", "Creature — Bear", "{1}{G}")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast a mana value 2 creature with red mana: %v", err)
	}
}

// --- Sovereign's Realm ---------------------------------------------------------

// "your starting hand size is five" / "Exile a card from your hand: This turn,
// you may play basic lands from outside the game." / "Basic lands you control
// have "{T}: Add one mana of any color.""
func TestSeamSovereignsRealmHandOfFiveBasicsFromOutsideAndAnyColor(t *testing.T) {
	forest := seamSideCard("Forest", "Basic Land — Forest")
	g := oldB360Table(t, map[int][]game.Card{0: {oldB360Card("Sovereign's Realm", seamRealm), forest}})
	me := g.Seats[0]
	if me.Hand.Size() != 5 {
		t.Fatalf("opening hand %d, want the starting hand size 5", me.Hand.Size())
	}
	oldB360Begin(t, g)
	var forestID uuid.UUID
	for _, c := range me.SideboardCards() {
		if c.Name == "Forest" {
			forestID = c.InstanceID
		}
	}
	// Not yet: nothing lets the land in.
	if err := g.CastSpell(me.ID, forestID, game.CastSpellParams{FromZone: "outside", Strict: true}); err == nil {
		t.Fatal("a basic land was played from outside the game before the ability")
	}
	realm := seamConspiracy(t, g, me, "Sovereign's Realm")
	// The cost: a card from your hand. With none named, it is refused.
	if err := g.ActivateCatalogAbility(me.ID, realm.InstanceID, 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("the ability was activated without exiling a card")
	}
	pitch := me.Hand.Cards[0].InstanceID
	if err := g.ActivateCatalogAbility(me.ID, realm.InstanceID, 0, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{pitch}}); err != nil {
		t.Fatalf("activate from the command zone: %v", err)
	}
	if !g.Exile.Contains(pitch) {
		t.Error("the exiled card is not in exile")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.CastSpell(me.ID, forestID, game.CastSpellParams{FromZone: "outside", Strict: true}); err != nil {
		t.Fatalf("play the basic land from outside the game: %v", err)
	}
	if n := effectstest.GrantedManaRowsOf(g, forestID); n != 1 {
		t.Errorf("the basic land has %d granted mana rows, want 1", n)
	}
	nonbasic := effectstest.GaPut(g, me.ID, "Nonbasic", "Land", "")
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	if n := effectstest.GrantedManaRowsOf(g, nonbasic); n != 0 {
		t.Errorf("a nonbasic land has %d granted rows", n)
	}
}

// --- Worldknit -----------------------------------------------------------------

// "As long as every card in your card pool started the game in your library or
// in the command zone, lands you control have "{T}: Add one mana of any
// color."" The card pool is the submitted deck (the owner's decision).
func TestSeamWorldknitGrantsOnlyWhileThePoolStartedInTheGame(t *testing.T) {
	g := oldB360Table(t, map[int][]game.Card{0: {oldB360Card("Worldknit", seamWorldknit)}})
	me := g.Seats[0]
	oldB360Begin(t, g)
	land := effectstest.GaPut(g, me.ID, "Plain Land", "Land", "")
	oppLand := effectstest.GaPut(g, g.Seats[1].ID, "Their Land", "Land", "")
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	if n := effectstest.GrantedManaRowsOf(g, land); n != 1 {
		t.Errorf("your land has %d granted rows, want 1", n)
	}
	if n := effectstest.GrantedManaRowsOf(g, oppLand); n != 0 {
		t.Errorf("an opponent's land has %d granted rows", n)
	}

	// A sideboard card that is not a conspiracy started outside the game.
	g2 := oldB360Table(t, map[int][]game.Card{0: {oldB360Card("Worldknit", seamWorldknit), seamSideCard("Wished Bolt", "Instant")}})
	me2 := g2.Seats[0]
	oldB360Begin(t, g2)
	land2 := effectstest.GaPut(g2, me2.ID, "Plain Land", "Land", "")
	g2.WithWriteLock(func() { g2.RecomputeLayersIfStaleLocked() })
	if n := effectstest.GrantedManaRowsOf(g2, land2); n != 0 {
		t.Errorf("with a card that started outside the game, your land has %d granted rows", n)
	}
}

// --- Backup Plan ---------------------------------------------------------------

// "Draw an additional hand of seven cards as the game begins. Before taking
// mulligans, shuffle all but one of your hands into your library."
func TestSeamBackupPlanKeepsOneOfTwoHands(t *testing.T) {
	g := oldB360Table(t, map[int][]game.Card{0: {oldB360Card("Backup Plan", seamBackupPlan)}})
	me := g.Seats[0]
	if me.Hand.Size() != 14 {
		t.Fatalf("hand %d, want two hands of seven", me.Hand.Size())
	}
	pick := seamOptionPick(t, g, me.ID)
	if len(pick.PickOptions) != 2 {
		t.Fatalf("%d hands offered, want 2", len(pick.PickOptions))
	}
	kept := append([]uuid.UUID(nil), pick.PickOptions[0].Cards...)
	if err := g.KeepHand(me.ID); err == nil {
		t.Error("a hand was kept before choosing among the hands")
	}
	if err := g.ResolveOptionPick(pick.ID, me.ID, 0); err != nil {
		t.Fatalf("keep the first hand: %v", err)
	}
	if me.Hand.Size() != 7 {
		t.Fatalf("hand %d after choosing, want 7", me.Hand.Size())
	}
	for _, id := range kept {
		if !me.Hand.Contains(id) {
			t.Error("a card of the kept hand left it")
		}
	}
	oldB360Begin(t, g)
}

// --- Advantageous Proclamation -------------------------------------------------

// "Your minimum deck size is reduced by five." Nothing in the game: it goes into
// the command zone face up and changes no hand.
func TestSeamAdvantageousProclamationIsAFaceUpConspiracyThatChangesNoHand(t *testing.T) {
	g := oldB360Table(t, map[int][]game.Card{0: {oldB360Card("Advantageous Proclamation", seamProclamation)}})
	me := g.Seats[0]
	if c := seamConspiracy(t, g, me, "Advantageous Proclamation"); c.FaceDown {
		t.Error("it went in face down")
	}
	if me.Hand.Size() != game.OpeningHandSize {
		t.Errorf("hand %d, want %d", me.Hand.Size(), game.OpeningHandSize)
	}
}
