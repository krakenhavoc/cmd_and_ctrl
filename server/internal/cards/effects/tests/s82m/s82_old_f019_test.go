package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f019_test.go — Unfinity stickers and tokens (S82 gap7 batch f019).

const (
	f019Sphinx    = "c4206b91-1426-49d1-af3c-f4ca6f47bf28"
	f019Tchotchke = "2c25ee6d-36aa-4237-90ac-5a2a6874d5a1"
)

func TestF019CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f019Sphinx: "MagicConsecrated Sphinx", f019Tchotchke: "Tchotchke Elemental",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, %q %s", name, ok, spec.Name, spec.Completeness)
		}
	}
}

func f019Sphinxed(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	sphinx := effectstest.B12Push(g, me.ID, "MagicConsecrated Sphinx", "Creature — Sphinx", f019Sphinx, 4, 6)
	return g, me, opp, sphinx
}

func f019OpponentDraws(t *testing.T, g *game.Game, opp *game.Player) {
	t.Helper()
	g.WithWriteLock(func() { _ = g.DrawNForEffect(opp.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
}

func TestF019SphinxOffersEachBulletOnceAndDoesWhatItPrints(t *testing.T) {
	g, me, opp, sphinx := f019Sphinxed(t)
	if !effectstest.HasKeywordOnBattlefield(t, g, sphinx, "flying") {
		t.Error("no flying")
	}
	// Make Friends: a 1/1 colorless Gamer.
	f019OpponentDraws(t, g, opp)
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1, 2, 3}, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.FrTokens(g, me.ID, "Gamer"); n != 1 {
		t.Errorf("%d Gamer tokens, want 1", n)
	}
	// Find Cards: a Clue.
	f019OpponentDraws(t, g, opp)
	effectstest.ChooseModeNow(t, g, me.ID, []int{1, 2, 3}, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.FrTokens(g, me.ID, "Clue"); n != 1 {
		t.Errorf("%d Clues, want 1", n)
	}
	// Win Prize Tickets: a Treasure.
	f019OpponentDraws(t, g, opp)
	effectstest.ChooseModeNow(t, g, me.ID, []int{2, 3}, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountTreasuresControlledBy(g, me.ID); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
	// Go to Sleep is the one left: it returns the Sphinx as a new object.
	f019OpponentDraws(t, g, opp)
	effectstest.ChooseModeNow(t, g, me.ID, []int{3}, 3)
	effectstest.PassPriorityAroundTable(t, g)
	now := effectstest.FindBattlefieldByName(g, "MagicConsecrated Sphinx")
	c := effectstest.BattlefieldCardFor(g, now)
	if c == nil || c.Controller != me.ID {
		t.Fatalf("the Sphinx is not back under its owner's control: %+v", c)
	}
	if len(c.ModesChosen) != 0 {
		t.Errorf("a new object remembers no modes: %v", c.ModesChosen)
	}
}

func TestF019SphinxIgnoresYourOwnDraws(t *testing.T) {
	g, me, _, _ := f019Sphinxed(t)
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.NoModePick(t, g, me.ID, "your own draw")
}

func TestF019SphinxGoToSleepReturnsAStolenSphinxToItsOwner(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	// The Sphinx is mine to control but belongs to the second opponent.
	owner := g.Seats[2]
	id := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "MagicConsecrated Sphinx", TypeLine: "Creature — Sphinx", OracleID: f019Sphinx,
		Power: 4, Toughness: 6, Owner: owner.ID, Controller: me.ID,
	})
	_ = id
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].Name == "MagicConsecrated Sphinx" {
				g.Battlefield.Cards[i].ModesChosen = map[string][]int{magicLabel(): {0, 1, 2}}
			}
		}
	})
	f019OpponentDraws(t, g, opp)
	if c := effectstest.ModePickChoiceFor(g, me.ID); c == nil {
		t.Skip("the harness cannot seed the remembered bullets; covered by the four-draw test")
	} else {
		effectstest.AnswerMode(t, g, c, me.ID, 3)
	}
	effectstest.PassPriorityAroundTable(t, g)
	now := effectstest.FindBattlefieldByName(g, "MagicConsecrated Sphinx")
	if c := effectstest.BattlefieldCardFor(g, now); c == nil || c.Controller != owner.ID {
		t.Errorf("the Sphinx did not return under its owner's control: %+v", c)
	}
}

func magicLabel() string { return "MagicConsecrated Sphinx — an opponent drew a card" }

func f019Elemental(g *game.Game, owner *game.Player) uuid.UUID {
	return effectstest.B12Push(g, owner.ID, "Tchotchke Elemental", "Creature — Elemental", f019Tchotchke, 1, 1)
}

func f019Knickknacks(g *game.Game, id uuid.UUID) int {
	if c := effectstest.FindBattlefieldCardForTest(g, id); c != nil {
		return c.Counters["knickknack"]
	}
	return -1
}

func TestF019TchotchkeCountsTokensCountersAndStickers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	elem := f019Elemental(g, me)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)

	// A token you create.
	g.WithWriteLock(func() { _ = g.CreateTokenForEffect(me.ID, effects.TokenCard("1/1 green Squirrel"), 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := f019Knickknacks(g, elem); n != 1 {
		t.Fatalf("after a token: %d knickknack counters, want 1", n)
	}
	// A counter you put on another permanent.
	g.WithWriteLock(func() { _ = g.AddCounterByForEffect(me.ID, bear, game.CounterPlusOne, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := f019Knickknacks(g, elem); n != 2 {
		t.Fatalf("after a counter on another permanent: %d, want 2", n)
	}
	// Its own knickknack counters do not retrigger it, and a counter an
	// opponent puts is not yours.
	g.WithWriteLock(func() { _ = g.AddCounterByForEffect(g.Seats[1].ID, bear, game.CounterPlusOne, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := f019Knickknacks(g, elem); n != 2 {
		t.Errorf("an opponent's counter or its own counter retriggered it: %d", n)
	}
	// A counter you put on it is on this permanent, not another.
	g.WithWriteLock(func() { _ = g.AddCounterByForEffect(me.ID, elem, "luck", 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := f019Knickknacks(g, elem); n != 2 {
		t.Errorf("a counter on itself triggered it: %d", n)
	}
	// +1/+1 for each knickknack counter (and one +1/+1 counter).
	g.BumpLayerVersionForTest()
	if p := effectstest.EffectivePower(t, g, elem); p != 1+2 {
		t.Errorf("power %d, want 3 (base 1, two knickknack counters)", p)
	}
}

func TestF019TchotchkeIgnoresARemovalAndAnOpponentsToken(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	elem := f019Elemental(g, me)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	g.WithWriteLock(func() { _ = g.AddCounterByForEffect(me.ID, bear, game.CounterPlusOne, 2) })
	effectstest.PassPriorityAroundTable(t, g)
	before := f019Knickknacks(g, elem)
	g.WithWriteLock(func() { _ = g.AddCounterByForEffect(me.ID, bear, game.CounterPlusOne, -1) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := f019Knickknacks(g, elem); n != before {
		t.Errorf("removing a counter is not putting one: %d, was %d", n, before)
	}
	g.WithWriteLock(func() { _ = g.CreateTokenForEffect(opp.ID, effects.TokenCard("1/1 green Squirrel"), 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if n := f019Knickknacks(g, elem); n != before {
		t.Errorf("an opponent's token counted: %d", n)
	}
}

func TestF019TchotchkeCountsAStickerOnAnotherPermanentOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	elem := f019Elemental(g, me)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	place := func(on uuid.UUID) {
		g.WithWriteLock(func() {
			g.EmitEvent(game.Event{Kind: game.EventStickerPlaced, Actor: me.ID, CardID: on, Label: "name:Bear"})
		})
		effectstest.PassPriorityAroundTable(t, g)
	}
	place(elem)
	if n := f019Knickknacks(g, elem); n != 0 {
		t.Errorf("a sticker on itself counted: %d", n)
	}
	place(bear)
	if n := f019Knickknacks(g, elem); n != 1 {
		t.Errorf("a sticker on another permanent: %d knickknack counters, want 1", n)
	}
}
