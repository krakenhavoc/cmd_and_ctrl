package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_walker_test.go pins #6899: Config.BlockSavesWalkers (a block in
// front of an attacker at the bot's own planeswalker keeps loyalty, not
// life) and Config.BlockPairLeadsBest (the better half of a double
// block is declared first).

// tezzeretBoard is judged-221bc386-1428-s2 cut down: the bot on 54 with
// Tezzeret on 4 loyalty and an untapped Thopter token; Butcher of
// Malakir (5/4 flying) attacks Tezzeret, and extra attack the same
// walker.
func tezzeretBoard(t *testing.T, extra ...protocol.CardView) (protocol.GameView, string, string) {
	t.Helper()
	tez := walkerCard(cardID(1), 0, "Tezzeret the Seeker", 4)
	thopter := creature(cardID(2), 0, "Thopter", 2, 2, keywords("flying"))
	thopter.IsToken = true
	butcher := creature(cardID(900), 1, "Butcher of Malakir", 5, 4, keywords("flying"), tapped())
	butcher.AttackingTarget = tez.InstanceID
	cards := append([]protocol.CardView{tez, thopter, butcher}, extra...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(54)), newSeat(1), newSeat(2)},
		withBattlefield(cards...), withTurn(30, 1, "declare_blockers"))
	return v, thopter.InstanceID, butcher.InstanceID
}

func TestATokenChumpsToKeepMyPlaneswalker(t *testing.T) {
	v, thopter, butcher := tezzeretBoard(t)
	in := input(0, v, blockMove(t, 0, thopter, butcher), finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.HasPrefix(got, "Block") || !strings.Contains(d.Reason, "planeswalker") {
		t.Fatalf("chose %q (%s); want the Thopter in front of Butcher to keep Tezzeret", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockSavesWalkers = false })
	if got := chose(t, in, off); strings.HasPrefix(got, "Block") {
		t.Fatalf("knob off: chose %q (%s); want the old no-block at 54 life", got, off.Reason)
	}
}

// A second attacker at Tezzeret that kills it alone leaves the block
// nothing to keep.
func TestNoChumpForAPlaneswalkerThatDiesAnyway(t *testing.T) {
	ape := creature(cardID(901), 1, "Ape", 4, 4, tapped())
	ape.AttackingTarget = cardID(1)
	v, thopter, butcher := tezzeretBoard(t, ape)
	in := input(0, v, blockMove(t, 0, thopter, butcher), finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.HasPrefix(got, "Block") {
		t.Fatalf("chose %q (%s); want no block, the Ape kills Tezzeret anyway", got, d.Reason)
	}
}

// judged-411bb216-705-s0 cut down: Y'shtola (2/4, a commander) attacks
// a seat on 31 with Witty Roastmaster (3/2) and Weftstalker Ardent (2/3)
// untapped. Together they kill her, so both halves of the double block
// score the same; Roastmaster is listed first. Ardent alone lives and
// stops the damage, Roastmaster alone dies for nothing, so Ardent goes
// first.
func TestADoubleBlockLeadsWithTheBlockerThatLives(t *testing.T) {
	yshtola := creature(cardID(900), 1, "Y'shtola, Night's Blessed", 2, 4, keywords("vigilance"), commander())
	yshtola.AttackingTarget = seatID(0).String()
	roast := creature(cardID(1), 0, "Witty Roastmaster", 3, 2)
	ardent := creature(cardID(2), 0, "Weftstalker Ardent", 2, 3)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(31)), newSeat(1), newSeat(2)},
		withBattlefield(yshtola, roast, ardent), withTurn(17, 1, "declare_blockers"))
	in := input(0, v,
		blockMove(t, 0, roast.InstanceID, yshtola.InstanceID),
		blockMove(t, 0, ardent.InstanceID, yshtola.InstanceID),
		finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, ardent.InstanceID) {
		t.Fatalf("chose %q (%s); want Weftstalker Ardent first", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockPairLeadsBest = false })
	if got := chose(t, in, off); !strings.Contains(got, roast.InstanceID) {
		t.Fatalf("knob off: chose %q (%s); want the old first-listed Roastmaster", got, off.Reason)
	}
}

// #7139 (Config.BlockKeepsWalkerAlive). judged-e9b379f8-716-s2 cut down:
// Teysa (2/4) and Elas il-Kor (4/4 deathtouch) attack a Lord Windgrace on
// 4 loyalty. Lotus Cobra in front of Elas dies and leaves him on 2.
func TestAChumpThatLeavesMyPlaneswalkerOnTwoLoyaltyKeepsIt(t *testing.T) {
	windgrace := walkerCard(cardID(1), 0, "Lord Windgrace", 4)
	cobra := creature(cardID(2), 0, "Lotus Cobra", 2, 1)
	teysa := creature(cardID(900), 1, "Teysa Karlov", 2, 4, tapped())
	elas := creature(cardID(901), 1, "Elas il-Kor", 4, 4, keywords("deathtouch"), tapped())
	teysa.AttackingTarget, elas.AttackingTarget = windgrace.InstanceID, windgrace.InstanceID
	board := func(cs ...protocol.CardView) aiseat.Input {
		v := newView([]protocol.PlayerView{newSeat(0, withLife(37)), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(cs...), withTurn(20, 1, "declare_blockers"))
		return input(0, v,
			blockMove(t, 0, cobra.InstanceID, teysa.InstanceID),
			blockMove(t, 0, cobra.InstanceID, elas.InstanceID),
			finishBlocksMove(0))
	}
	in := board(windgrace, cobra, teysa, elas)
	if d := decideWith(t, in, nil); d.Index != 1 {
		t.Fatalf("chose %q (%s); want Lotus Cobra in front of Elas", chose(t, in, d), d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockKeepsWalkerAlive = false })
	if got := chose(t, in, off); got != "No blocks" {
		t.Fatalf("knob off: chose %q (%s); want the old no-block for half a walker", got, off.Reason)
	}
	// With a third attacker he dies either way, and the Cobra stays home.
	third := creature(cardID(902), 1, "Ape", 3, 3, tapped())
	third.AttackingTarget = windgrace.InstanceID
	in = board(windgrace, cobra, teysa, elas, third)
	if d := decideWith(t, in, nil); chose(t, in, d) != "No blocks" {
		t.Fatalf("chose %q (%s); want no block, he dies anyway", chose(t, in, d), d.Reason)
	}
}

// blocks1's t01w10 cut down: a 9/4 flier attacks Sorin (5) and the only
// flier the bot has is a Faerie Rogue token. A 6/3 attacks the bot too,
// with a Vampire token already in front of it; the Rogue or Blood Artist
// finishes it. Blood Artist does, and the Rogue keeps Sorin.
func rogueBoard(t *testing.T) aiseat.Input {
	t.Helper()
	sorin := walkerCard(cardID(1), 0, "Sorin, Lord of Innistrad", 5)
	rogue := creature(cardID(2), 0, "Faerie Rogue", 2, 1, keywords("flying"))
	rogue.IsToken = true
	artist := creature(cardID(3), 0, "Blood Artist", 1, 1)
	vampire := creature(cardID(4), 0, "Vampire", 2, 1)
	vampire.IsToken = true
	angel := creature(cardID(900), 1, "Angelic Sell-Sword", 9, 4, keywords("flying"), tapped())
	angel.AttackingTarget = sorin.InstanceID
	brute := creature(cardID(901), 1, "Brute", 6, 3, tapped())
	brute.AttackingTarget = seatID(0).String()
	vampire.BlockingTarget = brute.InstanceID
	v := newView([]protocol.PlayerView{newSeat(0, withLife(37)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(sorin, rogue, artist, vampire, angel, brute), withTurn(36, 1, "declare_blockers"))
	return input(0, v,
		blockMove(t, 0, rogue.InstanceID, angel.InstanceID),
		blockMove(t, 0, rogue.InstanceID, brute.InstanceID),
		blockMove(t, 0, artist.InstanceID, brute.InstanceID),
		finishBlocksMove(0))
}

func TestTheOnlyBlockerThatKeepsMyPlaneswalkerIsNotSpentElsewhere(t *testing.T) {
	in := rogueBoard(t)
	if d := decideWith(t, in, nil); d.Index != 0 && d.Index != 2 {
		t.Fatalf("chose %q (%s); want the Rogue left for the Sell-Sword", chose(t, in, d), d.Reason)
	}
	// #7913's floor (BlockKeepsWalkerAtCost) prices Sorin's block up too,
	// so the old play needs both off.
	if off := decideWith(t, in, func(c *heuristic.Config) { c.BlockKeepsWalkerAlive, c.BlockKeepsWalkerAtCost = false, false }); off.Index != 1 {
		t.Fatalf("knob off: chose %d (%s); want the old Rogue in front of the brute", off.Index, off.Reason)
	}
}
