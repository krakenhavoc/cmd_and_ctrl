package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_seen_trick_test.go pins Config.BlockTrickReadsSeenHand
// (block_seen_trick.go, #9257, #8362 look-ahead, ADR 0247 §3): a block's trick
// risk reads the cards of the attacker's controller's hand the bot has
// seen, and nothing it has not.

func noSeenTrick(c *heuristic.Config) { c.BlockTrickReadsSeenHand = false }

// seenForest is an untapped Forest of seat 1's.
func seenForest(id string) protocol.CardView {
	return land(id, 1, func(c *protocol.CardView) {
		c.Name = "Forest"
		c.ManaAbilities[0].Produced = "{G}"
	})
}

// theirs makes c a card of seat 1's, known to the bot or not.
func theirs(c protocol.CardView, known bool) protocol.CardView {
	c.Owner, c.Controller = seatID(1).String(), seatID(1).String()
	c.KnownByYou = known
	return c
}

// seenTrickBlock is the bot's answer to a 3/3 attacking it at 40 with
// its 2/5 home, against seat 1's hand and lands.
func seenTrickBlock(t *testing.T, hand []protocol.CardView, lands []protocol.CardView, tweak func(*heuristic.Config)) string {
	t.Helper()
	b := blockTable{
		life:      40,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Ogre", 3, 3)},
		blockers:  []protocol.CardView{creature(cardID(1), 0, "Wall Warden", 2, 5)},
		opp:       []seatOpt{withHand(hand...)},
		others:    lands,
	}
	return b.decide(t, tweak)
}

// A Giant Growth the bot has seen in the attacker's hand, with a Forest
// open, kills the 2/5 that blocks: it stays home. Switched off, the block
// is a free survivor's and is made into the trick.
func TestBlockReadsASeenGiantGrowth(t *testing.T) {
	hand := []protocol.CardView{theirs(giantGrowth(cardID(950)), true), theirs(protocol.CardView{InstanceID: cardID(951)}, false)}
	lands := []protocol.CardView{seenForest(cardID(960))}
	if got := seenTrickBlock(t, hand, lands, nil); got != "No blocks" {
		t.Fatalf("chose %q; a seen Giant Growth makes the Ogre a 6/6 that kills the Warden", got)
	}
	if got := seenTrickBlock(t, hand, lands, noSeenTrick); got != "Block Ogre with Wall Warden" {
		t.Fatalf("switch off: chose %q; want the old free block", got)
	}
}

// Controls: the same Giant Growth with the Forest tapped can't be cast,
// and one the bot has not seen (the view should never name it; this one
// does) is not read. Both block as before.
func TestBlockIgnoresAnUncastableOrUnseenPump(t *testing.T) {
	tappedForest := seenForest(cardID(960))
	tappedForest.Tapped = true
	for _, tc := range []struct {
		name  string
		hand  []protocol.CardView
		lands []protocol.CardView
	}{
		{"tapped out", []protocol.CardView{theirs(giantGrowth(cardID(950)), true), theirs(protocol.CardView{InstanceID: cardID(951)}, false)}, []protocol.CardView{tappedForest, land(cardID(961), 1)}},
		{"unseen", []protocol.CardView{theirs(giantGrowth(cardID(950)), false), theirs(protocol.CardView{InstanceID: cardID(951)}, false)}, []protocol.CardView{seenForest(cardID(960))}},
	} {
		on, off := seenTrickBlock(t, tc.hand, tc.lands, nil), seenTrickBlock(t, tc.hand, tc.lands, noSeenTrick)
		if on != off || on != "Block Ogre with Wall Warden" {
			t.Errorf("%s: chose %q on and %q off; want the free block both ways", tc.name, on, off)
		}
	}
}

// A prowess attacker is charged the board's trick risk. When the bot has
// seen every card in that hand and none can be cast in combat (a sorcery
// and a creature), there is no trick: the risk is gone.
func TestBlockKnowsAWholeHandHoldsNoTrick(t *testing.T) {
	sorcery := spell(cardID(950), 1, "Rampant Growth", "{1}{G}")
	sorcery.TypeLine = "Sorcery"
	bear := creature(cardID(951), 1, "Grizzly Bears", 2, 2)
	b := func(hand []protocol.CardView, tweak func(*heuristic.Config)) string {
		return blockTable{
			life:      28,
			attackers: []protocol.CardView{creature(cardID(900), 1, "Monastery Mentor", 2, 4, keywords("prowess"))},
			blockers:  []protocol.CardView{creature(cardID(1), 0, "Harmonic Prodigy", 1, 3)},
			opp:       []seatOpt{withHand(hand...)},
			others:    []protocol.CardView{seenForest(cardID(960)), seenForest(cardID(961))},
		}.decide(t, tweak)
	}
	known := []protocol.CardView{theirs(sorcery, true), theirs(bear, true)}
	if got := b(known, nil); got != "Block Monastery Mentor with Harmonic Prodigy" {
		t.Fatalf("chose %q; a hand known to hold no trick risks nothing", got)
	}
	if got := b(known, noSeenTrick); got != "No blocks" {
		t.Fatalf("switch off: chose %q; want the old No blocks", got)
	}
	// One card unseen: the board's guess stands.
	partly := []protocol.CardView{theirs(sorcery, true), theirs(protocol.CardView{InstanceID: cardID(951)}, false)}
	if on, off := b(partly, nil), b(partly, noSeenTrick); on != off {
		t.Fatalf("one card unseen: chose %q on and %q off; want the same", on, off)
	}
}
