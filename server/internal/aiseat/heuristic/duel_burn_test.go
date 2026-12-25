package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// duel_burn_test.go is #7186's Config.DuelFaceBurnReach: in a duel, burn
// that could hit a creature waits while the opponent's face is out of
// reach.

func earlyFaceBurn() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.DuelFaceBurnReach = false })
}

// burstLightning is the catalog's Burst Lightning as a hand card: any
// target, "remove", and no declared target entry.
func burstLightning(id string) protocol.CardView {
	c := spell(id, 0, "Burst Lightning", "{R}")
	c.TargetMode = "any"
	answers := []string{"remove"}
	c.Purpose = &protocol.PurposeView{Answers: &answers}
	return c
}

// duelTurnOne is a two-seat table at 20 life, the bot's first main phase
// with one Mountain. hand is the bot's hand beside Burst Lightning; opp is
// the opposing board; moves are the moves beside passing and Burst
// Lightning at the face.
func duelTurnOne(t *testing.T, oppLife int, hand, mine, opp []protocol.CardView, moves ...legal.Move) aiseat.Input {
	t.Helper()
	burst := cardID(20)
	board := append(append([]protocol.CardView{land(cardID(100), 0)}, mine...), opp...)
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withLife(20), withHand(append([]protocol.CardView{burstLightning(burst)}, hand...)...)),
			newSeat(1, withLife(oppLife)),
		},
		withBattlefield(board...),
		withTurn(1, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	all := append([]legal.Move{passMove(0), castMove(t, 0, burst, "Burst Lightning at the face", playerTarget(1))}, moves...)
	return input(0, v, all...)
}

// The 200119 opening: Burst Lightning or Fanatical Firebrand with the one
// Mountain. Two damage at 20 life is not the turn's play.
func TestDuelCastsItsOneDropOverFaceBurn(t *testing.T) {
	firebrand := creature(cardID(21), 0, "Fanatical Firebrand", 1, 1)
	firebrand.ManaCost = "{R}"
	firebrand.TypeLine = "Creature — Goblin Pirate"
	firebrand.Abilities = []string{"haste"}
	ping := []protocol.TargetPurposeView{{Slot: 0, Damage: 1}}
	firebrand.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "{T}, Sacrifice this creature: It deals 1 damage to any target.", Purpose: &protocol.PurposeView{Targets: &ping}}}
	in := duelTurnOne(t, 20, []protocol.CardView{firebrand}, nil, nil,
		castMove(t, 0, firebrand.InstanceID, "Cast Fanatical Firebrand"))
	if got := chose(t, in, decide(t, earlyFaceBurn(), in)); got != "Burst Lightning at the face" {
		t.Fatalf("with the switch off chose %q; the test no longer shows the face burn", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Fanatical Firebrand" {
		t.Errorf("chose %q, want the one-drop: the opponent is on 20", got)
	}
}

// The 200105 opening: a Llanowar Elves across the table is a better pick
// than the face, and the face is no pick at all.
func TestDuelDoesNotBurnTheFaceOverAManaCreature(t *testing.T) {
	elves := creature(cardID(30), 1, "Llanowar Elves", 1, 1)
	elves.ManaCost = "{G}"
	elves.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{G}"}}
	in := duelTurnOne(t, 20, nil, nil, []protocol.CardView{elves},
		castMove(t, 0, cardID(20), "Burst Lightning at the Elves", cardTarget(elves.InstanceID)))
	// #8055 (duel_dork_kill.go) prices the turn-one Elves above the face on
	// its own, so the guard turns it off too.
	guard := withConfig(func(c *heuristic.Config) { c.DuelFaceBurnReach, c.DuelOpeningDorkKill = false, false })
	if got := chose(t, in, decide(t, guard, in)); got != "Burst Lightning at the face" {
		t.Fatalf("with the switch off chose %q; the test no longer shows the face burn", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Burst Lightning at the face" {
		t.Errorf("burned the face at 20 with a Llanowar Elves to kill")
	}
}

// In reach the face is priced as before: at DangerLife or below, or within
// the bot's board's swing. On 3 it is the pick.
func TestDuelBurnsTheFaceInReach(t *testing.T) {
	for _, tc := range []struct {
		name string
		life int
		mine []protocol.CardView
	}{
		{"opponent on 3", 3, nil},
		{"opponent on 11 with 11 power on the bot's board", 11, []protocol.CardView{
			creature(cardID(40), 0, "Giant", 6, 6), creature(cardID(41), 0, "Ogre", 5, 5),
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := duelTurnOne(t, tc.life, nil, tc.mine, nil)
			on, off := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, earlyFaceBurn(), in))
			if on != off {
				t.Errorf("chose %q with the switch, %q without: the opponent is in reach", on, off)
			}
			if tc.life <= 3 && on != "Burst Lightning at the face" {
				t.Errorf("chose %q, want the face", on)
			}
		})
	}
}

// With two opponents left nothing changes.
func TestFaceBurnReachIsForDuelsOnly(t *testing.T) {
	burst := cardID(20)
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withLife(20), withHand(burstLightning(burst))),
			newSeat(1, withLife(20)),
			newSeat(2, withLife(20)),
		},
		withBattlefield(land(cardID(100), 0)),
		withTurn(1, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0),
		castMove(t, 0, burst, "Burst Lightning at seat 1", playerTarget(1)),
		castMove(t, 0, burst, "Burst Lightning at seat 2", playerTarget(2)))
	on, off := decide(t, heuristic.New(), in), decide(t, earlyFaceBurn(), in)
	if on.Index != off.Index {
		t.Errorf("chose %q with the switch, %q without, at a three-seat table", chose(t, in, on), chose(t, in, off))
	}
}

func TestBaselineBurnsTheFace(t *testing.T) {
	if heuristic.BaselineConfig().DuelFaceBurnReach {
		t.Error("BaselineConfig holds a duel's face burn; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().DuelFaceBurnReach {
		t.Error("DefaultConfig does not hold a duel's face burn out of reach (#7186)")
	}
}
