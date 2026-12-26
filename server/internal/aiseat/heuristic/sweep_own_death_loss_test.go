package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_own_death_loss_test.go is #8441 (Config.PriceSweepOwnDeathLoss): a
// sweep is charged the life the bot's own Life Insurance takes from it.

const insuranceDeluge = "Cast Toxic Deluge for X"

// insuranceBoard is judged89's seed 8909301, round 14: the bot with Life
// Insurance, Mortivore, Sram and Aminatou; heuristic3 with four 5/6
// Tarmogoyfs (tokens), Anger, Filigree Racer and Disa the Restless. In
// hand, Toxic Deluge.
func insuranceBoard(t *testing.T, life int, insuranceRow bool) aiseat.Input {
	t.Helper()
	deluge := toxicDeluge(cardID(1))
	insurance := enchantment(cardID(9), 0, "Life Insurance", "{3}{W}{B}")
	if insuranceRow {
		insurance.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Lose 1 life, create a Treasure",
			Purpose: &protocol.PurposeView{Fires: "nontoken_creature_dies", ControllerLosesLife: 1}}}
	}
	bf := append(lands(6), insurance,
		creature(cardID(10), 0, "Mortivore", 6, 6, withCost("{2}{B}{B}")),
		creature(cardID(11), 0, "Sram, Senior Edificer", 2, 2, withCost("{1}{W}")),
		creature(cardID(12), 0, "Aminatou, Veil Piercer", 2, 4, withCost("{1}{W}{U}{B}")),
		creature(cardID(30), 3, "Anger", 2, 2, withCost("{3}{R}")),
		creature(cardID(31), 3, "Filigree Racer", 5, 5, withCost("{4}{R}")),
		creature(cardID(32), 3, "Disa the Restless", 5, 6, withCost("{2}{B}{R}{G}")),
	)
	for i := range 4 {
		g := creature(cardID(33+i), 3, "Tarmogoyf", 5, 6)
		g.IsToken = true
		g.TypeLine = "Token Creature — Lhurgoyf"
		bf = append(bf, g)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life), withHand(deluge)), newSeat(1, withEliminated()),
		newSeat(2, withEliminated()), newSeat(3, withLife(30))},
		withTurn(14, 0, "precombat_main"), withBattlefield(bf...))
	return input(0, v, passMove(0), delugeCast(t, cardID(1), 6))
}

func noOwnDeathLoss(c *heuristic.Config) { c.PriceSweepOwnDeathLoss = false }

// At 8 life the Deluge for 6 leaves 2, and six nontoken creatures die into
// Life Insurance: it is refused, and the bot passes. Off, it is cast.
func TestASweepIntoItsOwnLifeInsuranceIsRefused(t *testing.T) {
	in := insuranceBoard(t, 8, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == insuranceDeluge {
		t.Errorf("the heuristic cast the Deluge for 6 at 8 life into its own Life Insurance")
	}
	cfg := heuristic.DefaultConfig()
	noOwnDeathLoss(&cfg)
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != insuranceDeluge {
		t.Errorf("with the switch off the heuristic chose %q; the test no longer shows the difference", got)
	}
	// Without the row nothing is known to cost life: the Deluge is cast.
	bare := insuranceBoard(t, 8, false)
	if got := chose(t, bare, decide(t, heuristic.New(), bare)); got != insuranceDeluge {
		t.Errorf("without Life Insurance's row the heuristic chose %q", got)
	}
}

// At 30 life the six deaths cost 6 more: the Deluge is charged, not
// refused.
func TestASweepIsChargedItsOwnDeathLoss(t *testing.T) {
	in := insuranceBoard(t, 30, true)
	on := castPrice(t, in, insuranceDeluge, nil)
	off := castPrice(t, in, insuranceDeluge, noOwnDeathLoss)
	if on >= off || on < -100 {
		t.Errorf("the Deluge is priced %.2f with the switch on, %.2f off; want the life charged, and no refusal at 30 life", on, off)
	}
}
