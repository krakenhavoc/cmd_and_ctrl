package aiseat_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// winter_exile_put_test.go — #3615 judged21, whole-engine: the real
// catalog Winter, Cynical Opportunist, the real enumerator and the real
// heuristic (Config.PriceExilePuts, exile_put.go). judged21 saw Winter's
// delirium exile the whole graveyard (judged-b68c3f9c-1039-s1) and put
// Walking Ballista onto the battlefield as a 0/0 (judged-74c8f391-1827-s2).
// The heuristic cannot import game, so it keys on the wording of Winter's
// exile question and on the put prompt's declared battlefield
// destination; this test fails if either drifts.
//
// Not behind AISEAT_GAME_TESTS: one end step, milliseconds.

const botWinterOracle = "e70a01dd-4dbe-4811-ac93-1c6d0142e06e"

func TestHeuristicWinterExilesLittleAndPutsTheBestPermanent(t *testing.T) {
	g := newSettledTable(t, 7121)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	everyone := seatIDs(g)
	mk := func(name, typeLine, cost string, p, tough int) game.Card {
		c := game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, ManaCost: cost,
			Power: p, Toughness: tough, Owner: me.ID, Controller: me.ID}
		c.AddKnowersAll(everyone)
		return c
	}
	winter := mk("Winter, Cynical Opportunist", "Legendary Creature — Human Warlock", "{2}{B}{G}", 2, 5)
	winter.OracleID = botWinterOracle
	ballista := mk("Test Ballista", "Artifact Creature — Construct", "{X}{X}", 0, 0)
	wurm := mk("Test Wurm", "Creature — Wurm", "{5}{G}{G}", 7, 7)
	yard := []game.Card{
		ballista,
		mk("Forest", "Basic Land — Forest", "", 0, 0),
		mk("Test Sorcery", "Sorcery", "{1}{B}", 0, 0),
		mk("Test Instant", "Instant", "{B}", 0, 0),
		mk("Test Aura", "Enchantment — Aura", "{G}", 0, 0),
		mk("Swamp", "Basic Land — Swamp", "", 0, 0),
		wurm,
	}
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(winter)
		for _, c := range yard {
			me.Graveyard.PushTop(c)
		}
	})
	advanceToStep(t, g, game.StepEnd)
	pol := heuristic.New()
	playHeliodUntil(t, g, me, pol, func() bool { return g.Turn.Step != game.StepEnd })
	if !owesChoice(g, me.ID) {
		t.Fatalf("Winter asked nothing at the end step: %s", openChoices(g, me.ID))
	}
	var reason string
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && c.Chooser == me.ID {
				reason = c.Reason
			}
		}
	})
	if !strings.HasSuffix(reason, heuristic.WinterExileQuestionSuffix) {
		t.Fatalf("Winter asks %q, which no longer ends with heuristic.WinterExileQuestionSuffix %q: "+
			"Config.PriceExilePuts would stop matching it", reason, heuristic.WinterExileQuestionSuffix)
	}
	took := driveChoices(t, g, pol, me.ID, 6)
	if len(took) != 2 {
		t.Fatalf("took %v, want the exile and the put", took)
	}
	wurmIn := false
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			wurmIn = wurmIn || c.Name == wurm.Name
		}
	})
	if !wurmIn {
		t.Fatalf("took %v: the Wurm is not on the battlefield", took)
	}
	left := 0
	g.ReadSnapshot(func() { left = len(me.Graveyard.Cards) })
	if left == 0 {
		t.Fatalf("took %v: the whole graveyard was exiled, where four cards hold the Wurm", took)
	}
}
