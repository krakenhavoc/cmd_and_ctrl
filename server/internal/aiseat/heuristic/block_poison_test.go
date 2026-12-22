package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_poison_test.go pins #7142: Config.BlockToxicPoison (the poison a
// block keeps off the bot) and Config.BlockSpareKill (a gang kill with
// no damage to spare is made safe).

// apothecaryBoard is blocks1 t17w09 cut down (seed 142701, round 6,
// seat 1): the bot on 30 life and `poison` counters with Ramirez
// DePietro (4/3) untapped; Bloodroot Apothecary (3/3, toxic 2) attacks
// it. Its controller is tapped out.
func apothecaryBoard(t *testing.T, poison int) (protocol.GameView, string, string) {
	t.Helper()
	ram := creature(cardID(1), 0, "Ramirez DePietro, Pillager", 4, 3)
	ram.ManaCost = "{2}{U}{B}"
	apo := creature(cardID(900), 1, "Bloodroot Apothecary", 3, 3, tapped(), attacking(0), keywords("Toxic 2"))
	apo.ManaCost = "{2}{G}"
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30), withPoison(poison)), newSeat(1, withHandCount(3)), newSeat(2), newSeat(3)},
		withBattlefield(ram, apo), withTurn(20, 1, "declare_blockers"))
	return v, ram.InstanceID, apo.InstanceID
}

func TestATradeKeepsToxicPoisonOff(t *testing.T) {
	v, ram, apo := apothecaryBoard(t, 4)
	in := input(0, v, blockMove(t, 0, ram, apo), finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.HasPrefix(got, "Block") {
		t.Fatalf("chose %q (%s); want Ramirez to trade with the Apothecary at 4 poison", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockToxicPoison = false })
	if got := chose(t, in, off); strings.HasPrefix(got, "Block") {
		t.Fatalf("knob off: chose %q (%s); want the old no-block", got, off.Reason)
	}
}

// An infect attacker's damage is poison, not life: a 2/2 infect at a
// bot on 8 poison is lethal, so the Wall blocks it at 40 life.
func TestAnInfectAttackerIsBlockedForItsPoison(t *testing.T) {
	wall := creature(cardID(1), 0, "Wall of Omens", 0, 4)
	wall.ManaCost = "{1}{W}"
	inf := creature(cardID(900), 1, "Plague Stinger", 2, 2, tapped(), attacking(0), keywords("infect"))
	v := newView([]protocol.PlayerView{newSeat(0, withLife(40), withPoison(7)), newSeat(1, withHandCount(3)), newSeat(2), newSeat(3)},
		withBattlefield(wall, inf), withTurn(20, 1, "declare_blockers"))
	in := input(0, v, blockMove(t, 0, wall.InstanceID, inf.InstanceID), finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.HasPrefix(got, "Block") {
		t.Fatalf("chose %q (%s); want the Wall in front of the infect attacker at 7 poison", got, d.Reason)
	}
}

// crawlerBoard is blocks1 t15w04 cut down (seed 142510, round 11,
// seat 1): two Elephant tokens (3/3) already block Psychosis Crawler
// (5/5); the bot's 4/4 Elemental token is still free. The Crawler's
// controller holds five cards and has `islands` untapped Islands.
func crawlerBoard(t *testing.T, islands int) (protocol.GameView, string, string) {
	t.Helper()
	cr := creature(cardID(900), 1, "Psychosis Crawler", 5, 5, tapped(), attacking(0))
	cr.ManaCost = "{5}"
	e1 := creature(cardID(1), 0, "Elephant", 3, 3, blocking(cr.InstanceID))
	e1.IsToken = true
	e2 := creature(cardID(2), 0, "Elephant", 3, 3, blocking(cr.InstanceID))
	e2.IsToken = true
	el := creature(cardID(3), 0, "Elemental", 4, 4)
	el.IsToken = true
	isl := manaLands(islands, 1, 100)
	for i := range isl {
		isl[i].ManaAbilities[0].Produced = "{U}"
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(30)), newSeat(1, withHandCount(5)), newSeat(2), newSeat(3)},
		withBattlefield(append([]protocol.CardView{e1, e2, el, cr}, isl...)...), withTurn(20, 1, "declare_blockers"))
	return v, el.InstanceID, cr.InstanceID
}

func TestAGangKillWithNoDamageToSpareTakesAFreeBlocker(t *testing.T) {
	v, el, cr := crawlerBoard(t, 4)
	in := input(0, v, blockMove(t, 0, el, cr), finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.HasPrefix(got, "Block") {
		t.Fatalf("chose %q (%s); want the Elemental to join the gang on the Crawler", got, d.Reason)
	}
	off := decideWith(t, in, func(c *heuristic.Config) { c.BlockSpareKill = false })
	if got := chose(t, in, off); strings.HasPrefix(got, "Block") {
		t.Fatalf("knob off: chose %q (%s); want the old two-Elephant kill", got, off.Reason)
	}
}

// Tapped out, nothing can save the Crawler: the Elemental stays home.
func TestATappedOutAttackerNeedsNoSpareDamage(t *testing.T) {
	v, el, cr := crawlerBoard(t, 0)
	in := input(0, v, blockMove(t, 0, el, cr), finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); strings.HasPrefix(got, "Block") {
		t.Fatalf("chose %q (%s); want no extra blocker against a tapped-out seat", got, d.Reason)
	}
}
