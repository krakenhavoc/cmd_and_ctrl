package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_gang_pair_test.go pins #7729 (Config.BlockGangPairKills): two
// additions to a block that complete its kill together, and
// Config.CounterDamageDoublers: Uncivil Unrest's double read on an
// attacker with a +1/+1 counter.

// uncivilUnrest is the opposing doubler as the catalog declares it.
func uncivilUnrest(controller int) protocol.CardView {
	c := enchantment(cardID(950), controller, "Uncivil Unrest", "{4}{R}")
	c.Purpose = &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Times: 2, PlusOneCounterSources: true}}
	return c
}

// judged-cd78457d-2571-s1 at a readable size: B'Elanna Torres (6/6 with
// four +1/+1 counters, Uncivil Unrest behind her) attacks a seat on 17
// that blocks with Yargle (3/9). Vizier of the Anointed (2/4) and
// Blistercoil Weird (1/1) add 3 to Yargle's 3: she dies. offerWeird
// false leaves the Weird out of the moves.
func gangPairInput(t *testing.T, offerWeird bool) aiseat.Input {
	t.Helper()
	belanna := creature(cardID(900), 1, "B'Elanna Torres, Scrapper", 6, 6)
	belanna.Counters = map[string]int{"+1/+1": 4}
	belanna.Tapped = true
	belanna.AttackingTarget = seatID(0).String()
	yargle := creature(cardID(1), 0, "Yargle, Goliath of Otaria", 3, 9)
	yargle.BlockingTarget = belanna.InstanceID
	vizier := creature(cardID(2), 0, "Vizier of the Anointed", 2, 4)
	weird := creature(cardID(3), 0, "Blistercoil Weird", 1, 1)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(17)), newSeat(1)},
		withBattlefield(belanna, uncivilUnrest(1), yargle, vizier, weird), withTurn(16, 1, "declare_blockers"))
	if offerWeird {
		return input(0, v,
			blockMove(t, 0, vizier.InstanceID, belanna.InstanceID),
			blockMove(t, 0, weird.InstanceID, belanna.InstanceID),
			finishBlocksMove(0))
	}
	return input(0, v, blockMove(t, 0, vizier.InstanceID, belanna.InstanceID), finishBlocksMove(0))
}

func TestTwoAdditionsCompleteAGangKill(t *testing.T) {
	in := gangPairInput(t, true)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.HasPrefix(got, "Block") || !strings.Contains(d.Reason, "gang block to kill, with") {
		t.Fatalf("chose %q (%s); want the first of the two additions that kill B'Elanna", got, d.Reason)
	}
	// The rule holds with the doubling read and without it.
	unread := decideWith(t, in, func(c *heuristic.Config) { c.CounterDamageDoublers = false })
	if got := chose(t, in, unread); !strings.HasPrefix(got, "Block") {
		t.Fatalf("doubling unread: chose %q (%s); want the addition", got, unread.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockGangPairKills = false })
	if got := chose(t, in, off); strings.HasPrefix(got, "Block") {
		t.Fatalf("knob off: chose %q (%s); want the old done blocking", got, off.Reason)
	}
}

// Without the Weird on offer, the Vizier alone adds 2 to Yargle's 3 and
// kills nothing: it is not added.
func TestNoLoneAdditionWithoutItsPartner(t *testing.T) {
	in := gangPairInput(t, false)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.HasPrefix(got, "Block") {
		t.Fatalf("chose %q (%s); want done blocking", got, d.Reason)
	}
}

// counterAttackInput: a 3/3 attacks a seat on 30 holding a 2/5 that
// blocks it and lives, unless Uncivil Unrest doubles the 3 to 6, which
// it does only while the attacker has a +1/+1 counter.
func counterAttackInput(t *testing.T, countered bool) aiseat.Input {
	t.Helper()
	atk := creature(cardID(900), 1, "Sunspine Lynx", 3, 3)
	if countered {
		atk.Counters = map[string]int{"+1/+1": 1}
	}
	atk.Tapped = true
	atk.AttackingTarget = seatID(0).String()
	wall := creature(cardID(1), 0, "Wall of Wood", 2, 5)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1)},
		withBattlefield(atk, uncivilUnrest(1), wall), withTurn(9, 1, "declare_blockers"))
	return input(0, v, blockMove(t, 0, wall.InstanceID, atk.InstanceID), finishBlocksMove(0))
}

func TestUncivilUnrestDoublesACounteredAttacker(t *testing.T) {
	in := counterAttackInput(t, true)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.HasPrefix(got, "Block") {
		t.Fatalf("chose %q (%s); want no block: the doubled 6 kills the 2/5", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.CounterDamageDoublers = false })
	if got := chose(t, in, off); !strings.HasPrefix(got, "Block") {
		t.Fatalf("knob off: chose %q (%s); want the old free block", got, off.Reason)
	}
}

// With no counter on the attacker the double does not apply, and the
// free block stands.
func TestUncivilUnrestSkipsAnUncounteredAttacker(t *testing.T) {
	in := counterAttackInput(t, false)
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.HasPrefix(got, "Block") {
		t.Fatalf("chose %q (%s); want the free block", got, d.Reason)
	}
}
