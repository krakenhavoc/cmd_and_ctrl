package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #10278, seed 15250802 seq 1515 (otc-most-wanted at 3 life): Olivia,
// Opulent Outlaw cast for {3}{R}{W}{B} from Command Tower, Swamp, Plains,
// three Mountains, Luxury Suite and Smoldering Marsh, with Baleful Mastery
// ({3}{B}, or {1}{B}) held for an Ulvenwald Hydra. The printed {3}{B}
// can't be kept beside a six-mana cast, so the keep reserved nothing and
// locked a Plains and a Mountain, and the auto-tapper paid Olivia with
// every black source. The reserve now keeps the {1}{B}: a black source
// and one more, which the eight sources can spare.
func TestAHeldAlternativeCostIsKeptWhenThePrintedOneCannotBe(t *testing.T) {
	tower := dualLand(cardID(1), 0, "Command Tower", "W", "U", "B", "R", "G")
	swamp := manaLand(cardID(2), 0, "Swamp", "Basic Land — Swamp", "{B}")
	plains := manaLand(cardID(3), 0, "Plains", "Basic Land — Plains", "{W}")
	m1 := manaLand(cardID(4), 0, "Mountain", "Basic Land — Mountain", "{R}")
	m2 := manaLand(cardID(5), 0, "Mountain", "Basic Land — Mountain", "{R}")
	m3 := manaLand(cardID(6), 0, "Mountain", "Basic Land — Mountain", "{R}")
	suite := dualLand(cardID(7), 0, "Luxury Suite", "B", "R")
	marsh := dualLand(cardID(8), 0, "Smoldering Marsh", "B", "R")
	sources := []protocol.CardView{tower, swamp, plains, m1, m2, m3, suite, marsh}
	olivia := spell(cardID(10), 0, "Olivia, Opulent Outlaw", "{3}{R}{W}{B}")
	olivia.TypeLine = "Legendary Creature — Vampire Assassin"
	mastery := spell(cardID(11), 0, "Baleful Mastery", "{3}{B}")
	mastery.AlternativeCosts = []protocol.AlternativeCostView{{Key: "alt", Label: "You may pay {1}{B} rather than pay this spell's mana cost.", ManaCost: "{1}{B}"}}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(olivia, mastery)), newSeat(1)},
		withBattlefield(sources...), withTurn(15, 0, "precombat_main"))

	black := map[string]bool{tower.InstanceID: true, swamp.InstanceID: true, suite.InstanceID: true, marsh.InstanceID: true}
	kept := func(cfg heuristic.Config) (n, b int) {
		price := keepPrice(t, heuristic.NewWithConfig(cfg), v, olivia)
		for _, s := range sources {
			if price(s.InstanceID) >= 3.5 { // a held instant's reserve
				n++
				if black[s.InstanceID] {
					b++
				}
			}
		}
		return n, b
	}
	if n, b := kept(heuristic.DefaultConfig()); n != 2 || b < 1 {
		t.Errorf("reserve for Baleful Mastery: %d sources, %d of them black; want {1}{B}'s two with a black one", n, b)
	}
	off := heuristic.DefaultConfig()
	off.KeepHeldAltCost = false
	if n, _ := kept(off); n != 0 {
		t.Errorf("KeepHeldAltCost off reserved %d sources; want none (the printed {3}{B} doesn't fit beside Olivia)", n)
	}
	// The printed cost is still what is kept when the cast can spare it.
	bears := spell(cardID(12), 0, "Grizzly Bears", "{1}{G}")
	bears.TypeLine = "Creature — Bear"
	v2 := newView([]protocol.PlayerView{newSeat(0, withHand(bears, mastery)), newSeat(1)},
		withBattlefield(sources...), withTurn(15, 0, "precombat_main"))
	price := keepPrice(t, heuristic.New(), v2, bears)
	n := 0
	for _, s := range sources {
		if price(s.InstanceID) >= 3.5 {
			n++
		}
	}
	if n != 4 {
		t.Errorf("beside Grizzly Bears the reserve took %d sources; want the printed {3}{B}'s four", n)
	}
}
