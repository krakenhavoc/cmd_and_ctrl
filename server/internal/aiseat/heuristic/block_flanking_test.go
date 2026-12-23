package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_flanking_test.go is Config.BlockReadsFlanking (block_flanking.go,
// #7141), on boards cut down from judged45's judged-f00392f8-928-s3 and
// judged41's judged-a36f079e-754-s3.

func flankBlind(c *heuristic.Config) { c.BlockReadsFlanking = false }

// flankingCavalier is Gustcloak Cavalier with n instances of flanking.
func flankingCavalier(n int) protocol.CardView {
	c := creature(cardID(900), 1, "Gustcloak Cavalier", 2, 2)
	c.ManaCost = "{3}{W}{W}"
	for range n {
		c.Abilities = append(c.Abilities, "flanking")
	}
	return c
}

// A 2/4 blocks the 2/1 it kills, not the flanker it would meet as a 1/3.
func TestAFlankerIsNotKilledByAShrunkBlocker(t *testing.T) {
	b := blockTable{
		life:      32,
		attackers: []protocol.CardView{flankingCavalier(1), creature(cardID(901), 1, "Knight of Glory", 2, 1)},
		blockers:  []protocol.CardView{creature(cardID(1), 0, "Glamer Spinners", 2, 4)},
	}
	b.attackers[1].ManaCost = "{1}{W}"
	if got := b.decide(t, nil); got != "Block Knight of Glory with Glamer Spinners" {
		t.Errorf("chose %q, want the Knight it kills", got)
	}
	if got := b.decide(t, flankBlind); got != "Block Gustcloak Cavalier with Glamer Spinners" {
		t.Errorf("switch off: chose %q, want the old pick, blind to flanking", got)
	}
}

// Two 1/1s die to flanking before damage: no double block to kill.
func TestTwoOneOnesDoNotGangAFlanker(t *testing.T) {
	b := blockTable{
		life:      36,
		attackers: []protocol.CardView{flankingCavalier(1)},
		blockers: []protocol.CardView{
			asToken(creature(cardID(1), 0, "Goblin Army", 1, 1)),
			asToken(creature(cardID(2), 0, "Goblin", 1, 1)),
		},
	}
	if got := b.decide(t, nil); got != "No blocks" {
		t.Errorf("chose %q, want no block at 36 life", got)
	}
	if got := b.decide(t, flankBlind); got == "No blocks" {
		t.Error("switch off: no block, want the old double block to kill")
	}
}

// The other way round: a blocker still big enough at -1/-1, and one with
// flanking of its own (CR 702.25a), take the flanker as before.
func TestABlockerFlankingDoesNotBeatStillBlocks(t *testing.T) {
	big := creature(cardID(1), 0, "Hill Giant", 3, 4)
	knight := creature(cardID(1), 0, "Benalish Cavalry", 2, 3)
	knight.Abilities = []string{"flanking"}
	for _, blk := range []protocol.CardView{big, knight} {
		b := blockTable{
			life:      32,
			attackers: []protocol.CardView{flankingCavalier(1)},
			blockers:  []protocol.CardView{blk},
		}
		if got, want := b.decide(t, nil), "Block Gustcloak Cavalier with "+blk.Name; got != want {
			t.Errorf("chose %q, want %q", got, want)
		}
	}
}

// Each instance shrinks the blocker again (CR 702.25b): the 3/4 meets a
// double flanker as a 1/2 and dies for nothing.
func TestEachInstanceOfFlankingShrinks(t *testing.T) {
	b := blockTable{
		life:      32,
		attackers: []protocol.CardView{flankingCavalier(2)},
		blockers:  []protocol.CardView{creature(cardID(1), 0, "Hill Giant", 3, 4)},
	}
	if got := b.decide(t, nil); got != "No blocks" {
		t.Errorf("chose %q, want no block", got)
	}
}

// A blocker flanking kills has still blocked: at 2 life the 1/1 chumps.
func TestAChumpOfAFlankerStillSavesTheBot(t *testing.T) {
	b := blockTable{
		life:      2,
		attackers: []protocol.CardView{flankingCavalier(1)},
		blockers:  []protocol.CardView{asToken(creature(cardID(1), 0, "Goblin", 1, 1))},
	}
	if got := b.decide(t, nil); got != "Block Gustcloak Cavalier with Goblin" {
		t.Errorf("chose %q, want the chump that keeps the bot alive", got)
	}
}

func TestBlockReadsFlankingDefaults(t *testing.T) {
	if !heuristic.DefaultConfig().BlockReadsFlanking {
		t.Error("DefaultConfig has BlockReadsFlanking off")
	}
	if heuristic.BaselineConfig().BlockReadsFlanking {
		t.Error("BaselineConfig has BlockReadsFlanking on")
	}
}
