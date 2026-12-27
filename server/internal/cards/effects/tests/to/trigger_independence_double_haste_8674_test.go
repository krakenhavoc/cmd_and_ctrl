package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_double_haste_8674_test.go — two Rapid Augmenters
// (#8674, data124, seed 12240303 round 6): one Kykar Spirit token entering gave
// four triggers, each Augmenter's haste on the Spirit and each one's counter
// on itself, and the batch asked "These triggers both change Spirit" three
// times in one turn. Two grants of the same keyword until end of turn to
// one object leave it the same whichever goes first.

// doubleAugmenterTokens puts the given permanents under me, then creates one
// 1/1 white Spirit with flying for me, and returns the token and the first
// order prompt with the stack settled.
func doubleAugmenterTokens(t *testing.T, beside ...[2]string) (*game.Game, uuid.UUID, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	for _, b := range beside {
		pushUpkeepCard(t, g, me, b[0], b[1])
	}
	effectstest.ToMain(t, g)
	t8341Settle(t, g)
	var token uuid.UUID
	g.WithWriteLock(func() {
		ids, err := g.CreateTokensForEffect(me.ID, effects.TokenCard("1/1 white Spirit with flying"), 1, game.TokenEntryOptions{})
		if err != nil || len(ids) != 1 {
			t.Fatalf("token: %v %v", ids, err)
		}
		token = ids[0]
	})
	return g, token, t8341Settle(t, g)
}

var twoAugmenters = [][2]string{
	{"Rapid Augmenter", "Creature — Otter Artificer"},
	{"Rapid Augmenter", "Creature — Otter Artificer"},
}

func TestTwoRapidAugmentersHasteOnOneTokenDoesNotAsk(t *testing.T) {
	g, token, first := doubleAugmenterTokens(t, twoAugmenters...)
	if first != nil {
		t.Fatalf("the batch asked: %q", first.TriggerOrderWhy)
	}
	if !effectstest.HasKeywordOf(g, token, "haste") {
		t.Error("the Spirit did not gain haste")
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Rapid Augmenter" && c.Counters[game.CounterPlusOne] != 1 {
			t.Errorf("a Rapid Augmenter has %d +1/+1 counters, want 1", c.Counters[game.CounterPlusOne])
		}
	}
}

// Trostani's "gain life equal to its toughness" reads the Spirit, which the
// hastes write: that pair still ties, so the batch still asks.
func TestTwoRapidAugmentersStillAskBesideAReadOfTheToken(t *testing.T) {
	_, _, first := doubleAugmenterTokens(t, append(twoAugmenters, [2]string{"Trostani, Selesnya's Voice", "Legendary Creature — Dryad"})...)
	if first == nil {
		t.Fatal("no prompt beside Trostani, want one")
	}
}
