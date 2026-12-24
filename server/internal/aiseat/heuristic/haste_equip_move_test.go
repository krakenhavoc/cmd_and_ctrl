package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// haste_equip_move_test.go pins #7207's Config.MoveHasteByPlan
// (haste_equip_move.go, attack_dry_run.go). Off is develop's rule: #7150's
// EquipHasteToFresh prices the move by the new host's attack alone
// (equip_haste.go), so each test is a board where that price and the
// planner disagree.

func hasteMovePolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.MoveHasteByPlan = on
	return heuristic.NewWithConfig(cfg)
}

// staticGreaves is greaves with its static row, as the wire sends it.
func staticGreaves(id string, controller int, opts ...cardOpt) protocol.CardView {
	c := greaves(id, controller, opts...)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Attached creature has haste and shroud."}}
	return c
}

// Seed 210302, seat 1, turn 7, at a readable size: Lightning Greaves on
// Edgar Markov 5/5 (hasty himself), a Malakir Bloodwitch 4/4 flier cast
// this turn. The opponent's 6/6 keeps Edgar home and has no flier.
// Moved, the Greaves lets the Bloodwitch swing for 4 in the air, and the
// planner sends it; kept, nothing attacks.
func hasteMoveBoard(oppFlier bool) protocol.GameView {
	return hasteMoveBoardAt(30, oppFlier)
}

// hasteMoveBoardAt is hasteMoveBoard with the bot at life myLife, facing
// the 6/6 and, at low life, the crack-back of two more attackers.
func hasteMoveBoardAt(myLife int, oppFlier bool) protocol.GameView {
	bf := []protocol.CardView{
		creature(cardID(1), 0, "Edgar Markov", 5, 5, keywords("first strike", "haste", "shroud")),
		creature(cardID(2), 0, "Malakir Bloodwitch", 4, 4, keywords("flying", "protection from white"), sick()),
		staticGreaves(cardID(3), 0, attachedToCard(cardID(1))),
		creature(cardID(30), 1, "Craw Wurm", 6, 6),
		land(cardID(10), 0),
	}
	if myLife < 10 {
		bf = append(bf,
			creature(cardID(32), 1, "Wind Drake", 2, 2, keywords("flying")),
			creature(cardID(33), 1, "Hill Giant", 3, 3))
	}
	if oppFlier {
		bf = append(bf, creature(cardID(31), 1, "Shivan Dragon", 5, 5, keywords("flying")))
	}
	return newView([]protocol.PlayerView{newSeat(0, withLife(myLife)), newSeat(1, withLife(30))},
		withBattlefield(bf...), withTurn(7, 0, "precombat_main"))
}

// With the bot at 30 the planner sends the Bloodwitch and the Greaves
// move. At 5, facing a Craw Wurm, a Wind Drake and a Hill Giant, the
// planner keeps the Bloodwitch home to block, so the haste buys no
// attack and the Greaves stay on Edgar; switch off, EquipHasteToFresh
// prices the Bloodwitch's lone attack (+1.20) and moves them anyway.
func TestGreavesMovesToTheSickFlierThePlannerWouldSend(t *testing.T) {
	in := input(0, hasteMoveBoard(false), passMove(0), equipMove(t, 0, cardID(3), cardID(2)))
	if got := decide(t, hasteMovePolicy(true), in); got.Index != 1 {
		t.Errorf("switch on, at 30: chose %d (%s); want the Greaves on Malakir Bloodwitch", got.Index, got.Reason)
	}
	low := input(0, hasteMoveBoardAt(5, false), passMove(0), equipMove(t, 0, cardID(3), cardID(2)))
	if got := decide(t, hasteMovePolicy(true), low); got.Index != 0 {
		t.Errorf("switch on, at 5: chose %d (%s); the planner keeps the Bloodwitch home", got.Index, got.Reason)
	}
	if got := decide(t, hasteMovePolicy(false), low); got.Index != 1 {
		t.Errorf("switch off, at 5: chose %d (%s); the test no longer shows the difference", got.Index, got.Reason)
	}
}

// The same board with a 5/5 flier on the other side, which blocks and kills
// the Bloodwitch: the planner keeps it home with the haste,
// so the Greaves stays on Edgar.
func TestGreavesStaysWhenThePlannerWouldNotSendTheNewHost(t *testing.T) {
	in := input(0, hasteMoveBoard(true), passMove(0), equipMove(t, 0, cardID(3), cardID(2)))
	if got := decide(t, hasteMovePolicy(true), in); got.Index != 0 {
		t.Errorf("switch on: chose %d (%s); the planner would not send the Bloodwitch into Shivan Dragon", got.Index, got.Reason)
	}
}

// Once moved this turn, the Greaves is not moved back by plan, even to a
// creature the planner would send: the first move's host entered this
// turn too, and could pull it back for ever.
func TestGreavesMovesByPlanOnceATurn(t *testing.T) {
	pol := hasteMovePolicy(true)
	in := input(0, hasteMoveBoard(false), passMove(0), equipMove(t, 0, cardID(3), cardID(2)))
	if got := decide(t, pol, in); got.Index != 1 {
		t.Fatalf("first window: chose %d (%s); want the move", got.Index, got.Reason)
	}
	if got := decide(t, pol, in); got.Index != 0 {
		t.Errorf("second window, same turn: chose %d (%s); a moved Greaves stays for the turn", got.Index, got.Reason)
	}
	// Switch off, EquipHasteToFresh prices each window on its own, so the
	// same offer is taken again.
	off := hasteMovePolicy(false)
	for w := range 2 {
		if got := decide(t, off, in); got.Index != 1 {
			t.Errorf("switch off, window %d: chose %d (%s); the test no longer shows the difference", w+1, got.Index, got.Reason)
		}
	}
}

// Seed 210300, seat 2, turn 4: Swiftfoot Boots on Goreclaw 4/3, a Bayou
// Groff 5/4 cast this turn, here against a Typhoid Rats (1/1 deathtouch)
// that kills either one alone. Switch off, EquipHasteToFresh prices the
// Groff's lone attack into the Rats at nothing and the Boots stay. The
// planner sends the two together, the Rats block one, and the other
// connects, so with the switch the Boots move.
//
// Config.RaceDefenderTradesSpares (#7544) is off for that comparison. With
// it on the planner expects the Rats to trade for whichever it blocks, and
// at 40 life it sends neither, so the Boots stay. The race does not count
// Goreclaw's attack pump (only lethalCombatWith does), so it sees a 4/3 and
// a 5/4 here.
func TestBootsMoveFromGoreclawToBayouGroff(t *testing.T) {
	boots := staticGreaves(cardID(3), 0, attachedToCard(cardID(1)))
	boots.Name = "Swiftfoot Boots"
	boots.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Attached creature has hexproof and haste."}}
	claw := goreclaw(cardID(1))
	claw.Abilities = []string{"haste", "hexproof"}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(40)), newSeat(1, withLife(40))},
		withBattlefield(
			claw,
			creature(cardID(2), 0, "Bayou Groff", 5, 4, sick()),
			boots,
			creature(cardID(30), 1, "Typhoid Rats", 1, 1, keywords("deathtouch")),
			land(cardID(10), 0),
		), withTurn(4, 0, "precombat_main"))
	in := input(0, v, passMove(0), equipMove(t, 0, cardID(3), cardID(2)))
	noSpares := func(byPlan bool) *heuristic.Policy {
		return withConfig(func(c *heuristic.Config) {
			c.MoveHasteByPlan, c.RaceDefenderTradesSpares = byPlan, false
		})
	}
	if got := decide(t, hasteMovePolicy(true), in); got.Index != 0 {
		t.Errorf("today: chose %d (%s); the planner expects the Rats to trade and keeps both home", got.Index, got.Reason)
	}
	if got := decide(t, noSpares(true), in); got.Index != 1 {
		t.Errorf("switch on, no spare trades: chose %d (%s); want the Boots on Bayou Groff", got.Index, got.Reason)
	}
	if got := decide(t, noSpares(false), in); got.Index != 0 {
		t.Errorf("switch off: chose %d (%s); the test no longer shows the difference", got.Index, got.Reason)
	}
}

// Greaves on the commander, Edgar, and a 2/2 cast this turn, with no
// blocker on the other side. The most the move adds is the 2/2's 2
// damage (0.60), and Edgar would lose his shroud, at 0.15 of a
// commander's worth, so the Greaves stay. Switch off, the 2/2's attack
// (+0.60) moves them.
func TestGreavesStayOnTheCommanderForASmallAttacker(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withLife(30))},
		withBattlefield(
			creature(cardID(1), 0, "Edgar Markov", 4, 4, keywords("first strike", "haste", "shroud"), commander()),
			creature(cardID(2), 0, "Vampire Token", 2, 2, sick()),
			staticGreaves(cardID(3), 0, attachedToCard(cardID(1))),
			land(cardID(10), 0),
		), withTurn(7, 0, "precombat_main"))
	in := input(0, v, passMove(0), equipMove(t, 0, cardID(3), cardID(2)))
	if got := decide(t, hasteMovePolicy(true), in); got.Index != 0 {
		t.Errorf("switch on: chose %d (%s); Edgar would lose his shroud for 2 damage", got.Index, got.Reason)
	}
	if got := decide(t, hasteMovePolicy(false), in); got.Index != 1 {
		t.Errorf("switch off: chose %d (%s); the test no longer shows the difference", got.Index, got.Reason)
	}
}

// TestHasteMoveByPlanNeedsEquipHasteToFresh: with #7150's switch off,
// the planner does not move the Greaves either (sweep7-2's
// TestGreavesMovesToTheFreshAttacker holds its off case to that).
func TestHasteMoveByPlanNeedsEquipHasteToFresh(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.EquipHasteToFresh = false
	in := input(0, hasteMoveBoard(false), passMove(0), equipMove(t, 0, cardID(3), cardID(2)))
	if got := decide(t, heuristic.NewWithConfig(cfg), in); got.Index != 0 {
		t.Errorf("EquipHasteToFresh off: chose %d (%s); want the Greaves left on Edgar", got.Index, got.Reason)
	}
}
