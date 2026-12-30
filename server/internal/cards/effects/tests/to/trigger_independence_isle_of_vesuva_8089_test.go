package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_isle_of_vesuva_8089_test.go — #8089: Isle of
// Vesuva's "whenever a nontoken creature enters, its controller creates a
// token that's a copy of that creature" was a closure, so the creature's
// own enters trigger beside it asked "can't yet compare" (trig51's P2
// 5151200 T7, T8). The row is a Do of CopyTheEnteredForItsController now,
// declared as game.FootprintCreateTokenCopyOfSubject: the copy is read as
// offspring's is, while the entered creature is its controller's and the
// planar controller's both.

var isle8089 = effectstest.PlaneFixture{Oracle: "f017380f-97db-4a36-b111-b257aa17ebaf", Name: "Isle of Vesuva", TypeLine: "Plane — Dominaria"}

const isleCopyRow = "Isle of Vesuva — its controller creates a token that's a copy of that creature"

func TestIsleOfVesuvaCopyRowDeclaresACopyOfTheEntered(t *testing.T) {
	for _, r := range game.CatalogTriggers(isle8089.Oracle) {
		if r.Key != isleCopyRow {
			continue
		}
		if fp := r.Footprint; len(fp) != 1 || fp[0].Kind != game.FootprintCreateTokenCopyOfSubject {
			t.Fatalf("footprint %+v, want one copy of the entered creature", fp)
		}
		return
	}
	t.Fatal("no copy row on Isle of Vesuva")
}

func isleGame(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g, _ := effectstest.NewPlaneGame(t, isle8089)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	return g, me
}

// Elvish Visionary enters under the planar controller: its draw and the
// Isle's copy (whose own draw follows it at once) are the same game in
// either order. No prompt; two Visionaries, two cards drawn.
func TestIsleOfVesuvaBesideTheEnteredCreaturesDrawDoesNotAsk(t *testing.T) {
	g, me := isleGame(t)
	hand := me.Hand.Size()
	effectstest.EnterFromHand(t, g, me.ID, "Elvish Visionary", "Creature — Elf Shaman", elvishVisionaryOracle)
	if n := effectstest.ItemsFromPlane(g, effectstest.PlaneID(g, isle8089.Oracle)); n != 1 {
		t.Fatalf("%d Isle of Vesuva triggers on the stack, want 1", n)
	}
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("Isle of Vesuva beside Elvish Visionary's draw asked: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if n := len(effectstest.BattlefieldIDsNamed(g, "Elvish Visionary")); n != 2 {
		t.Errorf("%d Elvish Visionaries, want the card and its token copy", n)
	}
	if got := me.Hand.Size(); got != hand+2 {
		// EnterFromHand puts the Visionary in the hand and moves it out;
		// the card's and the copy's draws add two.
		t.Errorf("hand %d → %d, want two cards drawn", hand, got)
	}
}

// Cathars' Crusade puts a +1/+1 counter on each creature its controller
// controls: resolved after the Isle's copy, the token gets one too, so
// the order shows and it asks.
func TestIsleOfVesuvaBesideCatharsCrusadeStillAsks(t *testing.T) {
	g, me := isleGame(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Cathars' Crusade", "Enchantment", catharsCrusadeOracle, false)
	effectstest.EnterCreature(t, g, me.ID, "Grizzly Bears", 2, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("Isle of Vesuva beside Cathars' Crusade didn't ask")
	} else if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked as undescribed, not for the counter on the copy: %q", ch.TriggerOrderWhy)
	}
}

// An opponent's creature enters beside my Soul Warden: the Isle's copy
// is theirs, not the planar controller's, which the step doesn't
// describe, so my two triggers still ask.
func TestIsleOfVesuvaCopyForAnotherPlayerStillAsks(t *testing.T) {
	g, me := isleGame(t)
	opp := effectstest.OpponentOf(g)
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	effectstest.EnterCreature(t, g, opp.ID, "Grizzly Bears", 2, 2)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("Isle of Vesuva copying an opponent's creature beside Soul Warden didn't ask")
	}
	t.Log(ch.TriggerOrderWhy)
}
