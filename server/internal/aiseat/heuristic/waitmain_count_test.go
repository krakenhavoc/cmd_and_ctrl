package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// waitmain_count_test.go is #8067's Config.CountActivationsWaitForMain:
// Krenko waits for the Goblin in hand.

func noCountWait() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.CountActivationsWaitForMain = false })
}

// krenkoMobBoss is the catalog's Krenko as the view sends it.
func krenkoMobBoss(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Krenko, Mob Boss", 3, 3)
	c.ManaCost = "{2}{R}{R}"
	c.TypeLine = "Legendary Creature — Goblin Warrior"
	label := "{T}: Create X 1/1 Goblins, where X is the number of Goblins you control"
	pv := &protocol.PurposeView{TokensPerControlled: "goblin", Answers: &[]string{"makes_blocker"}}
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: label, Purpose: pv}}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label, Ref: "own:0", TapCost: true, Purpose: pv}}
	return c
}

func goblin(id string, controller int, name string, p, t int, cost string) protocol.CardView {
	c := creature(id, controller, name, p, t)
	c.ManaCost = cost
	c.TypeLine = "Creature — Goblin Pirate"
	return c
}

const krenkoTap = "Krenko, Mob Boss: make Goblins"

// krenkoWindow is seed 8083040's T5 upkeep (or its draw step): the bot (seat 0, 20 life)
// has Krenko, three more Goblins and four Mountains, with hand in hand;
// the opponent a 1/3 Druid of the Cowl and a 2/2 Dwynen's Elite.
func krenkoWindow(t *testing.T, step string, hand ...protocol.CardView) aiseat.Input {
	t.Helper()
	krenko := krenkoMobBoss(cardID(1), 0)
	board := []protocol.CardView{
		krenko,
		goblin(cardID(2), 0, "Courageous Goblin", 2, 2, "{1}{R}"),
		goblin(cardID(3), 0, "Fanatical Firebrand", 1, 1, "{R}"),
		goblin(cardID(4), 0, "Goblin", 1, 1, ""),
		creature(cardID(10), 1, "Druid of the Cowl", 1, 3),
		creature(cardID(11), 1, "Dwynen's Elite", 2, 2),
	}
	board = append(board, manaLands(4, 0, 100)...)
	board = append(board, manaLands(4, 1, 110)...)
	me := newSeat(0, withLife(20), withHand(hand...))
	me.LandDropsPerTurn = 1
	v := newView([]protocol.PlayerView{me, newSeat(1, withLife(20), withHandCount(4))},
		withBattlefield(board...), withTurn(9, 0, step))
	return input(0, v, passMove(0), activateMove(t, 0, krenko.InstanceID, krenkoTap, nil))
}

// Seed 8083040: Krenko made four Goblins in the upkeep, and the main
// phase then cast Goblin Boarders, which a main-phase Krenko counts.
func TestKrenkoWaitsForTheGoblinInHand(t *testing.T) {
	in := krenkoWindow(t, "draw", goblin(cardID(20), 0, "Goblin Boarders", 3, 2, "{2}{R}"))
	if got := chose(t, in, decide(t, noCountWait(), in)); got != krenkoTap {
		t.Fatalf("with the switch off chose %q; the test no longer shows the upkeep activation", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == krenkoTap {
		t.Errorf("chose %q, want Krenko kept for the main phase after Goblin Boarders", got)
	}
}

// In the upkeep the draw step's card is still to come, so Krenko waits
// whatever the hand holds.
func TestKrenkoWaitsForTheDraw(t *testing.T) {
	in := krenkoWindow(t, "upkeep", creature(cardID(20), 0, "Gorehorn Raider", 4, 3))
	if got := chose(t, in, decide(t, noCountWait(), in)); got != krenkoTap {
		t.Fatalf("with the switch off chose %q; the test no longer shows the upkeep activation", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == krenkoTap {
		t.Errorf("chose %q, want Krenko kept past the draw", got)
	}
}

// In the draw step, with no Goblin to cast or only one the mana can't
// pay, the activation is priced as before.
func TestKrenkoInTheDrawStepWithNoGoblinToCast(t *testing.T) {
	for _, tc := range []struct {
		name string
		hand []protocol.CardView
	}{
		{"no Goblin", []protocol.CardView{creature(cardID(20), 0, "Gorehorn Raider", 4, 3)}},
		{"a Goblin the mana can't pay", []protocol.CardView{goblin(cardID(20), 0, "Goblin King", 2, 2, "{3}{R}{R}")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := krenkoWindow(t, "draw", tc.hand...)
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != krenkoTap {
				t.Errorf("chose %q, want Krenko's activation as before", got)
			}
		})
	}
}
