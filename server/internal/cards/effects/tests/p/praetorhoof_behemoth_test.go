package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const praetorhoofOracle = "8eab7cb4-888e-47da-8b6d-932312e47977"

func TestPraetorhoofBehemothIsRegisteredFull(t *testing.T) {
	s, ok := effects.Lookup(praetorhoofOracle)
	if !ok || s.Completeness != effects.CompletenessFull || len(s.Caveats) != 0 || len(s.Triggered) != 1 {
		t.Fatalf("registered %v, spec %+v", ok, s)
	}
}

type praetorhoofTable struct {
	g                         *game.Game
	me, opp                   *game.Player
	libPraetor, handPraetor   uuid.UUID
	libOther, gravePraetor    uuid.UUID
	bear, oppBear, oppPraetor uuid.UUID
}

func newPraetorhoofTable(t *testing.T) praetorhoofTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	tb := praetorhoofTable{g: g, me: me, opp: opp}
	praetor := func(id uuid.UUID, name string) game.Card {
		return game.Card{InstanceID: id, Name: name, TypeLine: "Legendary Creature — Phyrexian Praetor", Power: 7, Toughness: 7, Owner: me.ID, Controller: me.ID}
	}
	tb.libPraetor, tb.handPraetor, tb.libOther, tb.gravePraetor = uuid.New(), uuid.New(), uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		me.Library.PushTop(praetor(tb.libPraetor, "Sheoldred, Whispering One"))
		me.Library.PushTop(game.Card{InstanceID: tb.libOther, Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		me.Hand.PushTop(praetor(tb.handPraetor, "Elesh Norn, Grand Cenobite"))
		me.Graveyard.PushTop(praetor(tb.gravePraetor, "Jin-Gitaxias, Core Augur"))
	})
	tb.bear = effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	tb.oppBear = effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	tb.oppPraetor = effectstest.PushDiesCreatureForTest(g, opp.ID, "Vorinclex, Voice of Hunger", "", "Legendary Creature — Phyrexian Praetor", 7, 6)
	return tb
}

func (tb praetorhoofTable) enter(t *testing.T) uuid.UUID {
	t.Helper()
	id := effectstest.EnterFromHand(t, tb.g, tb.me.ID, "Praetorhoof Behemoth", "Creature — Phyrexian Praetor Beast", praetorhoofOracle)
	effectstest.PassPriorityAroundTable(t, tb.g)
	return id
}

// Revealing a Praetor from the library and one from the hand: X counts
// those two, the Praetor in my graveyard and the Behemoth itself (4), not
// an opponent's Praetor. My creatures gain trample and +4/+4; theirs do
// not. The hand Praetor is revealed to the table, and the library is
// shuffled.
func TestPraetorhoofBehemothCountsEveryPraetorShowing(t *testing.T) {
	tb := newPraetorhoofTable(t)
	g := tb.g
	before := effectstest.EffectivePower(t, g, tb.bear)
	searches := effectstest.SearchEventCount(g)
	beh := tb.enter(t)
	c := effectstest.SearchChoiceFor(g, tb.me.ID)
	if c == nil {
		t.Fatal("no search prompt")
	}
	effectstest.BeginSearchIfAsked(t, g, c)
	c = effectstest.SearchChoiceFor(g, tb.me.ID)
	for _, id := range c.SearchCards {
		if id == tb.libOther {
			t.Fatal("a non-Praetor was offered")
		}
	}
	effectstest.AnswerSearchByID(t, g, tb.me.ID, tb.libPraetor, tb.handPraetor)
	effectstest.PassPriorityAroundTable(t, g)

	if got := effectstest.EffectivePower(t, g, tb.bear) - before; got != 4 {
		t.Fatalf("bear got +%d, want +4", got)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, tb.bear, "trample") || !effectstest.HasKeywordOnBattlefield(t, g, beh, "trample") {
		t.Fatal("my creatures did not gain trample")
	}
	if effectstest.EffectivePower(t, g, tb.oppBear) != 2 || effectstest.HasKeywordOnBattlefield(t, g, tb.oppBear, "trample") {
		t.Fatal("an opponent's creature was pumped")
	}
	if !tb.me.Hand.Contains(tb.handPraetor) || !tb.me.Library.Contains(tb.libPraetor) {
		t.Fatal("a revealed Praetor moved")
	}
	known := false
	g.ReadSnapshot(func() {
		for _, h := range tb.me.Hand.Cards {
			if h.InstanceID == tb.handPraetor {
				known = h.IsKnownTo(tb.opp.ID)
			}
		}
	})
	if !known {
		t.Fatal("the Praetor in hand was not revealed")
	}
	if effectstest.SearchEventCount(g) <= searches {
		t.Fatal("the library was not searched")
	}
}

// Declining the search reveals nothing and does not shuffle; X still
// counts the graveyard Praetor and the Behemoth (2).
func TestPraetorhoofBehemothDeclinedStillCountsWhatIsShowing(t *testing.T) {
	tb := newPraetorhoofTable(t)
	g := tb.g
	before := effectstest.EffectivePower(t, g, tb.bear)
	searches := effectstest.SearchEventCount(g)
	tb.enter(t)
	c := effectstest.SearchChoiceFor(g, tb.me.ID)
	if c == nil || !c.SearchIsUndecided() {
		t.Fatal("the may-search did not ask first")
	}
	if err := g.DeclineSearchLibrary(c.ID, tb.me.ID); err != nil {
		t.Fatalf("decline: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.EffectivePower(t, g, tb.bear) - before; got != 2 {
		t.Fatalf("bear got +%d, want +2", got)
	}
	if effectstest.SearchEventCount(g) != searches {
		t.Fatal("a declined search was announced")
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, tb.bear, "trample") {
		t.Fatal("trample is granted whatever X is")
	}
}
