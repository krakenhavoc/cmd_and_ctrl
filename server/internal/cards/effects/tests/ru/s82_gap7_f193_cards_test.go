package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f193_cards_test.go — S82 GAP7 batch f193 (#6479): seam S7-16,
// actualize ("whenever you cast a spell that isn't from your starting deck")
// and empower Jace, on Crux of the Theory, Jace's Saga and Willbound Quill.

const (
	f193OracleCrux  = "9affc6ea-ee6b-46e4-9623-f90e7f5bf451"
	f193OracleSaga  = "7b313878-37fc-4bd1-9614-83e27e982e0f"
	f193OracleQuill = "d9451fb3-b846-4a19-815b-4f696a627e99"
	// Protege's Awakening: "Empower Jace 6. Draw a card." A catalog sorcery
	// with no target, so a copy of it is easy to count.
	f193OracleAwakening = "07617648-6490-4719-acec-7705671f7e01"
)

func TestF193EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f193OracleCrux: "Crux of the Theory", f193OracleSaga: "Jace's Saga", f193OracleQuill: "Willbound Quill",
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

// f193CastFromHand puts a card in p's hand and casts it with no target. A
// conjured card is not from p's starting deck.
func f193CastFromHand(t *testing.T, g *game.Game, p *game.Player, name, typeLine, oracle string, conjured bool) uuid.UUID {
	t.Helper()
	c := game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle,
		Owner: p.ID, Controller: p.ID, NotFromStartingDeck: conjured, Conjured: conjured,
	}
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	if err := g.CastSpell(p.ID, c.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return c.InstanceID
}

func f193Loyalty(g *game.Game, me uuid.UUID) int {
	n := 0
	for _, id := range effectstest.JaceTokensOf(g, me) {
		n += effectstest.LoyaltyOf(g, id)
	}
	return n
}

// --- Actualize (the seam) --------------------------------------------------

// The seam's predicate: a card from the starting deck is not matched; a
// conjured card, a card another player owns and a token are.
func TestF193ActualizeMatchesOnlySpellsNotFromYourStartingDeck(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	deck := game.Card{Name: "Deck Card", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID}
	conjured := game.Card{Name: "Conjured", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID, NotFromStartingDeck: true, Conjured: true}
	stolen := game.Card{Name: "Stolen", TypeLine: "Sorcery", Owner: opp.ID, Controller: me.ID}
	g.WithWriteLock(func() {
		me.StartingDeckSet = true
		if effects.NotFromYourStartingDeck(g, me.ID, deck) {
			t.Error("a card from my starting deck matched")
		}
		if !effects.NotFromYourStartingDeck(g, me.ID, conjured) {
			t.Error("a conjured card did not match")
		}
		if !effects.NotFromYourStartingDeck(g, me.ID, stolen) {
			t.Error("another player's card did not match")
		}
	})
}

// --- Crux of the Theory ----------------------------------------------------

// The enters trigger heists the targeted opponent's library; casting the
// heisted card (another player's, so not from my starting deck) empowers
// Jace 2. A spell from my starting deck does not.
func TestF193CruxHeistsAndEmpowersJaceForASpellNotFromYourDeck(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f134Library(opp, 2, 4)
	effectstest.CastCatalogSpell(t, g, "Crux of the Theory", "Enchantment", f193OracleCrux, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	pick := f134HeistPrompt(g, me.ID)
	if pick == nil {
		t.Fatal("Crux of the Theory's enters trigger did not heist")
	}
	took := pick.ChooseCards[0]
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{took}); err != nil {
		t.Fatalf("heist pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if f193Loyalty(g, me.ID) != 0 {
		t.Fatal("Jace was empowered before any spell was cast")
	}

	// A spell from my starting deck: nothing.
	f193CastFromHand(t, g, me, "Plain Spell", "Sorcery", "", false)
	f137Settle(t, g, me.ID)
	if n := len(effectstest.JaceTokensOf(g, me.ID)); n != 0 {
		t.Fatalf("a spell from my starting deck made %d Jace tokens", n)
	}

	// The heisted card is the opponent's: empower Jace 2.
	effectstest.ApaMana(me, "R")
	if err := g.CastSpell(me.ID, took, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("cast heisted card: %v", err)
	}
	f137Settle(t, g, me.ID)
	jace := effectstest.OnlyJaceToken(t, g, me.ID)
	if got := effectstest.LoyaltyOf(g, jace); got != 2 {
		t.Errorf("the Jace token has %d loyalty, want 2", got)
	}

	// A conjured spell: two more on the same token.
	f193CastFromHand(t, g, me, "Conjured Spell", "Sorcery", "", true)
	f137Settle(t, g, me.ID)
	if got := effectstest.LoyaltyOf(g, effectstest.OnlyJaceToken(t, g, me.ID)); got != 4 {
		t.Errorf("the Jace token has %d loyalty, want 4", got)
	}
}

// An opponent casting a spell that is not from their starting deck does not
// trigger my Crux ("whenever YOU cast").
func TestF193CruxIgnoresAnOpponentsSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Crux of the Theory", "Enchantment", f193OracleCrux, false)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	c := game.Card{InstanceID: uuid.New(), Name: "Their Conjured Instant", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID, NotFromStartingDeck: true, Conjured: true}
	g.WithWriteLock(func() { opp.Hand.PushTop(c) })
	if err := g.CastSpell(opp.ID, c.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("opponent's cast: %v", err)
	}
	f137Settle(t, g, me.ID)
	if n := len(effectstest.JaceTokensOf(g, me.ID)); n != 0 {
		t.Errorf("an opponent's spell empowered my Jace (%d tokens)", n)
	}
}

// --- Willbound Quill -------------------------------------------------------

// A spell not from my starting deck is copied: Protege's Awakening resolves
// twice (Jace 12, two cards). A spell from my deck is not copied (Jace 6,
// one card), and the copy, created rather than cast, does not trigger again.
func TestF193WillboundQuillCopiesOnlySpellsNotFromYourDeck(t *testing.T) {
	for _, tc := range []struct {
		name     string
		conjured bool
		loyalty  int
		drawn    int
	}{
		{"from the starting deck", false, 6, 1},
		{"conjured", true, 12, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			effectstest.PushCatalogPermanent(g, me.ID, "Willbound Quill", "Artifact", f193OracleQuill, false)
			effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
			hand := len(me.Hand.Cards)
			f193CastFromHand(t, g, me, "Protege's Awakening", "Sorcery", f193OracleAwakening, tc.conjured)
			f137Settle(t, g, me.ID)
			if got := f193Loyalty(g, me.ID); got != tc.loyalty {
				t.Errorf("Jace loyalty %d, want %d", got, tc.loyalty)
			}
			if got := len(me.Hand.Cards) - hand; got != tc.drawn {
				t.Errorf("drew %d cards, want %d", got, tc.drawn)
			}
		})
	}
}

// The Quill taps for one mana of any colour.
func TestF193WillboundQuillTapsForAnyColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	q := effectstest.PushCatalogPermanent(g, me.ID, "Willbound Quill", "Artifact", f193OracleQuill, false)
	var rows int
	g.ReadSnapshot(func() {
		c, _ := g.LookupCardForEffect(q)
		abilities, _ := game.ManaAbilitiesWithOrigins(c)
		rows = len(abilities)
	})
	if rows != 1 {
		t.Fatalf("Willbound Quill has %d mana abilities, want 1", rows)
	}
	if err := g.ActivateManaAbility(me.ID, q, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap the Quill: %v", err)
	}
	for _, ch := range g.PendingChoices {
		if ch != nil && ch.Kind == game.PendingChoiceMana && ch.Chooser == me.ID {
			if err := g.ResolveManaChoice(ch.ID, me.ID, "B"); err != nil {
				t.Fatalf("ResolveManaChoice: %v", err)
			}
		}
	}
	if me.ManaPool.CountColor("B") != 1 {
		t.Errorf("pool %+v, want one {B}", me.ManaPool)
	}
}

// --- Jace's Saga -----------------------------------------------------------

// I gains {T}: Add {U}; II gains {U}, {T}: conjure Jace's Sentinel onto the
// battlefield; III empowers Jace 3, and the Saga is sacrificed.
func TestF193JacesSagaChapters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	saga := effectstest.CastCatalogSpell(t, g, "Jace's Saga", "Enchantment Land — Saga", f193OracleSaga, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LoreCountersOn(g, saga) != 1 {
		t.Fatalf("the Saga entered with %d lore counters", effectstest.LoreCountersOn(g, saga))
	}

	// I — {T}: Add {U}.
	if effectstest.GrantedManaRowsOf(g, saga) != 1 {
		t.Fatal("chapter I: the Saga has no granted mana ability")
	}
	if err := effectstest.TapGrantedMana(t, g, me.ID, saga, "U"); err != nil {
		t.Fatalf("tap the Saga for {U}: %v", err)
	}
	if me.ManaPool.CountColor("U") != 1 {
		t.Errorf("pool %+v, want one {U}", me.ManaPool)
	}

	// II — the conjure ability, beside the {U}.
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	idx, ref := effectstest.GrantedActivatedIndex(t, g, saga)
	if idx < 0 {
		t.Fatal("chapter II: the Saga has no granted activated ability")
	}
	if effectstest.GrantedManaRowsOf(g, saga) != 1 {
		t.Error("chapter II did not keep chapter I's ability")
	}
	effectstest.FloatMana(t, g, me, "{U}")
	effectstest.B16Activate(t, g, me.ID, saga, idx, game.ActivateAbilityParams{Ref: ref})
	effectstest.PassPriorityAroundTable(t, g)
	var sentinel game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Jace's Sentinel" {
			sentinel = c
		}
	}
	if sentinel.InstanceID == uuid.Nil || !sentinel.Conjured || sentinel.Owner != me.ID {
		t.Fatalf("no conjured Jace's Sentinel of mine on the battlefield: %+v", sentinel)
	}

	// III — empower Jace 3; the Saga is then sacrificed (CR 714.4).
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	jace := effectstest.OnlyJaceToken(t, g, me.ID)
	if got := effectstest.LoyaltyOf(g, jace); got != 3 {
		t.Errorf("the Jace token has %d loyalty, want 3", got)
	}
	if effectstest.LoreCountersOn(g, saga) != -1 {
		t.Error("the Saga is still on the battlefield after chapter III")
	}
}

// The granted abilities are pinned to the Saga and survive a restore.
func TestF193JacesSagaGrantsSurviveARestore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	saga := effectstest.CastCatalogSpell(t, g, "Jace's Saga", "Enchantment Land — Saga", f193OracleSaga, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	restored := effectstest.RestoreRoundTrip(t, g, true)
	if effectstest.GrantedManaRowsOf(restored, saga) != 1 {
		t.Error("restored: the Saga lost its {U} ability")
	}
	if idx, _ := effectstest.GrantedActivatedIndex(t, restored, saga); idx < 0 {
		t.Error("restored: the Saga lost its conjure ability")
	}
}
