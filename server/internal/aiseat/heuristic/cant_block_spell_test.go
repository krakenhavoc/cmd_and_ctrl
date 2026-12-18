package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cant_block_spell_test.go — #6610: a spell that leaves the opponents no
// blockers this turn (Taunt from the Rampart) is a piece of the kill
// search.

func noCantBlockSpells() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.CantBlockSpells = false
	return heuristic.NewWithConfig(cfg)
}

// The judged window judged-c8901cf4-1735-s0 in small: a 10/10 flier
// into a seat at 9 that holds three flying chump blockers. Taunt from
// the Rampart leaves them unable to block, and the swing kills; the
// bot cast Havoc Eater.
func TestTauntOpensTheKill(t *testing.T) {
	taunt := spell(cardID(1), 0, "Taunt from the Rampart", "{3}{R}{W}")
	taunt.TypeLine = "Sorcery"
	taunt.Purpose = &protocol.PurposeView{OpponentsCantBlock: true}
	eater := creature(cardID(2), 0, "Havoc Eater", 4, 4)
	eater.ManaCost = "{5}{R}{R}"
	anya := creature(cardID(20), 0, "Anya, Merciless Angel", 10, 10, keywords("flying"))
	board := append(mountains(5, 40), anya,
		manaLand(cardID(50), 0, "Plains", "Basic Land — Plains", "{W}"),
		manaLand(cardID(51), 0, "Plains", "Basic Land — Plains", "{W}"),
		creature(cardID(60), 1, "Ethereal Investigator", 2, 3, keywords("flying")),
		creature(cardID(61), 1, "Spirit", 1, 1, keywords("flying")),
		creature(cardID(62), 1, "Final-Word Phantom", 1, 4, keywords("flying")))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(taunt, eater)), newSeat(1, withLife(9)), newSeat(2, withLife(19))},
		withBattlefield(board...), withTurn(10, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(2), "Cast Havoc Eater"),
		castMove(t, 0, cardID(1), "Cast Taunt from the Rampart"),
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 || !strings.Contains(why, "lethal line") {
		t.Fatalf("cast %q (%s), want Taunt for the kill", moves[i].Label, why)
	}
	if _, why := decideOn(t, noCantBlockSpells(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("CantBlockSpells off still saw the kill: %s", why)
	}

	// At 11 life the unblocked Angel is one short: no line.
	v.Seats[1].Life = 11
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("10 into 11 is no kill: %s", why)
	}
}
