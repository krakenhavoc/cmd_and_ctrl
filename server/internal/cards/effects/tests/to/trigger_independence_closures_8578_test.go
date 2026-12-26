package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_closures_8578_test.go — #8578 (the trig84 audit):
// Rapid Augmenter's "put a +1/+1 counter on this creature and it can't be
// blocked this turn" and Junk Winder's "tap target nonland permanent an
// opponent controls; it doesn't untap" were closures, so a token batch
// under both asked 19 times in one game (8480002 t7–t10). Each is now a
// Do step that declares a write of its source, or of its target, alone.

func TestTheTwo8578RowsDeclareAFootprint(t *testing.T) {
	for _, c := range []struct {
		name string
		row  int
		want []game.FootprintKind
	}{
		{"Rapid Augmenter", 1, []game.FootprintKind{game.FootprintCounterOnSource, game.FootprintRestrictSource}},
		{"Junk Winder", 0, []game.FootprintKind{game.FootprintTapTargets}},
	} {
		rows := game.CatalogTriggers(effectstest.OracleByName(c.name))
		if len(rows) <= c.row || len(rows[c.row].Footprint) != len(c.want) {
			t.Errorf("%s: %d rows, want row %d to declare %v", c.name, len(rows), c.row, c.want)
			continue
		}
		for i, k := range c.want {
			if got := rows[c.row].Footprint[i].Kind; got != k {
				t.Errorf("%s: step %d is %q, want %q", c.name, i, got, k)
			}
		}
	}
}

// t8578Tokens puts Junk Winder and Rapid Augmenter under me, the given
// nonland permanents under the next seat, then creates n 1/1 tokens for
// me at once. Each Junk Winder pick takes the next opposing permanent
// in picks (wrapping). It returns the first order prompt with the stack
// settled.
func t8578Tokens(t *testing.T, n, opposing int, picks func(i int) int) (*game.Game, *game.Player, []uuid.UUID, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	pushUpkeepCard(t, g, me, "Junk Winder", "Creature — Serpent")
	pushUpkeepCard(t, g, me, "Rapid Augmenter", "Artifact Creature — Otter Artificer")
	var theirs []uuid.UUID
	for i := 0; i < opposing; i++ {
		theirs = append(theirs, effectstest.B21Push(g, opp.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2))
	}
	effectstest.ToMain(t, g)
	t8341Settle(t, g)
	g.WithWriteLock(func() {
		if _, err := g.CreateTokensForEffect(me.ID, effects.TokenCard("1/1 colorless Soldier artifact"), n, game.TokenEntryOptions{}); err != nil {
			t.Fatalf("tokens: %v", err)
		}
	})
	var first *game.PendingChoice
	pick := 0
	for i := 0; i < 128; i++ {
		if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
			id := theirs[picks(pick)%len(theirs)]
			pick++
			if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: id}); err != nil {
				t.Fatalf("pick: %v", err)
			}
			continue
		}
		if c := effectstest.TriggerOrderPrompt(g); c != nil {
			if first == nil {
				cp := *c
				first = &cp
			}
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
				t.Fatalf("order: %v", err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) && len(g.PendingTriggers) == 0 {
			return g, me, theirs, first
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil, nil, nil, nil
}

func t8578Tapped(g *game.Game, id uuid.UUID) bool {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return c.Tapped
		}
	}
	return false
}

// The seed 8480002 batches: two tokens give two Junk Winder taps of
// different targets, two Rapid Augmenter counters and two hastes for the
// tokens. Nothing asks.
func TestJunkWinderAndRapidAugmenterTokenBatchDoesNotAsk(t *testing.T) {
	g, me, theirs, first := t8578Tokens(t, 2, 2, func(i int) int { return i })
	if first != nil {
		t.Fatalf("the token batch asked: %q", first.TriggerOrderWhy)
	}
	for _, id := range theirs {
		if !t8578Tapped(g, id) {
			t.Error("a Junk Winder target is untapped")
		}
	}
	for _, card := range g.Battlefield.Cards {
		if card.Name == "Rapid Augmenter" && card.Controller == me.ID && card.Counters[game.CounterPlusOne] != 2 {
			t.Errorf("Rapid Augmenter has %d +1/+1 counters, want 2", card.Counters[game.CounterPlusOne])
		}
	}
}

// Two taps of one target are still an object tie, so the batch asks.
// Tapping is idempotent (CR 701.26a), so the order can't show; telling
// the check so is left on #8578.
func TestJunkWinderTwiceAtTheSameTargetStillAsks(t *testing.T) {
	if _, _, _, first := t8578Tokens(t, 2, 1, func(int) int { return 0 }); first == nil {
		t.Fatal("two Junk Winder taps of one target did not ask")
	}
}
