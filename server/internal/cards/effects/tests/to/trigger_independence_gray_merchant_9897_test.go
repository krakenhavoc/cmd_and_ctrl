package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_gray_merchant_9897_test.go — #9897 (trig132's
// audit): Gray Merchant of Asphodel's devotion drain was a closure, so a
// batch it was in asked "can't yet compare Gray Merchant of Asphodel's
// trigger". It is now DrainEachOpponentForDevotion: each opponent's loss of
// my devotion to black, counted as it resolves (the count Fanatic of
// Mogis's damage reads, #10346), then my gain of the total.

var t207Merchant = game.Card{Name: "Gray Merchant of Asphodel", TypeLine: "Creature — Zombie", ManaCost: "{3}{B}{B}", Power: 2, Toughness: 4, Colors: []string{"B"}}

func TestGrayMerchantRowDeclaresItsDrain9897(t *testing.T) {
	r := t10126Row(t, "Gray Merchant of Asphodel", game.FootprintLoseLifeEachOpponent, game.FootprintGainLife)
	if len(r.Footprint) == 2 && r.Footprint[0].AmountFromDevotion != "B" {
		t.Errorf("the loss is sized by %q, want devotion to black", r.Footprint[0].AmountFromDevotion)
	}
}

// Gray Merchant enters under Purphoros, God of the Forge: neither item
// changes my devotion to black, and both only take opponents' life, so
// both orders give the same game as the one nobody is asked about.
func TestGrayMerchantBesidePurphorosDoesNotAsk9897(t *testing.T) {
	b := t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Push(g, me, "Purphoros, God of the Forge", "Legendary Enchantment Creature — God", "{3}{R}", 6, 5)
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) { t10126Cast(t, g, me, t207Merchant) },
	}
	k8089Same(t, func(mode string) (bool, string) { return t10126Play(t, b, mode) })
}

// Altar of the Pantheon adds to devotion, which the count doesn't: the batch
// still asks, naming Gray Merchant.
func TestGrayMerchantBesideAltarOfThePantheonStillAsks9897(t *testing.T) {
	why, _ := t10126Why(t, t10126Board{
		setup: func(_ *testing.T, g *game.Game, me, _ *game.Player) {
			t10126Push(g, me, "Purphoros, God of the Forge", "Legendary Enchantment Creature — God", "{3}{R}", 6, 5)
			t10126Push(g, me, "Altar of the Pantheon", "Artifact", "{3}", 0, 0)
		},
		act: func(t *testing.T, g *game.Game, me, _ *game.Player) { t10126Cast(t, g, me, t207Merchant) },
	})
	if !strings.Contains(why, "Gray Merchant") {
		t.Errorf("asked %q, want Gray Merchant named", why)
	}
}
