package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crown_combat_test.go pins #7225 (Config.AttackForCrown) and #7226
// (Config.BlockForCrown) on boards cut down from the table2 audit's
// windows (seeds 310000–310015).

func noCrownAttack(c *heuristic.Config) { c.AttackForCrown = false }
func noCrownBlock(c *heuristic.Config)  { c.BlockForCrown = false }

// crownAttackBoard is seed 310011 turn 6 cut down: my Gonti (2/3) may
// attack seat 1, the monarch with only a tapped creature, or seat 2,
// open too and the bigger threat (more cards in hand, a bigger board).
func crownAttackBoard(t *testing.T, extra ...protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	cards := append([]protocol.CardView{
		creature(cardID(1), 0, "Gonti", 2, 3),
		creature(cardID(900), 1, "Palace Jailer", 2, 2, tapped()),
		creature(cardID(901), 2, "Regal Behemoth", 5, 5, tapped()),
		creature(cardID(902), 2, "Elf", 1, 1, tapped()),
	}, extra...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withHandCount(2)), newSeat(2, withHandCount(6)), newSeat(3, withLife(30))},
		withBattlefield(cards...), withTurn(6, 0, "declare_attackers"))
	v.Monarch = seatID(1).String()
	return v, []legal.Move{
		passMove(0),
		attackMove(t, 0, cardID(1), 1),
		attackMove(t, 0, cardID(1), 2),
		attackMove(t, 0, cardID(1), 3),
	}
}

func TestAttackGoesAtTheMonarch(t *testing.T) {
	v, moves := crownAttackBoard(t)
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat1") || !strings.Contains(d.Reason, "takes the monarch") {
		t.Fatalf("decided %q (%s); want the attack at the monarch", got, d.Reason)
	}
	off := decideWith(t, in, noCrownAttack)
	if got := chose(t, in, off); strings.Contains(got, "Seat1") {
		t.Fatalf("switch off: decided %q (%s); want the attack elsewhere", got, off.Reason)
	}
}

// Seed 310004 turn 6: the initiative's holder is open in the same way.
func TestAttackGoesAtTheInitiative(t *testing.T) {
	v, moves := crownAttackBoard(t)
	v.Monarch, v.Initiative = "", seatID(1).String()
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, "Seat1") || !strings.Contains(d.Reason, "takes the initiative") {
		t.Fatalf("decided %q (%s); want the attack at the initiative's holder", got, d.Reason)
	}
}

// An attack a blocker of the holder can stop earns nothing extra.
func TestAttackIntoABlockedMonarchEarnsNoCrown(t *testing.T) {
	v, moves := crownAttackBoard(t, creature(cardID(903), 1, "Throne Warden", 1, 4))
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if strings.Contains(d.Reason, "takes the") {
		t.Fatalf("decided %q (%s); want no crown credit past a blocker", chose(t, in, d), d.Reason)
	}
}

// A second attacker at a holder the swing already reaches earns nothing
// extra: the crown is taken once a combat.
func TestSecondAttackerAtTheMonarchEarnsNoCrown(t *testing.T) {
	v, moves := crownAttackBoard(t, creature(cardID(2), 0, "Stella Lee", 2, 2, tapped(), attacking(1)))
	in := input(0, v, moves...)
	d := decideWith(t, in, nil)
	if strings.Contains(d.Reason, "takes the") {
		t.Fatalf("decided %q (%s); want no second crown credit", chose(t, in, d), d.Reason)
	}
}

// When my attackers outnumber the holder's blockers, the one that makes
// the swing connect takes the crown.
func TestAttackerThatOutnumbersTheBlockersTakesTheCrown(t *testing.T) {
	v, moves := crownAttackBoard(t,
		creature(cardID(903), 1, "Throne Warden", 1, 4),
		creature(cardID(2), 0, "Stella Lee", 2, 2, tapped(), attacking(1)))
	moves = moves[:2] // pass, or Gonti at the monarch
	in := input(0, v, moves...)
	// The wide swing (attack_wide.go) sends it anyway; without it the
	// crown is what sends it.
	d := decideWith(t, in, func(c *heuristic.Config) { c.AttackWide = false })
	if !strings.Contains(d.Reason, "takes the monarch") {
		t.Fatalf("decided %q (%s); want the crown credited", chose(t, in, d), d.Reason)
	}
}

// crownBlocks is a blockTable with the bot holding the monarch or the
// initiative.
func crownBlocks(t *testing.T, b blockTable, monarch, initiative bool, tweak func(*heuristic.Config)) string {
	t.Helper()
	cards := append([]protocol.CardView{}, b.others...)
	for _, a := range b.attackers {
		a.Tapped = true
		a.AttackingTarget = seatID(0).String()
		cards = append(cards, a)
	}
	cards = append(cards, b.blockers...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(b.life)), newSeat(1, b.opp...), newSeat(2), newSeat(3)},
		withBattlefield(cards...), withTurn(9, 1, "declare_blockers"))
	if monarch {
		v.Monarch = seatID(0).String()
	}
	if initiative {
		v.Initiative = seatID(0).String()
	}
	var moves []legal.Move
	var names []string
	for _, a := range b.attackers {
		for _, blk := range b.blockers {
			moves = append(moves, blockMove(t, 0, blk.InstanceID, a.InstanceID))
			names = append(names, "Block "+a.Name+" with "+blk.Name)
		}
	}
	moves = append(moves, finishBlocksMove(0))
	names = append(names, "No blocks")
	in := input(0, v, moves...)
	d := decideWith(t, in, tweak)
	if d.Index < 0 || d.Index >= len(names) {
		t.Fatalf("decision index %d out of range", d.Index)
	}
	return names[d.Index]
}

// Seed 310014 turn 6: the monarch on 36, one 4/4 Elemental token at it,
// a 4/4 Crown-Hunter Hireling home.
func TestBlockKeepsTheMonarch(t *testing.T) {
	b := blockTable{
		life:      36,
		attackers: []protocol.CardView{asToken(creature(cardID(900), 1, "Elemental", 4, 4))},
		blockers:  []protocol.CardView{creature(cardID(1), 0, "Crown-Hunter Hireling", 4, 4)},
	}
	if got := crownBlocks(t, b, true, false, nil); got != "Block Elemental with Crown-Hunter Hireling" {
		t.Fatalf("chose %q; want the block that keeps the crown", got)
	}
	if got := crownBlocks(t, b, true, false, noCrownBlock); got != "No blocks" {
		t.Fatalf("switch off: chose %q; want No blocks as before", got)
	}
	if got := crownBlocks(t, b, false, false, nil); got != "No blocks" {
		t.Fatalf("no crown: chose %q; want No blocks", got)
	}
}

// Seed 310009 turn 8: the initiative on 38, Moraug (7/6) alone at it,
// two small creatures home. A chump keeps the initiative.
func TestChumpKeepsTheInitiative(t *testing.T) {
	b := blockTable{
		life:      38,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Moraug", 7, 6)},
		blockers: []protocol.CardView{
			creature(cardID(1), 0, "Seasoned Dungeoneer", 3, 4),
			asToken(creature(cardID(2), 0, "Soldier", 1, 1)),
		},
	}
	if got := crownBlocks(t, b, false, true, nil); !strings.HasPrefix(got, "Block Moraug") {
		t.Fatalf("chose %q; want a chump that keeps the initiative", got)
	}
	if got := crownBlocks(t, b, false, true, noCrownBlock); got != "No blocks" {
		t.Fatalf("switch off: chose %q; want No blocks as before", got)
	}
}

// Seed 310013 turn 8: Daredevil (2/1) and Yuma (6/6) at the monarch with
// one blocker home. The crown is gone either way, so the switch changes
// nothing.
func TestBlockLeavesALostCrownAlone(t *testing.T) {
	b := blockTable{
		life: 21,
		attackers: []protocol.CardView{
			creature(cardID(900), 1, "Dire Fleet Daredevil", 2, 1),
			creature(cardID(901), 1, "Yuma", 6, 6),
		},
		blockers: []protocol.CardView{creature(cardID(1), 0, "Garrulous Sycophant", 1, 3)},
	}
	on := crownBlocks(t, b, true, false, nil)
	off := crownBlocks(t, b, true, false, noCrownBlock)
	if on != off {
		t.Fatalf("chose %q with the switch and %q without; want the same", on, off)
	}
}

// A chump in front of a trampler still lets damage through: the crown
// goes anyway, and nothing is credited.
func TestChumpUnderATramplerKeepsNoCrown(t *testing.T) {
	b := blockTable{
		life:      36,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Moraug", 7, 6, keywords("trample"))},
		blockers:  []protocol.CardView{creature(cardID(1), 0, "Squire", 1, 2)},
	}
	if got := crownBlocks(t, b, true, false, nil); got != "No blocks" {
		t.Fatalf("chose %q; want No blocks under a trampler", got)
	}
}
