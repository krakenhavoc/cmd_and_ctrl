package game

// autotap_held_board.go — #10045 (tap108, found by tap109). While the
// player may still play a land, the held-card judge counts a held card as
// payable with one land from hand played first (#6777, heldJudge.lands).
// So a split that keeps a held card's colour on the battlefield tied with
// one that leaves it only to the unplayed land, and the climb kept the
// first it met. Promise of Loyalty {4}{W}, with both Islands and a Plains
// locked and City of Brass in hand, tapped Cinder Glade over Sulfur Falls:
// Rites of Flourishing {2}{G} could then be paid only through the drop,
// which is one mana, a City of Brass ping, and no land for a second green
// card (wide table 2, seed 10911004, seq 1862).
//
// One key of heldScore, lockedBoard, counts tap105's locked again with
// no land drop: Rites stays payable beside the locks from Cinder Glade,
// not from City of Brass in hand. It ranks just below locked, so a split
// that keeps more held cards payable with the drop still wins. It is read
// only for a payment with locks. Without them, two splits that each leave
// a held card's colour to the drop are a real tie (tap56's guards: a
// Swamp or a Mountain kept beside a fastland in hand pays both {B} and
// {R}{B}), and the order below decides as before. With no land to play it
// equals locked, and nothing changes.

// withoutLandDrop is f's count with no land from hand played first.
func (j *heldJudge) withoutLandDrop(f func() int) int {
	lands := j.lands
	j.lands = nil
	defer func() { j.lands = lands }()
	return f()
}
