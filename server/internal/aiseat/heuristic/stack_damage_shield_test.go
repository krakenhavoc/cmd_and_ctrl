package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_damage_shield_test.go pins #10231: judged148's seed 14810107,
// round 12, seq 2339, seat 0. Brash Taunter fought the bot's 8/8 Kalonian
// Hydra, and its "it deals that much damage to target opponent" trigger
// was on the stack aimed at the bot on 9 life. The bot held Riot Control
// ("Prevent all damage that would be dealt to you this turn") with 7
// lands open and passed, "a shield with nothing to save": the trigger's
// 8 was not on the wire, and nothing said Riot Control covers more than
// combat damage.

const taunterLabel = "it deals that much damage to target opponent"

// taunterWindow is the window in small: shield in hand, the Taunter's
// trigger for eventDamage on the stack, in heuristic1's precombat main.
func taunterWindow(t *testing.T, life, eventDamage int, shield protocol.CardView) aiseat.Input {
	t.Helper()
	taunter := creature(cardID(20), 1, "Brash Taunter", 1, 1)
	taunter.AbilityRows = []protocol.AbilityRowView{{
		Kind: "triggered", Label: taunterLabel,
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, DamageIsEventAmount: true}}},
	}}
	hydra := creature(cardID(21), 0, "Kalonian Hydra", 8, 8)
	v := newView([]protocol.PlayerView{
		newSeat(0, withLife(life), withHand(shield)),
		newSeat(1, withLife(18)),
	}, withBattlefield(append(plainsBoard(7), taunter, hydra)...), withTurn(24, 1, "precombat_main"),
		withStackItems(protocol.StackItemView{
			ID: cardID(90), Kind: "triggered", Controller: seatID(1).String(), SourceCardID: taunter.InstanceID,
			Label:       "Brash Taunter — " + taunterLabel,
			Targets:     []protocol.TargetRefView{{Kind: "player", ID: seatID(0).String(), Slot: 0}},
			EventDamage: eventDamage,
		}))
	return input(0, v, passMove(0), castMove(t, 0, shield.InstanceID, shield.Name))
}

func tauntRiotControl() protocol.CardView {
	c := spell(cardID(1), 0, "Riot Control", "{2}{W}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"prevent"}, PreventsOnlyDamageToYou: true}
	return c
}

func tauntHolyDay() protocol.CardView {
	c := spell(cardID(1), 0, "Holy Day", "{W}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"prevent"}, PreventsCombatDamageOnly: true}
	return c
}

func tauntTeferi() protocol.CardView {
	c := spell(cardID(1), 0, "Teferi's Protection", "{2}{W}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"survive", "protect", "prevent"}, SurvivePhasesOut: true}
	return c
}

// The seed: Riot Control is cast in response to the Taunter's 8 at 9
// life, and without ShieldReadsStackDamage it keeps the old pass.
func TestRiotControlStopsATaunterTrigger(t *testing.T) {
	in := taunterWindow(t, 9, 8, tauntRiotControl())
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Riot Control" {
		logRank(t, heuristic.New(), in)
		t.Errorf("chose %q, want Riot Control", got)
	}
	if got := chose(t, in, decide(t, withConfig(noStackShield), in)); got == "Riot Control" {
		t.Errorf("with ShieldReadsStackDamage off still cast Riot Control; the test no longer shows its price")
	}
	// The amount comes from the item: without it the trigger deals
	// nothing the bot can read (StackRowsLoseEachOpponent reads it).
	noRowLoss := func(c *heuristic.Config) { c.StackRowsLoseEachOpponent = false }
	if got := chose(t, in, decide(t, withConfig(noRowLoss), in)); got == "Riot Control" {
		t.Errorf("with StackRowsLoseEachOpponent off still cast Riot Control; the event damage isn't what priced it")
	}
}

// A lethal trigger is worth the game.
func TestRiotControlAgainstALethalTrigger(t *testing.T) {
	in := taunterWindow(t, 8, 8, tauntRiotControl())
	if v := rankValue(t, heuristic.New(), in, "Riot Control"); v < 15 {
		logRank(t, heuristic.New(), in)
		t.Errorf("Riot Control at %.2f against a lethal trigger, want about shieldLethalSave", v)
	}
}

// Guards: a combat-only fog prevents none of it, an item that carries no
// amount is nothing to save, and Teferi's Protection is kept for lethal.
func TestStackDamageShieldGuards(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   aiseat.Input
		card string
	}{
		{"Holy Day", taunterWindow(t, 9, 8, tauntHolyDay()), "Holy Day"},
		{"no event damage", taunterWindow(t, 9, 0, tauntRiotControl()), "Riot Control"},
		{"Teferi's Protection short of lethal", taunterWindow(t, 9, 8, tauntTeferi()), "Teferi's Protection"},
	} {
		if got := chose(t, tc.in, decide(t, heuristic.New(), tc.in)); got == tc.card {
			logRank(t, heuristic.New(), tc.in)
			t.Errorf("%s: cast %s, want it held", tc.name, tc.card)
		}
	}
	// Teferi's Protection still answers a lethal one.
	in := taunterWindow(t, 8, 8, tauntTeferi())
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Teferi's Protection" {
		logRank(t, heuristic.New(), in)
		t.Errorf("chose %q against a lethal trigger, want Teferi's Protection", got)
	}
}

// #10231's own switch: with ShieldPricesStackLife off, Riot Control is a
// shield the stack's damage does not price, and it is held, as before.
func TestShieldPricesStackLifeSwitch(t *testing.T) {
	in := taunterWindow(t, 9, 8, tauntRiotControl())
	off := func(c *heuristic.Config) { c.ShieldPricesStackLife = false }
	if got := chose(t, in, decide(t, withConfig(off), in)); got == "Riot Control" {
		t.Errorf("with ShieldPricesStackLife off still cast Riot Control")
	}
	if !heuristic.DefaultConfig().ShieldPricesStackLife {
		t.Error("ShieldPricesStackLife is off in DefaultConfig")
	}
	if heuristic.BaselineConfig().ShieldPricesStackLife {
		t.Error("ShieldPricesStackLife is on in BaselineConfig")
	}
}
