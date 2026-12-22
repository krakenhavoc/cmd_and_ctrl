package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// search_entry_board_test.go pins Config.SearchEntryByBoard (#7266): a
// searched land's entry is read from the board, and the next-turn unlock
// counts for a land however it enters.

func searchEntryRaw() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.SearchEntryByBoard = false })
}

// 3-seat 56209 A, atraxa-superfriends, turn 2: Three Visits with Drowned
// Catacomb and Overgrown Tomb in play and no basic. Canopy Vista enters
// tapped (it needs two basics) and was taken as if it entered untapped.
func TestASearchedBattleLandWithNoBasicsIsChargedAsTapped(t *testing.T) {
	hand := withHand(
		creature(cardID(1), 0, "Knight of Autumn", 2, 1, func(c *protocol.CardView) { c.ManaCost = "{1}{G}{W}" }),
		spell(cardID(2), 0, "Swords to Plowshares", "{W}"),
	)
	bf := []protocol.CardView{
		manaLand(cardID(20), 0, "Drowned Catacomb", "Land", "{U|B}"),
		manaLand(cardID(21), 0, "Overgrown Tomb", "Land — Swamp Forest", "{B|G}"),
	}
	bf[0].Tapped, bf[1].Tapped = true, true
	vista := manaLand(cardID(10), 0, "Canopy Vista", "Land — Forest Plains", "{G|W}")
	vista.Purpose = &protocol.PurposeView{LandEntryBasicsAtLeast: 2}
	garden := manaLand(cardID(11), 0, "Temple Garden", "Land — Forest Plains", "{G|W}")
	entering("pay_life")(&garden)
	forest := manaLand(cardID(12), 0, "Forest", "Basic Land — Forest", "{G}")
	in := searchFor(t, newSeat(0, hand), bf, vista, forest, garden)
	if got := chose(t, in, decide(t, searchEntryRaw(), in)); got != "take Canopy Vista" {
		t.Fatalf("with the switch off chose %q: the test no longer shows #7266", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "take Canopy Vista" {
		t.Errorf("chose %q, want a land that does not enter tapped", got)
	}
	// With two basics out the same Vista enters untapped and is not charged.
	bf = append(bf, manaLand(cardID(22), 0, "Plains", "Basic Land — Plains", "{W}"), manaLand(cardID(23), 0, "Island", "Basic Land — Island", "{U}"))
	in2 := searchFor(t, newSeat(0, hand), bf, vista, forest, garden)
	on, off := rankValue(t, heuristic.New(), in2, "take Canopy Vista"), rankValue(t, searchEntryRaw(), in2, "take Canopy Vista")
	if on < off {
		t.Errorf("with two basics out Canopy Vista is priced %+.2f, %+.2f with the switch off: want no charge", on, off)
	}
}

// mixed 55104 A, golgari-reanimator, turn 2: Nature's Lore with City of
// Brass and Forest in play. A Forest earned the next-turn unlock and
// Overgrown Tomb, which makes the same green next turn and black too,
// did not.
func TestASearchedShocklandGetsTheNextTurnUnlock(t *testing.T) {
	hand := withHand(
		creature(cardID(1), 0, "Sakura-Tribe Elder", 1, 1, func(c *protocol.CardView) { c.ManaCost = "{1}{G}" }),
		creature(cardID(2), 0, "Eternal Witness", 2, 1, func(c *protocol.CardView) { c.ManaCost = "{1}{G}{G}" }),
		creature(cardID(3), 0, "Grave Titan", 6, 6, func(c *protocol.CardView) { c.ManaCost = "{4}{B}{B}" }),
	)
	bf := []protocol.CardView{
		manaLand(cardID(20), 0, "City of Brass", "Land", "{W|U|B|R|G}"),
		manaLand(cardID(21), 0, "Forest", "Basic Land — Forest", "{G}"),
	}
	bf[0].Tapped, bf[1].Tapped = true, true
	forest := manaLand(cardID(10), 0, "Forest", "Basic Land — Forest", "{G}")
	tomb := manaLand(cardID(11), 0, "Overgrown Tomb", "Land — Swamp Forest", "{B|G}")
	entering("pay_life")(&tomb)
	in := searchFor(t, newSeat(0, hand), bf, forest, tomb)
	if got := chose(t, in, decide(t, searchEntryRaw(), in)); got != "take Forest" {
		t.Fatalf("with the switch off chose %q: the test no longer shows #7266", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "take Overgrown Tomb" {
		t.Errorf("chose %q, want the shockland that makes the same green and black", got)
	}
	if heuristic.BaselineConfig().SearchEntryByBoard {
		t.Fatal("baseline must read a searched land's raw entry, as before")
	}
}
