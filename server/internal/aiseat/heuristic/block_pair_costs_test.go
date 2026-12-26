package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_pair_costs_test.go pins #8435 (Config.BlockPairTradeCosts and
// Config.BlockPairDeathCosts): the first half of a double block is priced
// with the costs its partner's block is charged when it completes the
// pair, so the bot does not begin a pair its partner then refuses.

func noPairTradeCosts(c *heuristic.Config) { c.BlockPairTradeCosts = false }
func noPairDeathCosts(c *heuristic.Config) { c.BlockPairDeathCosts = false }

// Seed 1640004, round 5, with the Warrior a card: Fertilid (6/6) attacks a
// seat on 34 holding Human Warrior (1/1) and Adeline (5/4, its commander).
// Together they kill Fertilid and both die, and each dies blocking alone.
// Whichever leads, the other's block pays its card, which at 34 makes the
// pair not worth beginning: neither is sent in alone.
func TestAPairIsChargedTheCardsItTrades(t *testing.T) {
	adeline := creature(cardID(2), 0, "Adeline, Resplendent Cathar", 5, 4, keywords("vigilance"))
	adeline.IsCommander = true
	b := blockTable{
		life:      34,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Fertilid", 6, 6)},
		blockers:  []protocol.CardView{creature(cardID(1), 0, "Human Warrior", 1, 1), adeline},
	}
	if got := b.decide(t, nil); got != "No blocks" {
		t.Fatalf("chose %q; want No blocks", got)
	}
	if got := b.decide(t, noPairTradeCosts); !strings.HasPrefix(got, "Block Fertilid") {
		t.Fatalf("switch off: chose %q; want the old first half of the pair", got)
	}
}

// The board as it was: the Warrior is Adeline's Human Warrior token. Each
// half dies blocking alone, so the half that leads decides what the other
// is charged. Led by the token, Adeline's block would pay her card and
// refuse; led by Adeline, the token's block pays nothing and completes the
// kill. So Adeline leads, and the token joins.
func TestAPairLeadsWithTheHalfWhosePartnerJoins(t *testing.T) {
	adeline := creature(cardID(2), 0, "Adeline, Resplendent Cathar", 5, 4, keywords("vigilance"))
	adeline.IsCommander = true
	warrior := asToken(creature(cardID(1), 0, "Human Warrior", 1, 1))
	b := blockTable{
		life:      34,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Fertilid", 6, 6)},
		blockers:  []protocol.CardView{warrior, adeline},
	}
	if got := b.decide(t, nil); got != "Block Fertilid with Adeline, Resplendent Cathar" {
		t.Fatalf("chose %q; want Adeline leading the pair", got)
	}
	if got := b.decide(t, noPairTradeCosts); got != "Block Fertilid with Human Warrior" {
		t.Fatalf("switch off: chose %q; want the old token lead", got)
	}
	adeline.BlockingTarget = cardID(900)
	b.blockers = []protocol.CardView{warrior}
	b.others = []protocol.CardView{adeline}
	if got := b.decide(t, nil); got != "Block Fertilid with Human Warrior" {
		t.Fatalf("partner's window: chose %q; want the token to complete the kill", got)
	}
}

// Seed 1641004, round 8 cut down: Syr Konrad (5/4) attacks a seat on 12
// while every creature death costs it 2 (Konrad and Falkenrath Noble).
// Erebor Flamesmith (2/1) and Pashalik Mons (2/2) kill Konrad together and
// both die, which the pair's price never charged. Netted of those 4 points
// the pair is worth less than one Goblin token chumping.
func TestAPairIsNettedOfTheDeathTriggersItFires(t *testing.T) {
	goblin := func(id string) protocol.CardView { return asToken(creature(id, 0, "Goblin", 1, 1)) }
	b := blockTable{
		life:      12,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Syr Konrad, the Grim", 5, 4)},
		blockers: []protocol.CardView{
			creature(cardID(1), 0, "Erebor Flamesmith", 2, 1),
			creature(cardID(2), 0, "Pashalik Mons", 2, 2),
			goblin(cardID(3)),
		},
		others: []protocol.CardView{deathDrainer(cardID(950), "Falkenrath Noble", 2)},
	}
	if got := b.decide(t, nil); got != "Block Syr Konrad, the Grim with Goblin" {
		t.Fatalf("chose %q; want the Goblin's chump", got)
	}
	if got := b.decide(t, noPairDeathCosts); got == "Block Syr Konrad, the Grim with Goblin" || got == "No blocks" {
		t.Fatalf("switch off: chose %q; want the old first half of the pair", got)
	}
}
