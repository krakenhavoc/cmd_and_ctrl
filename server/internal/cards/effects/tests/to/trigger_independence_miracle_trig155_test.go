package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_miracle_trig155_test.go — #10037 (trig155's team
// table audit). A miracle trigger sees only the first card a player draws
// in a turn (CR 702.94a), so it can't react to Spiteful Visions' extra
// draw on a draw step, which always comes after the step's own draw (CR
// 504.1). Aminatou, Veil Piercer's granted miracle and Metamorphosis
// Fanatic's printed one in a hand made every draw step under Spiteful
// Visions ask "Aminatou watches cards being drawn." (26 of 98 prompts in
// one Emperor game, seed 155350).

// miracleWatcher puts the miracle watcher under owner: Aminatou on the
// battlefield, or Metamorphosis Fanatic in owner's hand.
func miracleWatcher(g *game.Game, owner *game.Player, inHand bool) {
	if !inHand {
		effectstest.PushCatalogPermanent(g, owner.ID, "Aminatou, Veil Piercer", "Legendary Creature — Human Wizard", effectstest.OracleByName("Aminatou, Veil Piercer"), false)
		return
	}
	g.WithWriteLock(func() {
		owner.Hand.PushTop(game.Card{
			InstanceID: uuid.New(),
			Name:       "Metamorphosis Fanatic",
			TypeLine:   "Creature — Human Cleric",
			ManaCost:   "{4}{B}{B}",
			OracleID:   effectstest.OracleByName("Metamorphosis Fanatic"),
			Owner:      owner.ID,
			Controller: owner.ID,
		})
	})
}

// The drawer, the Visions player or a third player holds the miracle
// watcher: the drawer has drawn already, so nothing asks, and the drawer
// draws two and takes 2.
func TestMiracleWatcherBesideSpitefulVisionsDrawStepDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, inHand := range []bool{false, true} {
		for _, whose := range []string{"drawer", "visions", "third"} {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			drawer := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			owner := map[string]*game.Player{"drawer": drawer, "visions": me, "third": g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]}[whose]
			pushDrawStepCard(t, g, me, "Spiteful Visions")
			miracleWatcher(g, owner, inHand)
			effectstest.SettleWithoutPrompts(t, g)
			hand, life := drawer.Hand.Size(), drawer.Life
			if ch := spitefulDrawStep(t, g, drawer); ch != nil {
				t.Fatalf("in hand %v, %s's: a trigger-order prompt opened (why %q)", inHand, whose, ch.TriggerOrderWhy)
			}
			effectstest.SettleWithoutPrompts(t, g)
			if got := drawer.Hand.Size() - hand; got != 2 {
				t.Errorf("in hand %v, %s's: the drawer drew %d, want 2", inHand, whose, got)
			}
			if got := life - drawer.Life; got != 2 {
				t.Errorf("in hand %v, %s's: the drawer took %d, want 2", inHand, whose, got)
			}
		}
	}
}

// Where the extra draw could be the watcher's player's first card this
// turn it still asks: here the drawer's step draw is forgotten, as if it
// had been replaced, so the extra draw is the first one.
func TestMiracleWatcherStillAsksForAFirstDraw(t *testing.T) {
	for _, inHand := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		drawer := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		pushDrawStepCard(t, g, me, "Spiteful Visions")
		miracleWatcher(g, drawer, inHand)
		effectstest.SettleWithoutPrompts(t, g)
		g.WithWriteLock(func() {
			if err := g.DrawNForEffect(drawer.ID, 1); err != nil {
				t.Fatalf("draw: %v", err)
			}
			delete(g.DrawnThisTurn, drawer.ID)
			g.EmitEvent(game.Event{Kind: game.EventBeginDrawStep, Actor: drawer.ID})
		})
		ch := effectstest.SettleUntilOrderPrompt(t, g)
		if ch == nil {
			t.Fatalf("in hand %v: no prompt, want one", inHand)
		}
		t.Logf("in hand %v: %q", inHand, ch.TriggerOrderWhy)
	}
}

// A Metamorphosis Fanatic on the battlefield has no miracle there: the
// row watches from the hand only (CR 702.94a, #925), so Spiteful Visions'
// draw step doesn't ask beside it, even for its controller's first draw
// (seed 155350's turns 8 and 10 asked "Metamorphosis Fanatic watches
// cards being drawn.").
func TestMiracleRowOfAPermanentDoesNotWatch(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	drawer := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	pushDrawStepCard(t, g, me, "Spiteful Visions")
	effectstest.PushCatalogPermanent(g, drawer.ID, "Metamorphosis Fanatic", "Creature — Human Cleric", effectstest.OracleByName("Metamorphosis Fanatic"), false)
	effectstest.SettleWithoutPrompts(t, g)
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(drawer.ID, 1); err != nil {
			t.Fatalf("draw: %v", err)
		}
		delete(g.DrawnThisTurn, drawer.ID)
		g.EmitEvent(game.Event{Kind: game.EventBeginDrawStep, Actor: drawer.ID})
	})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("a trigger-order prompt opened (why %q)", ch.TriggerOrderWhy)
	}
}
