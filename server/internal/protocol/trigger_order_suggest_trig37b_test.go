package protocol

import "testing"

// #7875: a creature maker that exiles or returns its controller's own
// permanents is not put behind their destroy-all, which would kill what
// it takes out of reach. Abdel Adrian, Gorion's Ward's optional exile
// until he leaves goes first; Day of the Dragons and Indoctrination
// Attendant keep their places. Labels are the engine's, ability texts the
// printed lines.
func TestSuggestTriggerOrderYourExileBeforeYourDestroyAll(t *testing.T) {
	const rule = "your exile until it leaves before your destroy-all"
	abdel := [2]string{"Abdel Adrian, Gorion's Ward — exile any number of other nonland permanents you control until Abdel Adrian leaves the battlefield; create a 1/1 Soldier for each",
		"When Abdel Adrian enters, exile any number of other nonland permanents you control until Abdel Adrian leaves the battlefield. Create a 1/1 white Soldier creature token for each permanent exiled this way."}
	day := [2]string{"Day of the Dragons — exile all creatures you control; create that many 5/5 Dragons",
		"When this enchantment enters, exile all creatures you control. Then create that many 5/5 red Dragon creature tokens with flying."}
	attendant := [2]string{"Indoctrination Attendant — you may return another permanent you control to its owner's hand; if you do, create a Mite",
		"When this creature enters, you may return another permanent you control to its owner's hand. If you do, create a 1/1 colorless Phyrexian Mite artifact creature token with toxic 1 and \"This token can't block.\""}
	dalek := [2]string{"Dalek Intensive Care — exile a non-Dalek creature you control; if you do, create a 3/3 Dalek",
		"At the beginning of your upkeep, exile a non-Dalek creature you control. If you do, create a 3/3 black Dalek artifact creature token with menace. It gains haste until end of turn."}
	magister := [2]string{"Magister of Worth — destroy all creatures other than Magister of Worth",
		"Will of the council — When this creature enters, starting with you, each player votes for grace or condemnation. If grace gets more votes, each player returns each creature card from their graveyard to the battlefield. If condemnation gets more votes or the vote is tied, destroy all creatures other than this creature."}
	avatar := [2]string{"Wakening Sun's Avatar — destroy all non-Dinosaur creatures",
		"When this creature enters, if you cast it from your hand, destroy all non-Dinosaur creatures."}
	novablast := [2]string{"Novablast Wurm — destroy all other creatures", "Whenever this creature attacks, destroy all other creatures."}
	hordecaller := [2]string{"Razorkin Hordecaller — create a 1/1 red Gremlin creature token",
		"Whenever you attack, create a 1/1 red Gremlin creature token."}
	hulk := [2]string{"Hulk — destroy all artifacts", "When Hulk enters, destroy all artifacts."}

	for _, tr := range [][2]string{abdel, day, attendant} {
		if got := traitsOf(tr); !got.MovesOwnPermanents || !got.MakesOwnCreature {
			t.Errorf("%q: moves own %v, makes own creature %v; want both", tr[0], got.MovesOwnPermanents, got.MakesOwnCreature)
		}
	}
	if !traitsOf(abdel).ExilesOwnUntil || traitsOf(day).ExilesOwnUntil || traitsOf(dalek).MovesOwnPermanents {
		t.Error("only Abdel Adrian exiles until he leaves, and Dalek Intensive Care's paid exile moves nothing")
	}
	for _, d := range [][2]string{novablast, magister, avatar} {
		wantFirst(t, 30, abdel, d, rule)
		wantUnsorted(t, 30, d, day)
		wantUnsorted(t, 30, d, attendant)
	}
	// The catalog's other exiles of any number until the source leaves.
	battlement := [2]string{"Lumbering Battlement — exile any number of other nontoken creatures you control until it leaves the battlefield",
		"When this creature enters, exile any number of other nontoken creatures you control until it leaves the battlefield."}
	protector := [2]string{"Glorious Protector — you may exile any number of non-Angel creatures you control until this creature leaves the battlefield",
		"When this creature enters, you may exile any number of non-Angel creatures you control until this creature leaves the battlefield."}
	for _, tr := range [][2]string{battlement, protector} {
		wantFirst(t, 30, tr, novablast, rule)
	}
	// A destroy that can't reach a creature leaves Abdel where he is, and
	// #7674's pairs are unchanged.
	wantUnsorted(t, 30, hulk, abdel)
	wantFirst(t, 30, novablast, hordecaller, "your destroy-all before your new creatures")
	wantFirst(t, 30, novablast, dalek, "your destroy-all before your new creatures")
}
