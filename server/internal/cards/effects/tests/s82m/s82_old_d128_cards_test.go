package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d128_cards_test.go — S82 gap batch d128 (#5490): Commander
// Legends. Every test plays the real catalog entry through the engine.

const (
	d128Alaundo = "1e048c15-50d6-4313-880a-e04348952a51"
	d128Baba    = "d6cd4aa1-ff3a-4453-8735-e5ace5cbe386"
)

func TestS82OldD128EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{d128Alaundo: "Alaundo the Seer", d128Baba: "Baba Lysaga, Night Witch"} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v ok=%v", name, spec, ok)
		}
	}
}

// --- Baba Lysaga -------------------------------------------------------------

func d128Perm(g *game.Game, owner uuid.UUID, name, typeLine string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Power: 1, Toughness: 1, Owner: owner, Controller: owner})
	})
	return id
}

// Three card types among the sacrificed permanents: each opponent loses 3,
// you gain 3 and draw three. An artifact creature counts as two types.
func TestS82OldD128BabaLysagaDrainsAndDrawsForThreeCardTypes(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	baba := effectstest.PushCatalogPermanent(g, me.ID, "Baba Lysaga, Night Witch", "Legendary Creature — Human Warlock", d128Baba, false)
	golem := d128Perm(g, me.ID, "Golem", "Artifact Creature — Golem")
	land := d128Perm(g, me.ID, "Swamp", "Basic Land — Swamp")
	life, hand := me.Life, me.Hand.Size()
	opps := map[uuid.UUID]int{}
	for _, p := range g.Seats {
		if p.ID != me.ID {
			opps[p.ID] = p.Life
		}
	}
	if err := g.ActivateCatalogAbility(me.ID, baba, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{golem, land}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 || me.Hand.Size() != hand+3 {
		t.Errorf("life %d->%d, hand %d->%d: want +3 life and three cards", life, me.Life, hand, me.Hand.Size())
	}
	for _, p := range g.Seats {
		if before, ok := opps[p.ID]; ok && p.Life != before-3 {
			t.Errorf("opponent life %d -> %d, want -3", before, p.Life)
		}
	}
}

// Two types (or none sacrificed) do nothing; the ability is paid regardless.
func TestS82OldD128BabaLysagaNeedsThreeTypes(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	baba := effectstest.PushCatalogPermanent(g, me.ID, "Baba Lysaga, Night Witch", "Legendary Creature — Human Warlock", d128Baba, false)
	a := d128Perm(g, me.ID, "Rock", "Artifact")
	b := d128Perm(g, me.ID, "Rock 2", "Artifact")
	c := d128Perm(g, me.ID, "Bear", "Creature — Bear")
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, baba, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{a, b, c}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Errorf("life %d -> %d with two card types among the three, want no change", life, me.Life)
	}
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) || g.Battlefield.Contains(c) {
		t.Error("the sacrifice was not paid")
	}
}

// --- Alaundo the Seer ----------------------------------------------------------

func d128Hand(g *game.Game, me *game.Player, name, typeLine, cost string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	})
	return id
}

func d128Exiled(g *game.Game, owner uuid.UUID, name string, counters int) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Sorcery", ManaCost: "{2}",
			Owner: owner, Controller: owner, Counters: map[string]int{game.CounterTime: counters}})
	})
	return id
}

func d128ExiledCard(g *game.Game, id uuid.UUID) (c game.Card, ok bool) {
	g.ReadSnapshot(func() {
		for _, e := range g.Exile.Cards {
			if e.InstanceID == id {
				c, ok = e, true
			}
		}
	})
	return c, ok
}

func d128Activate(t *testing.T, g *game.Game, me *game.Player, alaundo uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, alaundo); c != nil {
			c.Tapped = false
		}
	})
	if err := g.ActivateCatalogAbility(me.ID, alaundo, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// Draw, exile a card from the hand with counters equal to its mana value and
// the last-counter ability alone; then one counter off each OTHER exiled card
// its owner owns — not the new one, not an opponent's.
func TestS82OldD128AlaundoExilesWithCountersAndTicksTheOthers(t *testing.T) {
	g, me, opp := effectstest.EoTable(t)
	alaundo := effectstest.PushCatalogPermanent(g, me.ID, "Alaundo the Seer", "Legendary Creature — Human Shaman", d128Alaundo, false)
	bear := d128Hand(g, me, "Bear", "Creature — Bear", "{1}{G}")
	mine := d128Exiled(g, me.ID, "Suspended Mine", 3)
	theirs := d128Exiled(g, opp.ID, "Suspended Theirs", 3)
	hand := me.Hand.Size()
	d128Activate(t, g, me, alaundo)
	if effectstest.ChooseCardsChoiceFor(g, me.ID) == nil {
		t.Fatalf("no hand pick: %+v", g.PendingChoices)
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d -> %d, want the draw first", hand, me.Hand.Size())
	}
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	got, ok := d128ExiledCard(g, bear)
	if !ok {
		t.Fatal("the Bear is not in exile")
	}
	if got.Counters[game.CounterTime] != 2 {
		t.Errorf("time counters on the exiled Bear = %d, want its mana value 2 (and not ticked)", got.Counters[game.CounterTime])
	}
	want := game.ExileCountdown{Counter: game.CounterTime, NoUpkeep: true, Free: true, HasteUntilEndOfTurn: true}
	if got.ExileCountdown != want {
		t.Errorf("countdown = %+v, want %+v", got.ExileCountdown, want)
	}
	if c, _ := d128ExiledCard(g, mine); c.Counters[game.CounterTime] != 2 {
		t.Errorf("my other exiled card has %d counters, want 2", c.Counters[game.CounterTime])
	}
	if c, _ := d128ExiledCard(g, theirs); c.Counters[game.CounterTime] != 3 {
		t.Errorf("an opponent's exiled card has %d counters, want 3 (not owned by me)", c.Counters[game.CounterTime])
	}
}

// The chain: a MV 1 creature exiled this turn has its one counter taken by
// the next activation, which offers a free cast; the creature has haste.
func TestS82OldD128AlaundoLastCounterOffersAFreeCastWithHaste(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	alaundo := effectstest.PushCatalogPermanent(g, me.ID, "Alaundo the Seer", "Legendary Creature — Human Shaman", d128Alaundo, false)
	scout := d128Hand(g, me, "Scout", "Creature — Elf Scout", "{G}")
	d128Activate(t, g, me, alaundo)
	effectstest.AnswerChooseCards(t, g, me.ID, scout)
	if c, _ := d128ExiledCard(g, scout); c.Counters[game.CounterTime] != 1 {
		t.Fatalf("the Scout has %d counters, want 1", c.Counters[game.CounterTime])
	}
	// Second activation: the next hand pick is the filler card drawn.
	d128Activate(t, g, me, alaundo)
	for i := 0; i < 4 && effectstest.ResolutionCastOfferFor(g, me.ID) == nil; i++ {
		if pick := effectstest.ChooseCardsChoiceFor(g, me.ID); pick != nil {
			effectstest.AnswerChooseCards(t, g, me.ID, pick.ChooseCards[0])
		}
		effectstest.PassPriorityUntilChoice(t, g)
	}
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, scout)
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, scout, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("free cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, scout) == nil {
		t.Fatal("the Scout did not resolve")
	}
	if !effectstest.P1g2HasKeyword(g, scout, "haste") {
		t.Error("the creature cast this way has no haste")
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("%d mana in the pool: the cast should have been free", me.ManaPool.Total())
	}
}
