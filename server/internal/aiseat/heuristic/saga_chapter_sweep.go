package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// saga_chapter_sweep.go is #8140's Config.PriceSagaChapterSweep: a Saga
// whose chapter I is a board wipe is priced on its cast as that wipe.
//
// A Saga's chapter I triggers as the Saga enters: its controller puts a
// lore counter on it as it enters (CR 714.3a), and that counter triggers
// the chapter (CR 714.2b). The Night of the Doctor's chapter I is
// "Destroy all creatures", and its row declares the sweep on the wire.
// The cast price read only the card's own purpose, so the Saga was a
// six-mana enchantment body (+3.00) with no sweep in it. In data88's
// seed 8888103, round 10, heads-up against a seat at 3 life with two
// 2/2s, the bot cast it over its own Patron of the Vein (21/21) and two
// Vampire Demons, then fed all ten creatures to Viscera Seer, where
// attacking won the game. own_sweep_drains.go's heldSweeps already reads
// this chapter for the drain side.
//
// With the switch on, a cast of a Saga whose card declares no sweep of its
// own adds its chapter I row's sweep to the cast's purpose, so it is
// priced as a sorcery wipe is: sweepValue's board arithmetic, the wipe
// reserve, the drains. A creature Saga is left out: its body is part of
// the board the sweep reads, and no catalog creature Saga opens on a
// wipe. Chapter I's other purposes are not read here.

// sagaChapterOneSweeps is the sweep the chapter I row of Saga c declares,
// nil when c is not a noncreature Saga, declares a sweep of its own, or
// its chapter I declares none.
func sagaChapterOneSweeps(c *protocol.CardView, ps purposeSet) []protocol.SweepView {
	if c == nil || len(ps.sweeps) > 0 || isCreature(c) || !isType(c, "saga") {
		return nil
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || !strings.HasPrefix(r.Label, "I:") {
			continue
		}
		if r.Purpose != nil && r.Purpose.Sweep != nil {
			return []protocol.SweepView{*r.Purpose.Sweep}
		}
		return nil
	}
	return nil
}
