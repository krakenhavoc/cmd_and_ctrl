package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_crab_cosima_9992_trig184_test.go — #9992, trig184.
// Hedron Crab's "target player mills three cards" was a closure over
// MillCards, so a batch it was in asked "can't yet compare Hedron Crab's
// trigger" beside anything (trig165's note on #9992). It is now
// TargetPlayerMillsStep (trig182-2, #8726), whose footprint is
// target_player_mills: the player was chosen as the trigger went on the
// stack, so only an item that touches that player's library or graveyard
// ties with it.

// crabBesideTatyova plays a Forest with my Hedron Crab, Tireless Tracker
// (a Clue) and Tatyova (I gain 1 and draw a card), the Crab targeting
// victim(me, opp), and returns the trigger-order prompt, if any, and the
// players.
func crabBesideTatyova(t *testing.T, victim func(me, opp *game.Player) *game.Player) (*game.PendingChoice, *game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	pushLandfallCard(t, g, me, "Hedron Crab", "Creature — Crab")
	pushLandfallCard(t, g, me, "Tireless Tracker", "Creature — Human Scout")
	pushLandfallCard(t, g, me, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid")
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)
	playAForest(t, g)
	who := victim(me, opp)
	for i := 0; i < 8; i++ {
		p := effectstest.LatestPickTarget(g, me.ID)
		if p == nil {
			break
		}
		if err := g.ResolvePickTarget(p.ID, p.Chooser, game.TargetRef{Kind: game.TargetPlayer, ID: who.ID}); err != nil {
			t.Fatal(err)
		}
	}
	return effectstest.SettleUntilOrderPrompt(t, g), g, who
}

func TestHedronCrabDeclaresATargetPlayerMill(t *testing.T) {
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Hedron Crab")) {
		if len(r.Footprint) != 1 || r.Footprint[0].Kind != game.FootprintTargetPlayerMills || r.Footprint[0].N != 3 {
			t.Errorf("%s: footprint %+v, want one target_player_mills step of 3", r.Key, r.Footprint)
		}
	}
}

// The Crab mills an opponent beside my Clue, my gain and my draw: no item
// touches that player's library or graveyard. On develop it asked "can't
// yet compare Hedron Crab's trigger". The opponent still mills three.
func TestHedronCrabMillingAnOpponentBesideMyDrawDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	var lib, gy int
	ch, g, opp := crabBesideTatyova(t, func(me, opp *game.Player) *game.Player {
		lib, gy = len(opp.Library.Cards), len(opp.Graveyard.Cards)
		return opp
	})
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := len(opp.Library.Cards); got != lib-3 {
		t.Errorf("opponent's library %d → %d, want three milled", lib, got)
	}
	if got := len(opp.Graveyard.Cards); got != gy+3 {
		t.Errorf("opponent's graveyard %d → %d, want three more", gy, got)
	}
}

// The Crab mills me beside Tatyova's draw: which cards I draw and which I
// mill depends on the order, so the batch still asks, for a reason other
// than "can't yet compare".
func TestHedronCrabMillingMeBesideMyDrawStillAsks(t *testing.T) {
	ch, _, _ := crabBesideTatyova(t, func(me, _ *game.Player) *game.Player { return me })
	if ch == nil {
		t.Fatal("no prompt, want one: the mill and the draw take from one library")
	}
	if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked %q, want the mill described", ch.TriggerOrderWhy)
	}
}

// cosimaInExileBesideTracker is landfallBesideTracker with an opponent's
// Cosima, God of the Voyage in exile instead of a watcher on the
// battlefield, plus mine on my battlefield.
func cosimaInExileBesideTracker(t *testing.T, mine [][2]string) *game.PendingChoice {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	g.Exile.PushTop(game.Card{InstanceID: uuid.New(), Name: "Cosima, God of the Voyage", TypeLine: "Legendary Creature — God",
		OracleID: effectstest.OracleByName("Cosima, God of the Voyage"), Owner: opp.ID, Controller: opp.ID})
	pushLandfallCard(t, g, me, "Tireless Tracker", "Creature — Human Scout")
	pushLandfallCard(t, g, me, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid")
	for _, c := range mine {
		pushLandfallCard(t, g, me, c[0], c[1])
	}
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)
	playAForest(t, g)
	return effectstest.SettleUntilOrderPrompt(t, g)
}

// #9992 section 1: Cosima's voyage row ("whenever a land you control
// enters", from exile) declared no EntryWatch. The check reads a declared
// exile row with its owner as "you" (zoneEntryWatchSetAsideLocked), so an
// opponent's exiled Cosima beside my Clue, gain and draw asked "… watches
// permanents entering the battlefield". It now declares a land you
// control; beside Life and Limb, which can make an entering token a land,
// it still asks.
func TestCosimaInExileBesideATrackerClueDoesNotAsk(t *testing.T) {
	if ch := cosimaInExileBesideTracker(t, nil); ch != nil {
		t.Fatalf("asked %q, want no prompt: no item puts a land onto the battlefield", ch.TriggerOrderWhy)
	}
}

func TestCosimaInExileBesideLifeAndLimbStillAsks(t *testing.T) {
	parallelUnlessRace(t)
	if ch := cosimaInExileBesideTracker(t, [][2]string{{"Life and Limb", "Enchantment"}}); ch == nil {
		t.Fatal("no prompt beside Life and Limb, want one: its type change can make an entering token a land")
	}
}
