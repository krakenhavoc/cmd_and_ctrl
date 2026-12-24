package protocol

import "testing"

// #7159's "damage to each creature before your new creatures" also put
// its controller's damage sweep ahead of a maker that would first have
// taken their creatures out of its reach, as #7875 found for destroy-all.
// Abdel Adrian, Gorion's Ward's exile until he leaves goes first; Day of
// the Dragons and Indoctrination Attendant keep their places. Labels are
// the engine's, ability texts the printed lines.
func TestSuggestTriggerOrderYourExileBeforeYourDamageSweep(t *testing.T) {
	const rule = "your exile until it leaves before your sweep"
	abdel := [2]string{"Abdel Adrian, Gorion's Ward — exile any number of other nonland permanents you control until Abdel Adrian leaves the battlefield; create a 1/1 Soldier for each",
		"When Abdel Adrian enters, exile any number of other nonland permanents you control until Abdel Adrian leaves the battlefield. Create a 1/1 white Soldier creature token for each permanent exiled this way."}
	day := [2]string{"Day of the Dragons — exile all creatures you control; create that many 5/5 Dragons",
		"When this enchantment enters, exile all creatures you control. Then create that many 5/5 red Dragon creature tokens with flying."}
	attendant := [2]string{"Indoctrination Attendant — you may return another permanent you control to its owner's hand; if you do, create a Mite",
		"When this creature enters, you may return another permanent you control to its owner's hand. If you do, create a 1/1 colorless Phyrexian Mite artifact creature token with toxic 1 and \"This token can't block.\""}
	kozilek := [2]string{"Kozilek's Return — 5 damage to each creature",
		"Whenever you cast an Eldrazi creature spell with mana value 7 or greater, you may exile this card from your graveyard. If you do, Kozilek's Return deals 5 damage to each creature."}
	hordecaller := [2]string{"Razorkin Hordecaller — create a 1/1 red Gremlin creature token",
		"Whenever you attack, create a 1/1 red Gremlin creature token."}

	wantFirst(t, 30, abdel, kozilek, rule)
	wantUnsorted(t, 30, kozilek, day)
	wantUnsorted(t, 30, kozilek, attendant)
	// #7159's pairs are unchanged.
	wantFirst(t, 30, kozilek, hordecaller, "damage to each creature before your new creatures")
}
