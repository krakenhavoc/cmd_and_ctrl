package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d127_cards_test.go — S82 gap batch d127 (#5475): Summons of Saruman.

const d127Summons = "aede5485-7b8c-4e29-a3a4-9a3513dc733f"

func TestS82OldD127SummonsIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(d127Summons)
	if !ok || spec.Name != "Summons of Saruman" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Summons of Saruman: %+v ok=%v", spec, ok)
	}
	if !spec.XMatters || len(spec.AlternativeCosts) != 1 || spec.AlternativeCosts[0].Key != "flashback" {
		t.Errorf("X matters / flashback missing: %+v", spec.AlternativeCosts)
	}
}

// d127Mana floats {U}{R} and `generic` more mana.
func d127Mana(g *game.Game, me *game.Player, generic int) {
	g.WithWriteLock(func() {
		effectstest.FillPoolColored(me, "U", 1)
		effectstest.FillPoolColored(me, "R", 1)
		effectstest.FillPool(me, generic)
	})
}

func d127Card(owner uuid.UUID, name, typeLine, cost string) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost, Owner: owner, Controller: owner}
}

// d127Cast casts Summons from hand with X and the mana for it, over a library
// whose top is `top` (first card first).
func d127Cast(t *testing.T, g *game.Game, me *game.Player, x int, top ...game.Card) uuid.UUID {
	t.Helper()
	spell := uuid.New()
	g.WithWriteLock(func() {
		for i := len(top) - 1; i >= 0; i-- {
			me.Library.PushTop(top[i])
		}
		me.Hand.PushTop(game.Card{InstanceID: spell, Name: "Summons of Saruman", TypeLine: "Sorcery",
			ManaCost: "{X}{U}{R}", OracleID: d127Summons, Owner: me.ID, Controller: me.ID})
	})
	d127Mana(g, me, 2)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, XValue: x}); err != nil {
		t.Fatalf("cast X=%d: %v", x, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return spell
}

// X = 2: a two-counter Orc Army, two cards milled, and a free cast offered
// for the instant with mana value 1 only — not the mana value 3 sorcery, not
// the creature.
func TestS82OldD127SummonsAmassesMillsAndOffersOnlyMilledCardsWithinX(t *testing.T) {
	g, me, _ := effectstest.P7Table(t)
	cheap := d127Card(me.ID, "Cheap Instant", "Instant", "{R}")
	dear := d127Card(me.ID, "Dear Sorcery", "Sorcery", "{2}{R}")
	d127Cast(t, g, me, 2, cheap, dear)

	army := effectstest.ArmyOf(t, g, me.ID)
	if army == nil || army.Counters[game.CounterPlusOne] != 2 {
		t.Fatalf("army = %+v, want an Orc Army with two +1/+1 counters", army)
	}
	if !army.HasSubtype("Orc") {
		t.Errorf("the Army is not an Orc: %q", army.TypeLine)
	}
	if !me.Graveyard.Contains(cheap.InstanceID) || !me.Graveyard.Contains(dear.InstanceID) {
		t.Fatal("two cards were not milled")
	}
	offer := effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, cheap.InstanceID)
	if len(offer.DiscardOptions) != 1 || offer.DiscardOptions[0] != cheap.InstanceID {
		t.Fatalf("offered %v, want only the mana value 1 instant %v", offer.DiscardOptions, cheap.InstanceID)
	}
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, cheap.InstanceID, game.CastSpellParams{
		Strict: true, AlternativeCost: game.AltCostKeyGrantedCost,
	}); err != nil {
		t.Fatalf("free cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.ManaPool.Total() != 0 {
		t.Errorf("%d mana left in the pool, want the cast to have cost nothing beyond the Summons", me.ManaPool.Total())
	}
	if !me.Graveyard.Contains(cheap.InstanceID) {
		t.Error("the cast Instant did not finish in the graveyard")
	}
}

// Declining leaves the milled cards in the graveyard, and a card that was
// already in the graveyard is never on offer ("from among them").
func TestS82OldD127SummonsDeclinedAndNeverOffersTheOldGraveyard(t *testing.T) {
	g, me, _ := effectstest.P7Table(t)
	old := d127Card(me.ID, "Old Bolt", "Instant", "{R}")
	g.WithWriteLock(func() { me.Graveyard.PushTop(old) })
	milled := d127Card(me.ID, "Milled Bolt", "Instant", "{R}")
	filler := d127Card(me.ID, "Filler", "Creature — Bear", "{1}")
	d127Cast(t, g, me, 2, milled, filler)
	offer := effectstest.DiscoverPromptFor(g, me.ID)
	if offer == nil {
		t.Fatalf("no free-cast offer: %+v", g.PendingChoices)
	}
	for _, id := range offer.DiscardOptions {
		if id == old.InstanceID {
			t.Fatal("a card already in the graveyard was offered")
		}
	}
	effectstest.AnswerKeywordCast(t, g, offer, false)
	if !me.Graveyard.Contains(milled.InstanceID) || !me.Graveyard.Contains(old.InstanceID) {
		t.Error("a decline moved a card")
	}
}

// No instant or sorcery among them: nothing is offered.
func TestS82OldD127SummonsOffersNothingWithoutAFittingCard(t *testing.T) {
	g, me, _ := effectstest.P7Table(t)
	d127Cast(t, g, me, 1, d127Card(me.ID, "Bear", "Creature — Bear", "{1}"))
	if effectstest.DiscoverPromptFor(g, me.ID) != nil {
		t.Fatal("a creature card was offered a free cast")
	}
	if effectstest.ArmyOf(t, g, me.ID) == nil {
		t.Error("no Army was made")
	}
}

// Flashback—{3}{U}{R}, exile X cards: X = 2 exiles exactly two other graveyard
// cards, the spell reads X = 2, and it is exiled as it leaves the stack.
func TestS82OldD127FlashbackExilesXCardsAndReadsX(t *testing.T) {
	g, me, _ := effectstest.P7Table(t)
	a := d127Card(me.ID, "Fuel A", "Creature — Bear", "{1}")
	b := d127Card(me.ID, "Fuel B", "Creature — Bear", "{1}")
	spell := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(a)
		me.Graveyard.PushTop(b)
		me.Graveyard.PushTop(game.Card{InstanceID: spell, Name: "Summons of Saruman", TypeLine: "Sorcery",
			ManaCost: "{X}{U}{R}", OracleID: d127Summons, Owner: me.ID, Controller: me.ID})
		me.Library.PushTop(d127Card(me.ID, "Mill 1", "Creature — Bear", "{1}"))
		me.Library.PushTop(d127Card(me.ID, "Mill 2", "Creature — Bear", "{1}"))
	})
	d127Mana(g, me, 3)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, FromZone: "graveyard",
		AlternativeCost: "flashback", XValue: 2, AltCostIDs: []uuid.UUID{a.InstanceID, b.InstanceID}}); err != nil {
		t.Fatalf("flashback X=2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Graveyard.Contains(a.InstanceID) || me.Graveyard.Contains(b.InstanceID) {
		t.Error("the two named cards were not exiled")
	}
	if army := effectstest.ArmyOf(t, g, me.ID); army == nil || army.Counters[game.CounterPlusOne] != 2 {
		t.Errorf("army = %+v, want two counters (X = 2)", army)
	}
	if me.Graveyard.Contains(spell) {
		t.Error("the flashed-back Summons went to the graveyard instead of exile")
	}
	// X = 2 with only one card named is refused: the cost is exactly X cards.
	short := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(d127Card(me.ID, "Fuel C", "Creature — Bear", "{1}"))
		me.Graveyard.PushTop(game.Card{InstanceID: short, Name: "Summons of Saruman", TypeLine: "Sorcery",
			ManaCost: "{X}{U}{R}", OracleID: d127Summons, Owner: me.ID, Controller: me.ID})
	})
	d127Mana(g, me, 3)
	if err := g.CastSpell(me.ID, short, game.CastSpellParams{Strict: true, FromZone: "graveyard", AlternativeCost: "flashback", XValue: 2,
		AltCostIDs: []uuid.UUID{me.Graveyard.Cards[0].InstanceID}}); err == nil {
		t.Error("X = 2 with one card named was accepted")
	}
}
