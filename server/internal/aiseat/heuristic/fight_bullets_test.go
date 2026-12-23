package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fight_bullets_test.go pins Config.FightBulletIsFight (#7456): a modal
// fight bullet is priced as the fight, not as removal of the other pick.

func fightPick(id string, mode, slot int) map[string]any {
	return map[string]any{"kind": "card", "id": id, "mode": mode, "slot": slot}
}

// #7456, data48 table 13, seed 7481302 swapped, turn 6 (ta11c-14-wug):
// Wingmate Roc 3/4, Tireless Provisioner 3/2 and Prosperous Innkeeper 1/1
// against the pin's 5/5 Steelbane Hydra.
func fightBoard(t *testing.T, prey protocol.CardView) (protocol.GameView, string, []protocol.CardView) {
	t.Helper()
	roc := creature(cardID(1), 0, "Wingmate Roc", 3, 4)
	prov := creature(cardID(2), 0, "Tireless Provisioner", 3, 2)
	inn := creature(cardID(3), 0, "Prosperous Innkeeper", 1, 1)
	id := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(commandOfDromoka(id))), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append([]protocol.CardView{roc, prov, inn, prey,
			enchantment(cardID(5), 1, "Raiders' Spoils", "{3}{B}")}, manaLands(4, 0, 100)...)...),
		withTurn(6, 0, "precombat_main"),
	)
	return v, id, []protocol.CardView{roc, prov, inn}
}

func TestFightBulletPricesTheLosingFightBelowTheCounter(t *testing.T) {
	hydra := creature(cardID(4), 1, "Steelbane Hydra", 5, 5)
	v, id, mine := fightBoard(t, hydra)
	roc := mine[0]
	sacAt := bulletPick("player", seatID(1).String(), 0)
	const counterRoc = "Sacrifice and a counter on the Roc"
	const counterFight = "Counter on the Roc and the Roc fights"
	moves := []legal.Move{
		passMove(0),
		bulletCast(t, id, counterRoc, []int{1, 2}, sacAt, bulletPick("card", roc.InstanceID, 1)),
		bulletCast(t, id, counterFight, []int{2, 3}, bulletPick("card", roc.InstanceID, 0),
			fightPick(roc.InstanceID, 1, 0), fightPick(hydra.InstanceID, 1, 1)),
	}
	fights := make([]string, 0, len(mine))
	for _, c := range mine {
		label := "Sacrifice and " + c.Name + " fights the Hydra"
		fights = append(fights, label)
		moves = append(moves, bulletCast(t, id, label, []int{1, 3}, sacAt,
			fightPick(c.InstanceID, 1, 0), fightPick(hydra.InstanceID, 1, 1)))
	}
	on := heuristic.New()
	cfg := heuristic.DefaultConfig()
	cfg.FightBulletIsFight = false
	off := heuristic.NewWithConfig(cfg)
	in := input(0, v, moves...)
	floor := rankValue(t, on, in, counterRoc)
	for _, f := range append(fights, counterFight) {
		if got := rankValue(t, on, in, f); !(got < floor) {
			t.Errorf("%q priced %.2f with the switch; want below %q's %.2f", f, got, counterRoc, floor)
		}
	}
	if got := chose(t, in, decide(t, on, in)); got == counterFight || got == fights[0] || got == fights[1] || got == fights[2] {
		t.Errorf("chose %q, a fight that kills nothing and loses the fighter", got)
	}
	if got := chose(t, in, decide(t, off, in)); got != fights[0] && got != fights[1] && got != fights[2] {
		t.Errorf("switch off: chose %q; the test no longer shows the difference", got)
	}
}

func TestFightBulletKeepsAWinningFight(t *testing.T) {
	bear := creature(cardID(4), 1, "Grizzly Bears", 2, 2)
	v, id, mine := fightBoard(t, bear)
	roc := mine[0]
	const fight = "Sacrifice and the Roc fights the Bears"
	moves := []legal.Move{
		passMove(0),
		bulletCast(t, id, fight, []int{1, 3}, bulletPick("player", seatID(1).String(), 0),
			fightPick(roc.InstanceID, 1, 0), fightPick(bear.InstanceID, 1, 1)),
	}
	in := input(0, v, moves...)
	if got := rankValue(t, heuristic.New(), in, fight); !(got > 0) {
		t.Errorf("%q priced %.2f; a fight the Roc wins should stay positive", fight, got)
	}
}

// CR 608.2c: the counter bullet resolves before the fight, so a 4/2 that
// gets a counter kills a 5/5 it otherwise only damages.
func TestFightBulletGrowsTheFighterByAnEarlierCounter(t *testing.T) {
	hydra := creature(cardID(4), 1, "Steelbane Hydra", 4, 4)
	v, id, mine := fightBoard(t, hydra)
	prov := mine[1]
	const grown = "Counter on the Provisioner and it fights"
	const bare = "Sacrifice and the Provisioner fights"
	moves := []legal.Move{
		passMove(0),
		bulletCast(t, id, grown, []int{2, 3}, bulletPick("card", prov.InstanceID, 0),
			fightPick(prov.InstanceID, 1, 0), fightPick(hydra.InstanceID, 1, 1)),
		bulletCast(t, id, bare, []int{1, 3}, bulletPick("player", seatID(1).String(), 0),
			fightPick(prov.InstanceID, 1, 0), fightPick(hydra.InstanceID, 1, 1)),
	}
	in := input(0, v, moves...)
	p := heuristic.New()
	if g, b := rankValue(t, p, in, grown), rankValue(t, p, in, bare); !(g > b) {
		t.Errorf("%q priced %.2f, %q %.2f; the counter makes the fight a kill", grown, g, bare, b)
	}
}
