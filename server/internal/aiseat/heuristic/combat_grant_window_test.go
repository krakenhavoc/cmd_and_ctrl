package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat_grant_window_test.go is Config.CombatGrantWindows (#7761, #3615
// data62).

const (
	huntmasterRow = "{T}: Target Dinosaur gains haste until end of turn."
	higureRow     = "{2}: Target Ninja creature can't be blocked this turn."
)

func grantWindowsOff() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.CombatGrantWindows = false })
}

// windowGrantRow is a targeted change until end of turn, declared as the
// catalog declares Otepec Huntmaster's and Higure's rows.
func windowGrantRow(label, cost string, tap bool, pump protocol.PumpView) protocol.ActivatedAbilityView {
	return protocol.ActivatedAbilityView{Index: 0, Label: label, ManaCost: cost, TapCost: tap,
		Purpose: &protocol.PurposeView{Answers: &[]string{"combat_grant"}, Targets: &[]protocol.TargetPurposeView{
			{Slot: 0, UntilEndOfTurn: "benefit", Pump: &pump}}}}
}

// huntmasterIn is data62's seed 7930702, round 7, cut down: the bot's own
// declare attackers step after its attack, Wrathful Raptors attacking and
// Otepec Huntmaster home.
func huntmasterIn(t *testing.T, raptorsAttack bool) protocol.GameView {
	t.Helper()
	h := creature(cardID(1), 0, "Otepec Huntmaster", 1, 2)
	h.TypeLine = "Creature — Human Shaman"
	h.ActivatedAbilities = []protocol.ActivatedAbilityView{windowGrantRow(huntmasterRow, "", true, protocol.PumpView{Keywords: []string{"haste"}})}
	r := creature(cardID(2), 0, "Wrathful Raptors", 5, 5, keywords("trample"))
	r.TypeLine = "Creature — Dinosaur"
	if raptorsAttack {
		r.Tapped = true
		r.AttackingTarget = seatID(1).String()
	} else {
		r.SummoningSick = true
	}
	opp := creature(cardID(3), 1, "Grizzly Bears", 2, 2)
	cards := append([]protocol.CardView{h, r, opp}, manaLands(3, 0, 100)...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(cards...), withTurn(7, 0, "declare_attackers"))
	v.Turn.PriorityHolder = 0
	return v
}

func huntmasterMove(t *testing.T) legal.Move {
	return activateMove(t, 0, cardID(1), "Otepec Huntmaster: "+huntmasterRow+" targeting Wrathful Raptors", nil, cardTarget(cardID(2)))
}

// Haste for a creature that is already attacking does nothing: it
// passes and keeps the Huntmaster home. Off, it taps it at +0.20.
func TestHasteForAnAttackerAlreadyAttackingIsNotGiven(t *testing.T) {
	v := huntmasterIn(t, true)
	in := input(0, v, passMove(0), huntmasterMove(t))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass", got)
	}
	if got := chose(t, in, decide(t, grantWindowsOff(), in)); got == "Pass priority" {
		t.Errorf("with CombatGrantWindows off the heuristic passed too; the test shows nothing: %s", decide(t, grantWindowsOff(), in).Reason)
	}
}

// higureIn is data62's seed 7930306, round 13, cut down: the opponent's
// declare blockers step, Higure blocking the opponent's Sai.
func higureIn(t *testing.T, active int, step string, higureAttacks bool) protocol.GameView {
	t.Helper()
	h := creature(cardID(1), 0, "Higure, the Still Wind", 3, 4)
	h.TypeLine = "Legendary Creature — Human Ninja"
	h.ActivatedAbilities = []protocol.ActivatedAbilityView{windowGrantRow(higureRow, "{2}", false, protocol.PumpView{CantBeBlocked: true})}
	sai := creature(cardID(2), 1, "Sai, Master Thopterist", 1, 4)
	if higureAttacks {
		h.Tapped = true
		h.AttackingTarget = seatID(1).String()
	} else {
		sai.Tapped = true
		sai.AttackingTarget = seatID(0).String()
		h.BlockingTarget = sai.InstanceID
	}
	cards := append([]protocol.CardView{h, sai}, manaLands(2, 0, 100)...)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)}, withBattlefield(cards...), withTurn(13, active, step))
	v.Turn.PriorityHolder = 0
	return v
}

func higureMove(t *testing.T) legal.Move {
	return activateMove(t, 0, cardID(1), "Higure, the Still Wind: "+higureRow+" targeting Higure, the Still Wind", &legal.MoveCost{Mana: "{2}"}, cardTarget(cardID(1)))
}

// "Can't be blocked" on a blocker does nothing: it passes. Off, it pays
// {2} for it at +0.20.
func TestCantBeBlockedOnABlockerIsNotBought(t *testing.T) {
	v := higureIn(t, 1, "declare_blockers", false)
	in := input(0, v, passMove(0), higureMove(t))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass", got)
	}
	if got := chose(t, in, decide(t, grantWindowsOff(), in)); got == "Pass priority" {
		t.Errorf("with CombatGrantWindows off the heuristic passed too; the test shows nothing: %s", decide(t, grantWindowsOff(), in).Reason)
	}
}

// Once blockers are declared an attacker's evasion is spent too.
func TestCantBeBlockedAfterBlocksIsNotBought(t *testing.T) {
	v := higureIn(t, 0, "declare_blockers", true)
	in := input(0, v, passMove(0), higureMove(t))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to pass", got)
	}
}

// Before blocks, "can't be blocked" on the bot's own attacker keeps its
// price: the switch does not move the pick.
func TestCantBeBlockedBeforeBlocksKeepsItsPrice(t *testing.T) {
	v := higureIn(t, 0, "declare_attackers", true)
	in := input(0, v, passMove(0), higureMove(t))
	on := decide(t, heuristic.New(), in)
	off := decide(t, grantWindowsOff(), in)
	if chose(t, in, on) != chose(t, in, off) {
		t.Errorf("before blocks the switch moved the pick: %q on, %q off", chose(t, in, on), chose(t, in, off))
	}
	if chose(t, in, on) == "Pass priority" {
		t.Errorf("before blocks the heuristic passed on the unblockable attacker: %s", on.Reason)
	}
}
