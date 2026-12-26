package heuristic_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// grant_double_strike_test.go pins #8564's Config.GrantsReadDoubleStrike
// (grant_double_strike.go) on bot199's audit positions: four seats, the
// bot on 40, seat 1 attacking it with a 3/3 double striker and holding
// three cards. The bot has a Forest and a {G} pump instant in hand.

func noGrantDoubleStrike(c *heuristic.Config) { c.GrantsReadDoubleStrike = false }

// grantDSTable is the board: the attacker, the bot's blocker (already
// blocking it when blocked is set) and a {G} instant giving pump.
func grantDSTable(blocked bool, blk protocol.CardView, pump *protocol.PumpView) (protocol.GameView, protocol.CardView, protocol.CardView, protocol.CardView) {
	tr := trick(cardID(90), "Pump", "{G}", "benefit", pump)
	tr.LegalTargets = &protocol.LegalTargetsView{Cards: []string{blk.InstanceID}}
	forest := land(cardID(91), 0, func(c *protocol.CardView) {
		c.Name = "Forest"
		c.ManaAbilities[0].Produced = "{G}"
	})
	atk := creature(cardID(900), 1, "Double Striker", 3, 3, keywords("double strike"), tapped(), attacking(0))
	if blocked {
		blk.BlockingTarget = atk.InstanceID
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(tr), withLife(40)), newSeat(1, withHandCount(3)), newSeat(2), newSeat(3)},
		withBattlefield(forest, atk, blk), withTurn(9, 1, "declare_blockers"))
	v.Turn.PriorityHolder = 0
	return v, atk, blk, tr
}

// After the block, +2/+2 on the 3/4 makes a 5/6, and the double
// striker's 3 + 3 still kills it: the card is kept. With the switch off
// the 3 is read once and the pump is cast.
func TestAPumpThatADoubleStrikerStillOutdamagesIsKept(t *testing.T) {
	v, _, blk, tr := grantDSTable(true, creature(cardID(1), 0, "Wall", 3, 4), &protocol.PumpView{Power: 2, Toughness: 2})
	in := input(0, v, passMove(0), castMove(t, 0, tr.InstanceID, "Cast Pump", cardTarget(blk.InstanceID)))
	if d := decideWith(t, in, nil); d.Index != 0 {
		t.Fatalf("cast the +2/+2 (%s); 6 double-strike damage still kills the 5/6", d.Reason)
	}
	if d := decideWith(t, in, noGrantDoubleStrike); d.Index != 1 {
		t.Fatalf("switch off: passed (%s); want the old read, a pump that saves the Wall", d.Reason)
	}
}

// +0/+3 makes a 3/7, which does outlast 6: that one is still cast.
func TestAPumpThatOutlastsBothHitsIsStillCast(t *testing.T) {
	v, _, blk, tr := grantDSTable(true, creature(cardID(1), 0, "Wall", 3, 4), &protocol.PumpView{Toughness: 3})
	in := input(0, v, passMove(0), castMove(t, 0, tr.InstanceID, "Cast Pump", cardTarget(blk.InstanceID)))
	if d := decideWith(t, in, nil); d.Index != 1 {
		t.Fatalf("kept the +0/+3 (%s); the 3/7 outlasts 3 + 3 and kills the 3/3", d.Reason)
	}
}

// At declare blockers the same block is a trade, not one the +2/+2 saves.
func TestABlockOfADoubleStrikerIsNotSavedByAPumpItOutdamages(t *testing.T) {
	v, atk, blk, _ := grantDSTable(false, creature(cardID(1), 0, "Wall", 3, 4), &protocol.PumpView{Power: 2, Toughness: 2})
	in := input(0, v, blockMove(t, 0, blk.InstanceID, atk.InstanceID), finishBlocksMove(0))
	if d := decideWith(t, in, nil); strings.Contains(d.Reason, "saved by a spell in hand") {
		t.Fatalf("block priced %q; the +2/+2 does not save the Wall from 6 damage", d.Reason)
	}
	if d := decideWith(t, in, noGrantDoubleStrike); !strings.Contains(d.Reason, "saved by a spell in hand") {
		t.Fatalf("switch off: block priced %q; want the old 'saved by a spell in hand'", d.Reason)
	}
}

// A 4/7 in front of the 3/3 double striker lives by one point (7 − 6), so
// a pump from the attacker's three cards and open mana kills it: the
// block carries trickRisk. Read once, it had 4 to spare and none. A free
// block like this one is spared the risk by BlockFreeSurvivors (#7235),
// so that is turned off here to show trickRisk's own read.
func TestADoubleStrikersBlockerThatLivesByOneCarriesTheTrickRisk(t *testing.T) {
	wall := creature(cardID(1), 0, "Wall", 4, 7)
	atk := creature(cardID(900), 1, "Double Striker", 3, 3, keywords("double strike"))
	b := blockTable{
		life:      40,
		attackers: []protocol.CardView{atk},
		blockers:  []protocol.CardView{wall},
		others:    []protocol.CardView{land(cardID(30), 1), land(cardID(31), 1)},
		opp:       []seatOpt{withHandCount(3)},
	}
	noFree := func(c *heuristic.Config) { c.BlockFreeSurvivors = false }
	on := blockScore(t, b, noFree)
	off := blockScore(t, b, func(c *heuristic.Config) { noFree(c); noGrantDoubleStrike(c) })
	if !(on < off) {
		t.Fatalf("block scored %.2f with the switch, %.2f without; want the trick risk charged", on, off)
	}
}

// blockScore is the score in the reason of b's first block move.
func blockScore(t *testing.T, b blockTable, tweak func(*heuristic.Config)) float64 {
	t.Helper()
	cards := append([]protocol.CardView{}, b.others...)
	a := b.attackers[0]
	a.Tapped = true
	a.AttackingTarget = seatID(0).String()
	cards = append(cards, a)
	cards = append(cards, b.blockers...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(b.life)), newSeat(1, b.opp...), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(9, 1, "declare_blockers"))
	in := input(0, v, blockMove(t, 0, b.blockers[0].InstanceID, a.InstanceID), finishBlocksMove(0))
	d := decideWith(t, in, tweak)
	if d.Index != 0 {
		t.Fatalf("did not block (%s); the free kill should still be taken", d.Reason)
	}
	return reasonScore(t, d.Reason)
}

// reasonScore reads the trailing "(+1.23)" or "(−1.23)" of a reason.
func reasonScore(t *testing.T, reason string) float64 {
	t.Helper()
	i := strings.LastIndex(reason, "(")
	j := strings.LastIndex(reason, ")")
	if i < 0 || j < i {
		t.Fatalf("no score in %q", reason)
	}
	num := strings.Replace(reason[i+1:j], "−", "-", 1)
	f, err := strconv.ParseFloat(num, 64)
	if err != nil {
		t.Fatalf("no score in %q: %v", reason, err)
	}
	return f
}
