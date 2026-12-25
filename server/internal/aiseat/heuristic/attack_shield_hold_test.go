package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_shield_hold_test.go — #8197 (attack_shield_hold.go): in an
// opponent's declare attackers step a cast at a permanent outside the
// combat waits while it would strand the fog the attack needs.

// giftWindow is bot115's seed 11500207 round 10, declare attackers: the
// group-hug seat has five lands, Arachnogenesis and Generous Gift in hand.
// heuristic1 attacks it with Sawhorn Nemesis (2/4) and Hideous Taskmaster
// (7/2), and the summoning-sick Salvation Colossus's attack trigger is on
// the stack, which is why the Gift isn't held for the end step. The seat
// was at 35 and took 26: the pump, and Sawhorn doubling the damage to its
// chosen player, which the view doesn't carry. Here the seat is at `life`
// against the 9 the attackers show.
func giftWindow(t *testing.T, life int) (aiseat.Input, []string) {
	t.Helper()
	fog := spell(cardID(1), 0, "Arachnogenesis", "{2}{G}")
	fog.TypeLine = "Instant"
	fog.Purpose = &protocol.PurposeView{Answers: &[]string{"prevent", "makes_blocker"}, ShieldsController: true}
	gift := spell(cardID(2), 0, "Generous Gift", "{2}{W}")
	gift.TypeLine = "Instant"
	gift.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, Targets: &[]protocol.TargetPurposeView{{Slot: 0, Returns: &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3}}}}
	colossus := creature(cardID(30), 1, "Salvation Colossus", 9, 9, sick())
	colossus.TypeLine = "Artifact Creature — Construct"
	sawhorn := creature(cardID(31), 1, "Sawhorn Nemesis", 2, 4, attacking(0), tapped())
	task := creature(cardID(32), 1, "Hideous Taskmaster", 7, 2, attacking(0), tapped(), keywords("annihilator"))
	bf := append(manaLandsAnyColour(5), colossus, sawhorn, task)
	v := newView([]protocol.PlayerView{
		newSeat(0, withLife(life), withHand(fog, gift)),
		newSeat(1, withLife(30)), newSeat(2, withLife(30)), newSeat(3, withLife(30)),
	}, withBattlefield(bf...), withTurn(10, 1, "declare_attackers"),
		withStackItems(protocol.StackItemView{ID: cardID(90), Kind: "triggered", Controller: seatID(1).String(), SourceCardID: colossus.InstanceID,
			Label: "Salvation Colossus — other creatures get +2/+2 and indestructible"}))
	labels := []string{"Pass priority", "Gift the Colossus", "Arachnogenesis", "Gift the Taskmaster"}
	return input(0, v,
		passMove(0),
		castMove(t, 0, gift.InstanceID, labels[1], cardTarget(colossus.InstanceID)),
		castMove(t, 0, fog.InstanceID, labels[2]),
		castMove(t, 0, gift.InstanceID, labels[3], cardTarget(task.InstanceID)),
	), labels
}

func shieldSpentEarly() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.AttackKeepsShield = false
	return heuristic.NewWithConfig(c)
}

func logRank(t *testing.T, pol *heuristic.Policy, in aiseat.Input) {
	for _, c := range pol.Rank(context.Background(), in) {
		t.Logf("%-22s %.2f %s", in.Moves[c.Index].Label, c.Value, c.Reason)
	}
}

// 9 damage at 18 life is half of it: the Gift at the Colossus, which
// isn't in this combat, waits, and the fog is kept for blockers. Nor is
// the Gift at the attacking Taskmaster moved onto the Colossus, which is
// what the seed did.
func TestAttackKeepsTheFogsMana(t *testing.T) {
	in, _ := giftWindow(t, 18)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Gift the Colossus" {
		logRank(t, heuristic.New(), in)
		t.Fatalf("spent the fog's mana on a creature outside the combat")
	}
	if got := chose(t, in, decide(t, shieldSpentEarly(), in)); got != "Gift the Colossus" {
		t.Errorf("AttackKeepsShield off chose %q; the test no longer shows the miss", got)
	}
}

// A guard: the Gift at an attacker in this combat is still cast.
func TestAttackStillRemovesAnAttacker(t *testing.T) {
	in, _ := giftWindow(t, 18)
	in.Moves = []legal.Move{in.Moves[0], in.Moves[2], in.Moves[3]}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Gift the Taskmaster" {
		logRank(t, heuristic.New(), in)
		t.Fatalf("chose %q, want the Gift at the attacker", got)
	}
}

// A guard: 9 at 60 life saves too little to keep the fog for, so the Gift
// goes to the card's best pick as before.
func TestAttackSpendsTheManaWhenTheFogSavesLittle(t *testing.T) {
	in, _ := giftWindow(t, 60)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Gift the Colossus" {
		logRank(t, heuristic.New(), in)
		t.Fatalf("chose %q, want the Gift at the Colossus", got)
	}
}
