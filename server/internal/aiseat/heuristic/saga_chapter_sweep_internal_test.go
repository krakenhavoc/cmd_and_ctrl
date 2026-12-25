package heuristic

import "testing"

// saga_chapter_sweep_internal_test.go pins #8140's
// Config.PriceSagaChapterSweep (saga_chapter_sweep.go) on data88's seed
// 8888103, round 10: heads-up, the last opponent on 3 life with two 2/2s,
// and the bot's Patron of the Vein and two Vampire Demons on the board.
// With the switch the Saga is priced as the wipe its chapter I is, and the
// bot keeps its board; off, it casts The Night of the Doctor as a +3.00
// enchantment.
func TestASagaWhoseChapterOneIsAWipeIsPricedAsTheWipe(t *testing.T) {
	const saga = "Cast The Night of the Doctor"
	in := loadStrengthPosition(t, "judged-53862e72-1459-s0")
	// It casts Clavileño, First of the Blessed instead.
	if got := spareRockChose(t, in, DefaultConfig()); got == saga {
		t.Errorf("chose %q: the Saga's chapter I destroys the bot's own lethal board", got)
	}
	off := DefaultConfig()
	off.PriceSagaChapterSweep = false
	if got := spareRockChose(t, in, off); got != saga {
		t.Errorf("switch off: chose %q, want the old %q", got, saga)
	}
}
