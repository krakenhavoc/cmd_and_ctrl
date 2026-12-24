package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kill_drains_test.go — #6917: a one-target kill pays what its death
// drains from the bot.

func noKillDrains() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceKillDrains = false
	return heuristic.NewWithConfig(cfg)
}

// falkenrathNoble is seat 1's Falkenrath Noble: whenever it or another
// creature dies, target player loses 1 life and its controller gains 1.
func falkenrathNoble(id string) protocol.CardView {
	c := creature(id, 1, "Falkenrath Noble", 2, 2)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "drain 1", Purpose: &protocol.PurposeView{
		DeathPayoff: true, DeathPayoffAnyCreature: true, LifeGain: 1,
		Targets: &[]protocol.TargetPurposeView{{Slot: 0, LifeLoss: 1}}}}}
	return c
}

// drainTable: the end step before the bot's turn, the bot at life, Lightning Bolt in hand;
// seat 1 has Falkenrath Noble, Teysa Karlov doubling it, and a Frog
// Lizard the Bolt kills.
func drainTable(t *testing.T, life int) (in aiseat.Input, kill string) {
	t.Helper()
	teysa := creature(cardID(2), 1, "Teysa Karlov", 2, 4)
	teysa.Purpose = &protocol.PurposeView{DeathExtraTriggers: 1}
	lizard := creature(cardID(3), 1, "Frog Lizard", 3, 3)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(life), withHand(boltWith(cardID(20)))), newSeat(1, withLife(30)), newSeat(2, withLife(30))},
		withBattlefield(append([]protocol.CardView{falkenrathNoble(cardID(1)), teysa, lizard}, manaLands(1, 0, 100)...)...),
		withTurn(9, 2, "end"),
	)
	const label = "Bolt the Frog Lizard"
	return input(0, v, passMove(0), castMove(t, 0, cardID(20), label, cardTarget(lizard.InstanceID))), label
}

// C 13002 sw R13: at 10 life the Bolt into the drains cost 4. At 2 the
// Lizard's death (the Noble's 1, twice) is the bot's last life: the Bolt
// is refused. Without the price it is cast.
func TestKillIntoDeathDrainsIsRefusedAtTheBotsLife(t *testing.T) {
	in, label := drainTable(t, 2)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == label {
		t.Fatalf("at 2 life Bolted the Lizard into a 2-point drain")
	}
	if d := decide(t, noKillDrains(), in); chose(t, in, d) != label {
		t.Fatalf("without the price chose %q (%s); the test no longer shows the difference", chose(t, in, d), d.Reason)
	}
	// At 30 life two points are cheap: the Bolt is still cast.
	in, label = drainTable(t, 30)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != label {
		t.Errorf("at 30 life chose %q, want the Bolt", got)
	}
}

// #6767: at 1 life a removal at Falkenrath Noble, which drains for its own
// death, kills the bot when it destroys and does not when it exiles.
func TestAnExileSetsOffNoDeathDrain(t *testing.T) {
	table := func(kill protocol.CardView) aiseat.Input {
		noble := falkenrathNoble(cardID(1))
		noble.Power, noble.Toughness = 6, 6
		v := newView([]protocol.PlayerView{newSeat(0, withLife(1), withHand(kill)), newSeat(1, withLife(30)), newSeat(2, withLife(30))},
			withBattlefield(append([]protocol.CardView{noble}, manaLands(4, 0, 100)...)...), withTurn(9, 2, "end"))
		return input(0, v, passMove(0), castMove(t, 0, kill.InstanceID, "at the Noble", cardTarget(noble.InstanceID)))
	}
	cfg := heuristic.DefaultConfig()
	cfg.ExilesSetOffNoDeaths = false
	exile, destroy := table(utterEnd()), table(myMortify(cardID(20)))
	if got := chose(t, exile, decide(t, heuristic.New(), exile)); got != "at the Noble" {
		t.Errorf("Utter End: chose %q; the exiled Noble drains nothing", got)
	}
	if got := chose(t, exile, decide(t, heuristic.NewWithConfig(cfg), exile)); got == "at the Noble" {
		t.Errorf("with the switch off Utter End is already cast: the test shows nothing")
	}
	if got := chose(t, destroy, decide(t, heuristic.New(), destroy)); got == "at the Noble" {
		t.Errorf("Mortify: cast at the Noble at 1 life, whose death drains the bot out")
	}
}
