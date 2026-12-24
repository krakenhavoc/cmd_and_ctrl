package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_pick_saving_test.go is #7808's Config.BestPickSavingOnce: the damage
// an attacker's removal saves counts once against the card's best held pick.

func savingTwice() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.BestPickSavingOnce = false
	return heuristic.NewWithConfig(c)
}

// shepherdTable is seed 580012, turn 7 rebuilt: seat 1 attacks the bot (on
// 9) with a 4/4 flier, and seat 2 has a 10/10 at home. The bot holds
// Mortify.
func shepherdTable(t *testing.T, atkOpt func(*protocol.CardView), opts ...func(*protocol.GameView)) aiseat.Input {
	t.Helper()
	shepherd := creature(cardID(1), 1, "Shepherd", 4, 4, func(c *protocol.CardView) {
		c.ManaCost = "{2}{B}{B}"
		c.Abilities = []string{"flying"}
		c.AttackingTarget, c.AttackingTargetKind = seatID(0).String(), "player"
		c.Tapped = true
	})
	if atkOpt != nil {
		atkOpt(&shepherd)
	}
	dreadsire := creature(cardID(2), 2, "Dreadsire", 10, 10, func(c *protocol.CardView) {
		c.ManaCost = "{10}"
		c.Abilities = []string{"vigilance"}
	})
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(myMortify(mine)), withLife(9)), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{shepherd, dreadsire}, manaLands(3, 0, 100)...)...),
		withTurn(7, 1, "declare_attackers"),
	)
	v.Turn.PriorityHolder = 0
	for _, o := range opts {
		o(&v)
	}
	return input(0, v, passMove(0),
		castMove(t, 0, mine, "Mortify the Dreadsire", cardTarget(dreadsire.InstanceID)),
		castMove(t, 0, mine, "Mortify the Shepherd", cardTarget(shepherd.InstanceID)))
}

func TestACombatSavingCountsOnce(t *testing.T) {
	in := shepherdTable(t, nil)
	if got := chose(t, in, decide(t, savingTwice(), in)); got != "Mortify the Shepherd" {
		t.Fatalf("with the switch off the heuristic chose %q, want the Shepherd: the test shows nothing", got)
	}
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Mortify the Dreadsire" || !strings.Contains(d.Reason, "best pick") {
		t.Errorf("chose %q (%q), want the Dreadsire at the card's best pick", got, d.Reason)
	}
}

// An attack that is lethal, or that takes most of the bot's life, is
// answered however good the card's best pick is.
func TestADangerousAttackerIsAnswered(t *testing.T) {
	keyword := func(k string) func(*protocol.CardView) {
		return func(c *protocol.CardView) { c.Abilities = append(c.Abilities, k) }
	}
	life := func(n int) func(*protocol.GameView) {
		return func(v *protocol.GameView) { v.Seats[0].Life = n }
	}
	with := func(c protocol.CardView) func(*protocol.GameView) {
		return func(v *protocol.GameView) { v.Battlefield.Cards = append(v.Battlefield.Cards, c) }
	}
	dealt := func(id string, n int) func(*protocol.GameView) {
		return func(v *protocol.GameView) { v.Seats[0].CommanderDamage = map[string]int{id: n} }
	}
	commander := func(c *protocol.CardView) { c.IsCommander = true }
	raider := func(opts ...cardOpt) protocol.CardView {
		return creature(cardID(5), 1, "Raider", 1, 1, append(opts, func(c *protocol.CardView) {
			c.AttackingTarget, c.AttackingTargetKind = seatID(0).String(), "player"
		})...)
	}
	wall := creature(cardID(6), 0, "Wall", 0, 4, func(c *protocol.CardView) {
		c.BlockingTarget, c.BlockingTargets = cardID(1), []string{cardID(1)}
	})
	size := func(n int) func(*protocol.GameView) {
		return func(v *protocol.GameView) { v.Battlefield.Cards[1].Power, v.Battlefield.Cards[1].Toughness = n, n }
	}
	for _, tc := range []struct {
		name  string
		atk   func(*protocol.CardView)
		table []func(*protocol.GameView)
		best  bool
	}{
		{"4 damage at 9 life", nil, nil, true},
		{"lethal", nil, []func(*protocol.GameView){size(12), life(4)}, false},
		{"half the bot's life", nil, []func(*protocol.GameView){size(12), life(8)}, false},
		{"lethal commander damage", commander, []func(*protocol.GameView){size(12), life(40), dealt(cardID(1), 17)}, false},
		{"most of the commander damage left", commander, []func(*protocol.GameView){size(12), life(40), dealt(cardID(1), 14)}, false},
		{"infect", keyword("infect"), nil, false},
		{"double strike", keyword("double strike"), []func(*protocol.GameView){size(12)}, false},
		{"another attacker with double strike", nil, []func(*protocol.GameView){size(12), with(raider(keyword("double strike")))}, false},
		{"another attacker's lethal commander damage", nil, []func(*protocol.GameView){size(12), with(raider(commander)), dealt(cardID(5), 20)}, false},
		{"a declared combat damage trigger", func(c *protocol.CardView) {
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw a card", Purpose: &protocol.PurposeView{Fires: "combat_damage_to_player"}}}
		}, []func(*protocol.GameView){size(12)}, false},
		{"an attacker the bot blocks", nil, []func(*protocol.GameView){with(wall)}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := shepherdTable(t, tc.atk, tc.table...)
			want := "Mortify the Shepherd"
			if tc.best {
				want = "Mortify the Dreadsire"
			}
			on, off := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, savingTwice(), in))
			if on != want {
				t.Errorf("chose %q, want %q (with the switch off: %q)", on, want, off)
			}
		})
	}
}

// An attacker at the bot's planeswalker keeps the old bar: what it would
// take is a board price too, and the games that measured the switch did not
// weigh it. A 2/2 that kills the planeswalker is still answered; one that
// only dents it is not (BestPickAtWalkers).
func TestAPlaneswalkersAttackerKeepsTheOldBar(t *testing.T) {
	for loyalty, want := range map[int]string{2: "Mortify the Bear", 7: "Mortify the Dragon"} {
		in := walkerAttackerTable(t, creature(cardID(3), 1, "Bear", 2, 2), loyalty)
		on, off := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, savingTwice(), in))
		if on != want || off != want {
			t.Errorf("a 2/2 at a planeswalker on %d: chose %q, %q with the switch off; want %q", loyalty, on, off, want)
		}
	}
}

func TestBaselineCountsASavingTwice(t *testing.T) {
	if heuristic.BaselineConfig().BestPickSavingOnce || !heuristic.DefaultConfig().BestPickSavingOnce {
		t.Error("BestPickSavingOnce is on in DefaultConfig and off in BaselineConfig (#7808)")
	}
}
