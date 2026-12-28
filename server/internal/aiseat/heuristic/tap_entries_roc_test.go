package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_entries_roc_test.go is bot170's Aetherstorm Roc window
// (judged-d050f021-1135-s0, #7627): "Whenever this creature attacks, you
// may pay {E}{E}. If you do, put a +1/+1 counter on it and tap up to one
// target creature defending player controls." Its targets are built when
// it triggers (TargetsFrom), and the catalog could not declare its tap, so
// the pick was priced as removal and went at an already-tapped Valgavoth.
// The row now declares TargetPurpose.Taps, as the live view sends it.

// rocAttackTrigger is the bot's attacking Roc asking where its tap goes.
// entry is the row's declared target purpose, nil as it was before.
func rocAttackTrigger(entry *[]protocol.TargetPurposeView, board ...protocol.CardView) protocol.GameView {
	var pv *protocol.PurposeView
	if entry != nil {
		pv = &protocol.PurposeView{Targets: entry}
	}
	roc := creature(cardID(1), 0, "Aetherstorm Roc", 3, 3, attacking(1), keywords("flying"), func(c *protocol.CardView) {
		c.Tapped = true
		c.AbilityRows = []protocol.AbilityRowView{
			{Kind: "triggered", Label: "Whenever this creature or another creature you control enters, you get {E}"},
			{Kind: "triggered", Label: "You may pay {E}{E}", Purpose: pv},
		}
	})
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(30)), newSeat(2, withLife(30))},
		withBattlefield(append([]protocol.CardView{roc}, board...)...), withTurn(9, 0, "declare_attackers"),
		withChoice(protocol.PendingChoiceView{ID: "c1", Kind: "pick_target", Source: cardID(1),
			Reason:          "up to one target creature defending player controls",
			SharedTargetKey: "x|triggered|1|Aetherstorm Roc — you may pay {E}{E}|step0", PickTarget: &protocol.LegalTargetsView{}}))
}

func TestAetherstormRocTapsAnUntappedBlocker(t *testing.T) {
	// Valgavoth attacked last turn and is still tapped; the reach Odd Acorn
	// Gang is the one creature that can block the flying Roc.
	valgavoth := creature(cardID(10), 1, "Valgavoth, Harrower of Souls", 4, 4, keywords("flying"), func(c *protocol.CardView) { c.Tapped = true })
	gang := creature(cardID(11), 1, "Odd Acorn Gang", 2, 3, keywords("reach"))
	taps := &[]protocol.TargetPurposeView{{Taps: "tap"}}
	moves := cardPickMoves(t, cardID(10), cardID(11))

	if i, why := decideOn(t, heuristic.New(), rocAttackTrigger(taps, valgavoth, gang), moves...); i != 1 {
		t.Errorf("declared: picked %d (%s), want the untapped Odd Acorn Gang", i, why)
	}
	// The switch is what reads the declaration.
	if i, why := decideOn(t, withoutTapEntries(), rocAttackTrigger(taps, valgavoth, gang), moves...); i != 0 {
		t.Errorf("declared, PriceTapEntries off: picked %d (%s), want the tapped Valgavoth as before", i, why)
	}
	// Without the declaration the row is priced as it was in the window.
	if i, why := decideOn(t, heuristic.New(), rocAttackTrigger(nil, valgavoth, gang), moves...); i != 0 {
		t.Errorf("undeclared: picked %d (%s), want the tapped Valgavoth as in the window", i, why)
	}
}

// Config.FreeTapNeedsBlock: with both creatures untapped, the tap goes
// where it stops a block, not at the bigger body that can't block a flyer.
func TestAetherstormRocTapsTheCreatureThatCanBlock(t *testing.T) {
	ground := creature(cardID(10), 1, "Regal Behemoth", 5, 5)
	gang := creature(cardID(11), 1, "Odd Acorn Gang", 2, 3, keywords("reach"))
	taps := &[]protocol.TargetPurposeView{{Taps: "tap"}}
	moves := cardPickMoves(t, cardID(10), cardID(11))
	if i, why := decideOn(t, heuristic.New(), rocAttackTrigger(taps, ground, gang), moves...); i != 1 {
		t.Errorf("picked %d (%s), want the reach Odd Acorn Gang", i, why)
	}
	off := withConfig(func(c *heuristic.Config) { c.FreeTapNeedsBlock = false })
	if i, why := decideOn(t, off, rocAttackTrigger(taps, ground, gang), moves...); i != 0 {
		t.Errorf("FreeTapNeedsBlock off: picked %d (%s), want the bigger Regal Behemoth as before", i, why)
	}
}

// Guard: before attacks, a free tap still goes by body at the seat lowest
// on life, whatever could block.
func TestAFreeTapBeforeAttacksStillGoesByBody(t *testing.T) {
	ground := creature(cardID(10), 1, "Regal Behemoth", 5, 5)
	gang := creature(cardID(11), 1, "Odd Acorn Gang", 2, 3, keywords("reach"))
	v := tapTrigger(t, "precombat_main", "tap target creature", "tap", ground, gang)
	moves := cardPickMoves(t, cardID(11), cardID(10))
	on, _ := decideOn(t, heuristic.New(), v, moves...)
	off, _ := decideOn(t, withConfig(func(c *heuristic.Config) { c.FreeTapNeedsBlock = false }), v, moves...)
	if on != off {
		t.Errorf("before attacks the switch changed the pick: %d on, %d off", on, off)
	}
}
