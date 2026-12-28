package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_independence_entry_reactions_9791_test.go — #9791 (the trig130
// audit of token chains). A token maker beside a "whenever a creature
// enters" watcher asked for an order on every board, because the
// watcher's triggers for the new tokens go on the stack between the
// batch's items. Those triggers are now read as more items of the batch
// (inducedEntryItemsLocked, beside #8152's draw watchers): when they
// commute with every item, there is no prompt.

type t9791Card struct {
	name, typeLine string
	p, t           int
}

var (
	t9791Tremors   = t9791Card{"Impact Tremors", "Enchantment", 0, 0}
	t9791Warden    = t9791Card{"Soul Warden", "Creature — Human Cleric", 1, 1}
	t9791Corpse    = t9791Card{"Corpse Knight", "Creature — Zombie Knight", 2, 2}
	t9791Doubling  = t9791Card{"Doubling Season", "Enchantment", 0, 0}
	t9791Crusade   = t9791Card{"Cathars' Crusade", "Enchantment", 0, 0}
	t9791Trostani  = t9791Card{"Trostani, Selesnya's Voice", "Legendary Creature — Dryad", 2, 5}
	t9791SiegeGang = t9791Card{"Siege-Gang Commander", "Creature — Goblin", 2, 2}
	t9791Queen     = t9791Card{"Hornet Queen", "Creature — Insect", 2, 2}
)

func t9791Push(t *testing.T, g *game.Game, owner uuid.UUID, c t9791Card) uuid.UUID {
	t.Helper()
	o := effectstest.OracleByName(c.name)
	if o == "" {
		t.Fatalf("no catalog row for %s", c.name)
	}
	id := effectstest.PushCatalogPermanent(g, owner, c.name, c.typeLine, o, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = c.p, c.t
			}
		}
	})
	return id
}

// t9791Enter puts c onto the battlefield from its owner's hand, as an
// effect does, so its "when this enters" row triggers.
func t9791Enter(t *testing.T, g *game.Game, owner *game.Player, c t9791Card) {
	t.Helper()
	card := game.NewCard(c.name, owner.ID)
	card.TypeLine, card.OracleID, card.Power, card.Toughness = c.typeLine, effectstest.OracleByName(c.name), c.p, c.t
	owner.Hand.PushTop(card)
	g.WithWriteLock(func() {
		if _, err := g.PutFromHandOntoBattlefieldForEffect(card.InstanceID, game.HandEntryOptions{Controller: owner.ID}); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
}

// t9791Board is the active seat in its main phase with board in play,
// after enter has entered and its batch is waiting.
func t9791Board(t *testing.T, board []t9791Card, enter t9791Card) (*game.Game, *game.Player) {
	t.Helper()
	g, me := t8616Game(t)
	for _, c := range board {
		t9791Push(t, g, me.ID, c)
	}
	effectstest.ToMain(t, g)
	t9791Enter(t, g, me, enter)
	return g, me
}

func t9791Count(g *game.Game, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			n++
		}
	}
	return n
}

func t9791Lives(t *testing.T, g *game.Game, me *game.Player, mine, theirs int) {
	t.Helper()
	for _, p := range g.Seats {
		want := theirs
		if p.ID == me.ID {
			want = mine
		}
		if p.Life != want {
			t.Errorf("%s at %d life, want %d", p.Name, p.Life, want)
		}
	}
}

// Siege-Gang Commander's Goblins beside Impact Tremors and Soul Warden:
// their triggers for each Goblin deal 1 to each opponent and gain 1,
// whatever the order. No prompt, and four entries' worth of each.
func TestATokenMakerBesideFixedEntryWatchersDoesNotAsk9791(t *testing.T) {
	g, me := t9791Board(t, []t9791Card{t9791Tremors, t9791Warden}, t9791SiegeGang)
	if ch := t8616Settle(t, g); ch != nil {
		t.Fatalf("asked: %q", ch.TriggerOrderWhy)
	}
	if n := t9791Count(g, "Goblin"); n != 3 {
		t.Errorf("%d Goblins, want 3", n)
	}
	t9791Lives(t, g, me, 44, 36)
}

// Doubling Season doubles the Goblins, and the check counts each one.
func TestATokenMakerBesideEntryWatchersUnderDoublingSeasonDoesNotAsk9791(t *testing.T) {
	g, me := t9791Board(t, []t9791Card{t9791Tremors, t9791Warden, t9791Doubling}, t9791SiegeGang)
	if ch := t8616Settle(t, g); ch != nil {
		t.Fatalf("asked: %q", ch.TriggerOrderWhy)
	}
	if n := t9791Count(g, "Goblin"); n != 6 {
		t.Errorf("%d Goblins, want 6", n)
	}
	t9791Lives(t, g, me, 47, 33)
}

// Corpse Knight's drain of each opponent beside Soul Warden's gain.
func TestATokenMakerBesideCorpseKnightDoesNotAsk9791(t *testing.T) {
	g, me := t9791Board(t, []t9791Card{t9791Corpse, t9791Warden}, t9791SiegeGang)
	if ch := t8616Settle(t, g); ch != nil {
		t.Fatalf("asked: %q", ch.TriggerOrderWhy)
	}
	t9791Lives(t, g, me, 44, 36)
}

// The next seat at 2 life: the Tremors triggers for the Goblins can
// eliminate it, but every item only lowers its life, and those losses
// commute.
func TestEntryReactionsThatCanEliminateStillCommute9791(t *testing.T) {
	g, me := t8616Game(t)
	t9791Push(t, g, me.ID, t9791Tremors)
	t9791Push(t, g, me.ID, t9791Warden)
	next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	next.Life = 2
	effectstest.ToMain(t, g)
	t9791Enter(t, g, me, t9791SiegeGang)
	if ch := t8616Settle(t, g); ch != nil {
		t.Fatalf("asked: %q", ch.TriggerOrderWhy)
	}
	if !next.Eliminated && next.Life > 0 {
		t.Errorf("%s survived at %d", next.Name, next.Life)
	}
	if me.Life != 44 {
		t.Errorf("my life %d, want 44", me.Life)
	}
}

// Cathars' Crusade puts a counter on each creature, so the Insects get
// one more when Hornet Queen's trigger resolves first. That still asks,
// and the suggestion makes the Insects first.
func TestHornetQueenBesideCatharsCrusadeStillAsks9791(t *testing.T) {
	g, _ := t9791Board(t, []t9791Card{t9791Crusade}, t9791Queen)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("Hornet Queen beside Cathars' Crusade did not ask")
	}
	order := protocol.SuggestedTriggerOrder(g, ch.ID)
	if len(order) != 2 {
		t.Fatalf("suggested %d items, want 2", len(order))
	}
	for _, it := range g.PendingTriggers {
		if it.ID == order[0] && !strings.HasPrefix(it.Label, "Hornet Queen") {
			t.Fatalf("the suggestion resolves %q first, want Hornet Queen's Insects", it.Label)
		}
	}
}

// Trostani reads the entering creature's toughness, which Cathars'
// Crusade changes: the batch still asks.
func TestAnEntryWatcherThatReadsWhatEnteredStillAsks9791(t *testing.T) {
	g, _ := t9791Board(t, []t9791Card{t9791Trostani, t9791Crusade}, t9791SiegeGang)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("Siege-Gang beside Trostani and Cathars' Crusade did not ask")
	}
}
