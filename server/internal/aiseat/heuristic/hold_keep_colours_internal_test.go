package heuristic

import "testing"

// #10205: judged145's seed 14510501, turn 5. Boros Reckoner paid with
// Crag and the Mountains leaves the Plains for a held Swords to
// Plowshares; the worst case spends the Plains on a hybrid symbol.
func TestAHeldAnswerKeepsItsColourBesideAHybridCast(t *testing.T) {
	base := []manaUnit{24, 16, 8, 1, 8, 32} // Crag, Forest, Mountain, Plains, Mountain, Labyrinth
	reckoner := &planCandidate{cost: manaCost{colored: []manaUnit{9, 9, 9}}}
	for _, keeps := range []bool{false, true} {
		swords := &planCandidate{cost: manaCost{colored: []manaUnit{1}}, instant: true, keepsColours: keeps}
		held, ok := holdsFor(base, []*planCandidate{reckoner, swords}, []int{0, 1}, 3, nil)
		if want := keeps; ok != want || (ok && held != 2) {
			t.Errorf("keepsColours %v: held %b, feasible %v; want feasible %v with Swords held", keeps, held, ok, want)
		}
	}
	// A Plains the hybrid can't do without is still spent: two Plains'
	// worth of {W} for a {W}{W} hybrid pair leaves nothing to keep.
	short := []manaUnit{1, 8}
	two := &planCandidate{cost: manaCost{colored: []manaUnit{9, 9}}}
	swords := &planCandidate{cost: manaCost{colored: []manaUnit{1}}, instant: true, keepsColours: true}
	if _, ok := holdsFor(short, []*planCandidate{two, swords}, []int{0, 1}, 3, nil); ok {
		t.Errorf("two units for three symbols: feasible, want not")
	}
}
