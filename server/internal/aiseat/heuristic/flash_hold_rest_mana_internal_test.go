package heuristic

import "testing"

// flash_hold_rest_mana_internal_test.go pins #8200's
// Config.FlashHoldRestKeepsMana (flash_hold_rest.go) on data90's seed
// 9090306, round 11: at 3 life with ten mana and Ancient Stone Idol
// (+16.12) held for an opponent's turn. With the switch the bot keeps the
// Idol's mana; off, FlashHoldCastsTheRest casts Mirko from the command
// zone in place of the hold's pass and leaves three lands.
func TestFlashHoldRestKeepsTheHeldCardsMana(t *testing.T) {
	const mirko = "Cast Mirko, Obsessive Theorist from the command zone"
	in := loadStrengthPosition(t, "judged-83d0e845-2411-s3")
	got := spareRockChose(t, in, DefaultConfig())
	if got != "Pass priority" && got != "Cast Ancient Stone Idol" {
		t.Errorf("chose %q: want the hold kept with the Idol's mana", got)
	}
	off := DefaultConfig()
	off.FlashHoldRestKeepsMana = false
	if got := spareRockChose(t, in, off); got != mirko {
		t.Errorf("switch off: chose %q, want the old %q", got, mirko)
	}
}

// TestFlashHoldRestStillCastsBesideTheHeldCard is the guard: a cast that
// leaves the held card's mana, or one worth more than half the held
// card, is not skipped.
func TestFlashHoldRestStillCastsBesideTheHeldCard(t *testing.T) {
	in := loadStrengthPosition(t, "judged-83d0e845-2411-s3")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	find := func(label string) int {
		for i := range in.Moves {
			if in.Moves[i].Label == label {
				return i
			}
		}
		t.Fatalf("no move %q", label)
		return -1
	}
	keep, ok := p.heldCastOf(st, in.Moves, find("Cast Ancient Stone Idol"), 16.12)
	if !ok {
		t.Fatal("no cost for the held Idol")
	}
	mirko := in.Moves[find("Cast Mirko, Obsessive Theorist from the command zone")]
	if !p.spendsFlashHold(st, mirko, 4.89, keep) {
		t.Error("Mirko leaves 3 of the Idol's 10 mana: want it skipped")
	}
	if p.spendsFlashHold(st, mirko, 8.2, keep) {
		t.Error("a cast worth more than half the held card is not skipped")
	}
	cheap := keep
	cheap.cost = parseManaCost("{1}", 0)
	if p.spendsFlashHold(st, mirko, 4.89, cheap) {
		t.Error("a {1} held card beside Mirko's leftovers is payable: want the cast kept")
	}
}
