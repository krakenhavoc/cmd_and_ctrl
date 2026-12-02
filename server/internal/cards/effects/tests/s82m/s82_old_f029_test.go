package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f029_test.go — S82 gap7 batch f029 (#6479). Each test plays the
// real catalog entry.

const (
	f029NameStickerOracle = "acee1d16-1651-4e2c-8138-cc6456c4ee71"
	f029NameStickerName   = "\"Name Sticker\" Goblin"
)

func f029Rolls(g *game.Game) []game.Event { return effectstest.RandomEvents(g, game.EventRollDie) }

func TestF029NameStickerGoblinRollsAD20AndAddsRedByRow(t *testing.T) {
	seen := map[int]bool{}
	for k := 0; k < 120 && len(seen) < 3; k++ {
		g := effectstest.NewCatalogGame(t)
		g.SetRNGKeyForTest(effectstest.RandomModesKey(byte(k)))
		me := g.Seats[0]
		me.ManaPool.EmptyPool()
		effectstest.EnterFromHand(t, g, me.ID, f029NameStickerName, "Creature — Goblin Guest", f029NameStickerOracle)
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f029Rolls(g)
		if len(rolls) != 1 || rolls[0].Sides != 20 {
			t.Fatalf("rolls = %+v, want one d20", rolls)
		}
		r := rolls[0].Amount
		want, row := 4, 0
		switch {
		case r >= 15:
			want, row = 6, 2
		case r >= 7:
			want, row = 5, 1
		}
		if got := me.ManaPool.Total(); got != want {
			t.Fatalf("rolled %d: %d mana, want %d", r, got, want)
		}
		for _, u := range me.ManaPool.Units() {
			if u.Color != "R" {
				t.Fatalf("rolled %d: mana %q, want red", r, u.Color)
			}
		}
		seen[row] = true
	}
	if len(seen) < 3 {
		t.Fatalf("only %d of 3 result rows reached", len(seen))
	}
}

func TestF029NameStickerGoblinDoesNothingFromExileOrWithTenOfThem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	me.ManaPool.EmptyPool()
	id := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.PushTop(game.Card{InstanceID: id, Name: f029NameStickerName, TypeLine: "Creature — Goblin Guest", OracleID: f029NameStickerOracle, Owner: me.ID, Controller: me.ID})
	})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneExile}, game.ZoneRef{Kind: game.ZoneBattlefield}, id); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f029Rolls(g)); n != 0 {
		t.Fatalf("%d rolls after entering from exile, want none", n)
	}
	// The exiled one is on the battlefield: seven more make eight.
	for i := 0; i < 7; i++ {
		effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, f029NameStickerName, "Creature — Goblin Guest", f029NameStickerOracle, false)
	}
	// The ninth counts itself: nine or fewer, so it rolls.
	effectstest.EnterFromHand(t, g, me.ID, f029NameStickerName, "Creature — Goblin Guest", f029NameStickerOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f029Rolls(g)); n != 1 {
		t.Fatalf("%d rolls with the ninth, want 1", n)
	}
	// The tenth makes ten: no roll.
	effectstest.EnterFromHand(t, g, me.ID, f029NameStickerName, "Creature — Goblin Guest", f029NameStickerOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(f029Rolls(g)); n != 1 {
		t.Fatalf("%d rolls after the tenth, want still 1", n)
	}
}

const (
	f029SparksOracle = "080ee54c-a909-417e-8e92-10527f298d35"
	f029SaibaOracle  = "d09aecc5-4f78-49f8-b503-677e84e36a6d"
)

func TestF029SparksAblazeExilesAFatallyDamagedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Push(g, opp.ID, "Bear", "Creature — Bear", "", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Sparks Ablaze", "Instant", f029SparksOracle, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, bear) {
		t.Fatalf("the Bear is in %q, want exile", effectstest.ZoneOf(g, bear))
	}
	if opp.Graveyard.Contains(bear) {
		t.Fatal("the Bear reached the graveyard")
	}
	if got := effectstest.NsPromises(me); len(got) != 1 || got[0].Reduce != 1 || got[0].Filter.CardType != "planeswalker" {
		t.Fatalf("the promise: %+v", got)
	}
}

func TestF029SparksAblazeHitsAPlaneswalkerAndDiscountsOnlyTheNextPlaneswalkerSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	pw := effectstest.PushWalkerForTest(g, opp.ID, "Test Walker", "", 2)
	effectstest.CastCatalogSpell(t, g, "Sparks Ablaze", "Instant", f029SparksOracle, []game.TargetRef{{Kind: game.TargetCard, ID: pw}})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, pw) {
		t.Fatalf("the planeswalker is in %q, want exile", effectstest.ZoneOf(g, pw))
	}
	creature := game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{2}{G}", Owner: me.ID}
	if got := effectstest.NsPrice(t, g, me, creature); got.Generic != 2 {
		t.Errorf("a creature spell is not discounted: %+v", got)
	}
	walker := game.Card{Name: "Jace Test", TypeLine: "Legendary Planeswalker — Jace", ManaCost: "{2}{U}{U}", Owner: me.ID}
	if got := effectstest.NsPrice(t, g, me, walker); got.Generic != 1 {
		t.Errorf("the planeswalker spell costs {1} less: %+v", got)
	}
	if got := effectstest.NsPrice(t, g, opp, walker); got.Generic != 2 {
		t.Errorf("an opponent's planeswalker spell is not discounted: %+v", got)
	}
}

func TestF029SaibaSyphonerCostsTwoLessWithNoInstantOrSorceryInHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
	saiba := game.Card{Name: "Saiba Syphoner", TypeLine: "Creature — Human Ninja", ManaCost: "{2}{U}{U}", OracleID: f029SaibaOracle, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(saiba)
	if got := effectstest.NsPrice(t, g, me, saiba); got.Generic != 0 || len(got.Required) != 2 {
		t.Errorf("empty hand: %+v, want {U}{U}", got)
	}
	effectstest.NsHandCard(me, "Bear", "Creature — Bear", "{1}{G}")
	if got := effectstest.NsPrice(t, g, me, saiba); got.Generic != 0 {
		t.Errorf("a creature in hand does not stop the discount: %+v", got)
	}
	effectstest.NsHandCard(me, "Shock", "Instant", "{R}")
	if got := effectstest.NsPrice(t, g, me, saiba); got.Generic != 2 {
		t.Errorf("an instant in hand stops the discount: %+v", got)
	}
}

func TestF029SaibaSyphonerReturnsAnInstantOrSorceryAndShufflesInsteadOfDying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	spell := effectstest.GraveyardCardOf(g, me, "Shock", "Instant", "{R}", "")
	id := effectstest.EnterFromHand(t, g, me.ID, "Saiba Syphoner", "Creature — Human Ninja", f029SaibaOracle)
	effectstest.AnswerFirstPickTarget(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ZoneOf(g, spell) != game.ZoneHand {
		t.Fatalf("the Shock is in %q, want hand", effectstest.ZoneOf(g, spell))
	}
	lib := me.Library.Size()
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(id) })
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOf(g, id); got != game.ZoneLibrary {
		t.Fatalf("the Syphoner is in %q, want library", got)
	}
	if me.Graveyard.Contains(id) || me.Library.Size() != lib+1 {
		t.Fatalf("graveyard %v, library %d -> %d", me.Graveyard.Contains(id), lib, me.Library.Size())
	}
}
