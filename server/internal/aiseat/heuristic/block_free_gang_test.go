package heuristic_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_free_gang_test.go pins Config.BlockFreeGangKills
// (block_free_gang.go, #7141) on a board cut down from blocks1's t13w05
// (seed 142308, round 11, seat 3, orzhov-aristocrats): a 5/5 commander
// attacks the bot, whose Spirit tokens die for free under its own
// Dictate of Erebos doubled by Teysa Karlov. The bot chumped with one
// Spirit; five of them kill the commander, and every token that dies
// makes each opponent sacrifice two creatures.

// declareAll runs the block step to its end: each block the bot picks is
// put on the board and offered no more, until it finishes. It returns
// the blocks declared, as "attacker<-blocker" names.
func (b blockTable) declareAll(t *testing.T, tweak func(*heuristic.Config)) []string {
	t.Helper()
	var got []string
	blocking := map[string]string{}
	for range 20 {
		cards := append([]protocol.CardView{}, b.others...)
		for _, a := range b.attackers {
			a.Tapped = true
			a.AttackingTarget = seatID(0).String()
			cards = append(cards, a)
		}
		for _, blk := range b.blockers {
			blk.BlockingTarget = blocking[blk.InstanceID]
			cards = append(cards, blk)
		}
		me := newSeat(0, withLife(b.life))
		v := newView([]protocol.PlayerView{me, newSeat(1, b.opp...), newSeat(2), newSeat(3)},
			withBattlefield(cards...), withTurn(9, 1, "declare_blockers"))
		var moves []legal.Move
		type pick struct{ atk, blk protocol.CardView }
		var picks []pick
		for _, a := range b.attackers {
			for _, blk := range b.blockers {
				if blocking[blk.InstanceID] != "" {
					continue
				}
				moves = append(moves, blockMove(t, 0, blk.InstanceID, a.InstanceID))
				picks = append(picks, pick{a, blk})
			}
		}
		moves = append(moves, finishBlocksMove(0))
		d := decideWith(t, input(0, v, moves...), tweak)
		if d.Index == len(picks) {
			return got
		}
		if d.Index < 0 || d.Index > len(picks) {
			t.Fatalf("decision index %d out of range", d.Index)
		}
		pk := picks[d.Index]
		blocking[pk.blk.InstanceID] = pk.atk.InstanceID
		got = append(got, fmt.Sprintf("%s<-%s (%s)", pk.atk.Name, pk.blk.Name, d.Reason))
	}
	t.Fatal("the block step did not end")
	return nil
}

func dictateBoard() blockTable {
	remove := []string{"remove"}
	dictate := protocol.CardView{InstanceID: cardID(10), Name: "Dictate of Erebos", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment", KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "each opponent sacrifices a creature",
			Purpose: &protocol.PurposeView{DeathPayoff: true, Answers: &remove}}}}
	teysa := creature(cardID(12), 0, "Teysa Karlov", 2, 4, tapped())
	teysa.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	var spirits []protocol.CardView
	for i := range 6 {
		spirits = append(spirits, asToken(creature(cardID(1+i), 0, "Spirit", 1, 1, keywords("flying"))))
	}
	spirits = append(spirits, asToken(creature(cardID(7), 0, "Faerie Rogue", 1, 1, keywords("flying"))))
	b := blockTable{
		life:      30,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Valgavoth", 5, 5, commander())},
		blockers:  spirits,
		others: []protocol.CardView{dictate, teysa,
			creature(cardID(901), 1, "Bear", 2, 2), creature(cardID(902), 1, "Ogre", 3, 3),
			creature(cardID(903), 2, "Bear", 2, 2), creature(cardID(904), 3, "Bear", 2, 2)},
		opp: []seatOpt{withHandCount(2)},
	}
	return b
}

func TestFreeDeathsGangUpOnTheCommander(t *testing.T) {
	b := dictateBoard()
	got := b.declareAll(t, nil)
	if len(got) != 5 || !strings.HasPrefix(got[4], "Valgavoth<-") || !strings.Contains(got[4], "gang block to kill") {
		t.Fatalf("declared %q; want five tokens on Valgavoth, the last one the kill", got)
	}
	// #7723's BlockDeathSurplus builds the same gang from what each
	// token's death pays past the token, so both go off.
	off := b.declareAll(t, func(c *heuristic.Config) { c.BlockFreeGangKills, c.BlockDeathSurplus = false, false })
	if len(off) != 1 {
		t.Fatalf("switch off: declared %q; want the old single chump", off)
	}
}

// Without the payoffs a token's death costs something, and one chump
// is all the bot spends at 30.
func TestPaidDeathsDoNotGangUp(t *testing.T) {
	b := dictateBoard()
	b.others = b.others[2:]
	if got := b.declareAll(t, nil); len(got) > 1 {
		t.Fatalf("no Dictate or Teysa: declared %q; want at most one chump", got)
	}
}

// Too few free blockers to kill it: no step is credited a kill.
func TestAGangThatCannotKillIsNotCredited(t *testing.T) {
	b := dictateBoard()
	b.blockers = b.blockers[:3]
	for _, s := range b.declareAll(t, nil) {
		if strings.Contains(s, "gang block to kill") {
			t.Fatalf("three 1/1s on a 5/5: declared %q as a kill", s)
		}
	}
}
