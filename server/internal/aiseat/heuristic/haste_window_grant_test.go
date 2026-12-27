package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// haste_window_grant_test.go is Config.LockedAttackGrants (haste_window.go,
// #3615 data129).

const thassaRow = "{1}{U}: Target creature you control can't be blocked this turn."

func lockedGrantsOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.LockedAttackGrants = false })
}

// thassaIn is data129's seed 12910702, round 12, cut down: the bot's own
// declare attackers step, Thassa attacking or not yet, Svyelun home, and
// two untapped 7/7s at the defender that would kill a blocked Svyelun.
func thassaIn(t *testing.T, thassaAttacks bool) protocol.GameView {
	t.Helper()
	th := creature(cardID(1), 0, "Thassa, God of the Sea", 15, 5)
	th.TypeLine = "Legendary Enchantment Creature — God"
	th.ActivatedAbilities = []protocol.ActivatedAbilityView{windowGrantRow(thassaRow, "{1}{U}", false, protocol.PumpView{CantBeBlocked: true})}
	if thassaAttacks {
		th.Tapped = true
		th.AttackingTarget = seatID(1).String()
	}
	sv := creature(cardID(2), 0, "Svyelun of Sea and Sky", 6, 6)
	sv.TypeLine = "Legendary Creature — Merfolk God"
	e1 := creature(cardID(3), 1, "Elemental", 7, 7)
	e2 := creature(cardID(4), 1, "Elemental", 7, 7)
	cards := append([]protocol.CardView{th, sv, e1, e2}, manaLands(4, 0, 100)...)
	seats := []protocol.PlayerView{newSeat(0), newSeat(1)}
	seats[1].Life = 40
	v := newView(seats, withBattlefield(cards...), withTurn(23, 0, "declare_attackers"))
	v.Turn.PriorityHolder = 0
	return v
}

func thassaOnSvyelun(t *testing.T) legal.Move {
	return activateMove(t, 0, cardID(1), "Thassa, God of the Sea: "+thassaRow+" targeting Svyelun of Sea and Sky", &legal.MoveCost{Mana: "{1}{U}"}, cardTarget(cardID(2)))
}

// With Thassa attacking, the activation locks the declaration in, so
// Svyelun can't attack and its "can't be blocked" does nothing: it
// passes. Off, it pays {1}{U} for an attack Svyelun can't make.
func TestNoUnblockableForACreatureTheLockedDeclarationLeftHome(t *testing.T) {
	v := thassaIn(t, true)
	in := input(0, v, passMove(0), thassaOnSvyelun(t))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass", got)
	}
	if got := chose(t, in, decide(t, lockedGrantsOff(), in)); got == "Pass priority" {
		t.Errorf("with LockedAttackGrants off the heuristic passed too; the test shows nothing: %s", decide(t, lockedGrantsOff(), in).Reason)
	}
}

// With nothing attacking yet the declaration is still open (#6723's
// grant-then-attack): the switch leaves the grant's price as it was.
func TestUnblockableBeforeTheFirstAttackerKeepsItsPrice(t *testing.T) {
	v := thassaIn(t, false)
	in := input(0, v, passMove(0), thassaOnSvyelun(t))
	on, off := decide(t, heuristic.New(), in), decide(t, lockedGrantsOff(), in)
	if on.Reason != off.Reason || chose(t, in, on) != chose(t, in, off) {
		t.Errorf("with no attacker declared the switch changed the decision: %q (on) against %q (off)", on.Reason, off.Reason)
	}
}
