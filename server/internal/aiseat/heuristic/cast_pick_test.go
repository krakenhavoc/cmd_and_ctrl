package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_pick_test.go pins #7322's Config.CastPickNeedsMana on OTC 390018's
// turn 12 at a readable size: Dire Fleet Daredevil in the bot's hand,
// Blasphemous Act in an opponent's graveyard costing {3}{R} on this board
// (its CostOnBoard), and six lands, some already spent on Cazur.

const daredevilRow = "Dire Fleet Daredevil — exile target instant or sorcery card from an opponent's graveyard; you may cast it this turn"

// daredevilBoard is the bot's main phase with `untapped` of its six
// lands untapped. actOnBoard is the Act's CostOnBoard ("" for none, so
// its printed {8}{R} is read).
func daredevilBoard(t *testing.T, untapped int, actOnBoard string) (protocol.GameView, []legal.Move) {
	t.Helper()
	dd := creature(cardID(1), 0, "Dire Fleet Daredevil", 2, 1, keywords("first strike"))
	dd.ManaCost = "{1}{R}"
	dd.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: daredevilRow,
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, CastsPick: true}}}}}
	act := sorcery(cardID(2), 1, "Blasphemous Act", "{8}{R}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "damage", Amount: 13}})
	act.CostOnBoard = actOnBoard
	bf := manaLands(6, 0, 100)
	for i := untapped; i < len(bf); i++ {
		bf[i].Tapped = true
	}
	bf = append(bf,
		creature(cardID(10), 0, "Cazur", 4, 4),
		creature(cardID(20), 1, "Vampire", 5, 5), creature(cardID(21), 1, "Vampire", 4, 4),
		creature(cardID(22), 1, "Vampire", 3, 3), creature(cardID(23), 1, "Vampire", 3, 3),
	)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(32), withHand(dd)), newSeat(1, withLife(38), withGraveyardCards(act))},
		withBattlefield(bf...), withTurn(12, 0, "postcombat_main"))
	return v, []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Dire Fleet Daredevil")}
}

func castPickPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CastPickNeedsMana = on
	return heuristic.NewWithConfig(c)
}

// Two lands left after Cazur: the Daredevil would strand the Act, so it
// is held; off, it is cast as before.
func TestDaredevilWaitsForTheMana(t *testing.T) {
	v, moves := daredevilBoard(t, 2, "{3}{R}")
	if i, why := decideOn(t, castPickPolicy(false), v, moves...); i != 1 {
		t.Fatalf("switch off: chose %d (%s); want the old cast, or the test shows nothing", i, why)
	}
	if i, why := decideOn(t, castPickPolicy(true), v, moves...); i != 0 {
		t.Fatalf("chose %d (%s); want the Daredevil held while the Act would be stranded", i, why)
	}
}

// With all six lands the Act is payable after the Daredevil, so it is cast.
func TestDaredevilCastWithTheManaForItsSpell(t *testing.T) {
	v, moves := daredevilBoard(t, 6, "{3}{R}")
	if i, why := decideOn(t, castPickPolicy(true), v, moves...); i != 1 {
		t.Fatalf("chose %d (%s); want the Daredevil cast with four lands left for the Act", i, why)
	}
}

// A spell the bot could not pay for on any turn this board allows (the
// printed {8}{R}) holds nothing back: the Daredevil is the body it is.
func TestDaredevilIsABodyWhenNoSpellIsInReach(t *testing.T) {
	v, moves := daredevilBoard(t, 2, "")
	if i, why := decideOn(t, castPickPolicy(true), v, moves...); i != 1 {
		t.Fatalf("chose %d (%s); want the Daredevil cast: the Act is out of reach on any turn", i, why)
	}
}
