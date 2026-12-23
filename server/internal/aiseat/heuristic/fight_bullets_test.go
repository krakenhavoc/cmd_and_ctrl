package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fight_bullets_test.go pins Config.PriceFightBullets (#7456): a modal
// "Target creature you control fights target creature you don't control"
// bullet is priced by who survives the fight, not as removal of the
// other creature whatever the powers.

// fightPick is a pick of clause slot of the cast's occ-th chosen mode.
func fightPick(kind, id string, occ, slot int) map[string]any {
	return map[string]any{"kind": kind, "id": id, "mode": occ, "slot": slot}
}

func fightBulletsOff() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceFightBullets = false
	return heuristic.NewWithConfig(cfg)
}

// #7456, data48 table 13 seed 7481302 B, turn 6 (ta11c-14-wug): Wingmate
// Roc 3/4, Tireless Provisioner 3/2 and Prosperous Innkeeper 1/1 against
// the pin's 5/5 Steelbane Hydra. Each fight loses the bot's creature and
// kills nothing, and all three were priced +8.07.
func TestALosingFightBulletIsNotRemoval(t *testing.T) {
	roc := creature(cardID(1), 0, "Wingmate Roc", 3, 4)
	innkeeper := creature(cardID(2), 0, "Prosperous Innkeeper", 1, 1)
	hydra := creature(cardID(3), 1, "Steelbane Hydra", 5, 5)
	id := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(commandOfDromoka(id))), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append([]protocol.CardView{roc, innkeeper, hydra,
			enchantment(cardID(4), 1, "Thassa, God of the Sea", "{2}{U}")}, manaLands(4, 0, 100)...)...),
		withTurn(6, 0, "precombat_main"),
	)
	const rocFights, innFights, counter = "Edict and the Roc fights the Hydra", "Edict and the Innkeeper fights the Hydra", "Edict and a counter on the Roc"
	sacAt := fightPick("player", seatID(1).String(), 0, 0)
	in := input(0, v,
		passMove(0),
		bulletCast(t, id, rocFights, []int{1, 3}, sacAt, fightPick("card", roc.InstanceID, 1, 0), fightPick("card", hydra.InstanceID, 1, 1)),
		bulletCast(t, id, innFights, []int{1, 3}, sacAt, fightPick("card", innkeeper.InstanceID, 1, 0), fightPick("card", hydra.InstanceID, 1, 1)),
		bulletCast(t, id, counter, []int{1, 2}, sacAt, fightPick("card", roc.InstanceID, 1, 0)),
	)
	on, off := heuristic.New(), fightBulletsOff()
	for _, l := range []string{rocFights, innFights} {
		if a, b := rankValue(t, on, in, l), rankValue(t, off, in, l); !(a < b) {
			t.Errorf("%q priced %.2f with the switch, %.2f without; want it lower", l, a, b)
		}
		if a, c := rankValue(t, on, in, l), rankValue(t, on, in, counter); !(a < c) {
			t.Errorf("%q priced %.2f, not below the counter's %.2f", l, a, c)
		}
	}
	if got := chose(t, in, decide(t, on, in)); got != counter {
		t.Errorf("chose %q; want %q", got, counter)
	}
	if got := chose(t, in, decide(t, off, in)); got == counter {
		t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
	}
}

// A fight the bot's creature wins keeps a price above passing, and a
// counter bullet earlier in the same cast grows the fighter first (CR
// 608.2c): a 3/4 with the counter is a 4/5, which kills a 4/4 and lives.
func TestAWinningFightBulletKeepsItsPrice(t *testing.T) {
	roc := creature(cardID(1), 0, "Wingmate Roc", 3, 4)
	bear := creature(cardID(2), 1, "Grizzly Bears", 2, 2)
	ogre := creature(cardID(3), 1, "Hill Giant", 4, 4)
	id := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(commandOfDromoka(id))), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append([]protocol.CardView{roc, bear, ogre}, manaLands(4, 0, 100)...)...),
		withTurn(6, 0, "precombat_main"),
	)
	const intoBear, grownIntoOgre, intoOgre = "The Roc fights the Bears", "A counter on the Roc, then it fights the Giant", "The Roc fights the Giant"
	in := input(0, v,
		passMove(0),
		bulletCast(t, id, intoBear, []int{0, 3}, fightPick("card", cardID(9), 0, 0),
			fightPick("card", roc.InstanceID, 1, 0), fightPick("card", bear.InstanceID, 1, 1)),
		bulletCast(t, id, grownIntoOgre, []int{2, 3}, fightPick("card", roc.InstanceID, 0, 0),
			fightPick("card", roc.InstanceID, 1, 0), fightPick("card", ogre.InstanceID, 1, 1)),
		bulletCast(t, id, intoOgre, []int{0, 3}, fightPick("card", cardID(9), 0, 0),
			fightPick("card", roc.InstanceID, 1, 0), fightPick("card", ogre.InstanceID, 1, 1)),
	)
	on := heuristic.New()
	if v := rankValue(t, on, in, intoBear); !(v > 0) {
		t.Errorf("%q priced %.2f; a fight the Roc wins should beat passing", intoBear, v)
	}
	if a, b := rankValue(t, on, in, grownIntoOgre), rankValue(t, on, in, intoOgre); !(a > b) || !(a > 0) {
		t.Errorf("%q priced %.2f, %q %.2f; want the grown fight above passing and above the ungrown one", grownIntoOgre, a, intoOgre, b)
	}
}
