package protocol

import "testing"

// trig50 (#8124): a graveyard count before a dying card leaves the
// graveyard. Labels are the engine's, ability texts the printed lines.

var (
	trig50Spiritkeeper = [2]string{"Hallowed Spiritkeeper — create X 1/1 white Spirit creature tokens with flying, where X is the number of creature cards in your graveyard",
		"When this creature dies, create X 1/1 white Spirit creature tokens with flying, where X is the number of creature cards in your graveyard."}
	trig50SeedGuardian = [2]string{"Seed Guardian — create an X/X green Elemental creature token, where X is the number of creature cards in your graveyard",
		"When this creature dies, create an X/X green Elemental creature token, where X is the number of creature cards in your graveyard."}
	trig50Shepherd = [2]string{"Nightmare Shepherd — exile it; if you do, create a 1/1 Nightmare token copy",
		"Whenever another nontoken creature you control dies, you may exile it. If you do, create a token that's a copy of that creature, except it's 1/1 and it's a Nightmare in addition to its other types."}
	trig50Vat = [2]string{"Mimic Vat — exile that card; if you do, return each other card exiled with this artifact to its owner's graveyard",
		"Whenever a nontoken creature dies, you may exile that card. If you do, return each other card exiled with Mimic Vat to its owner's graveyard."}
	trig50Patron = [2]string{"Patron of the Vein — exile the creature and put a +1/+1 counter on each Vampire you control",
		"Whenever a creature an opponent controls dies, exile it and put a +1/+1 counter on each Vampire you control."}
	trig50Skyfisher = [2]string{"Skyfisher Spider — you may gain 1 life for each creature card in your graveyard; if you do, exile this card",
		"When this creature dies, you may gain 1 life for each creature card in your graveyard. If you do, exile this card."}
)

// Hallowed Spiritkeeper's count of creature cards in its controller's
// graveyard counts the creatures that died beside it, so it goes before
// Nightmare Shepherd's or Mimic Vat's exile of one of them.
func TestSuggestTriggerOrderGraveyardCountBeforeTheDyingCardLeaves(t *testing.T) {
	const rule = "a count of your graveyard before a dying card leaves it"
	for _, count := range [][2]string{trig50Spiritkeeper, trig50SeedGuardian} {
		wantFirst(t, 40, count, trig50Shepherd, rule)
		wantFirst(t, 40, count, trig50Vat, rule)
		// Patron of the Vein exiles an opponent's creature, from that
		// opponent's graveyard.
		wantUnsorted(t, 40, count, trig50Patron)
	}
	// Skyfisher Spider exiles its own card if it gains: the Vat may want
	// that card, so the order is the player's.
	wantUnsorted(t, 40, trig50Skyfisher, trig50Vat)
}
