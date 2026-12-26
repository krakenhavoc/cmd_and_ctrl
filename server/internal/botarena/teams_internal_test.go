package botarena

import "testing"

func TestTeamOrderKeepsTeammatesTogether(t *testing.T) {
	sides := map[int]int{}
	for g := 0; g < 8; g++ {
		o := TeamOrder(g, true)
		for p, k := range o {
			if mateK := o[p^1]; k/2 != mateK/2 {
				t.Fatalf("game %d: chair %d holds spec %d beside spec %d, not its teammate", g, p, k, mateK)
			}
		}
		sides[o[0]/2]++
	}
	if sides[0] != 4 || sides[1] != 4 {
		t.Errorf("over 8 games team 1's side went to spec pairs %v, want 4 each", sides)
	}
	if o := TeamOrder(3, false); o[0] != 0 || o[3] != 3 {
		t.Errorf("no rotation: %v", o)
	}
}

func TestTeamFireCountsOnlyTeammates(t *testing.T) {
	z := func() [][]int { return [][]int{{0, 0, 0, 0}, {0, 0, 0, 0}, {0, 0, 0, 0}, {0, 0, 0, 0}} }
	turn := PressureTurn{Attacks: z(), Damage: z(), LifeLoss: z(), Removed: z(), Targeted: z()}
	turn.Attacks[0][2] = 3 // at the other team: not fire
	turn.Attacks[2][3] = 1
	turn.Removed[1][0] = 2
	turn.Damage[3][2] = 4
	r := GameResult{Pressure: &PressureReport{Turns: []PressureTurn{turn}}, Winner: -1, Winners: []int{2, 3}}
	got := TeamFireOf(r)
	if got != (TeamFire{Attacks: 1, Damage: 4, Removed: 2}) || !got.Any() {
		t.Errorf("TeamFireOf = %+v", got)
	}
	if w := TeamWinner(r); w != 2 {
		t.Errorf("TeamWinner = %d, want 2", w)
	}
	r.Winners = []int{0, 3}
	if w := TeamWinner(r); w != 0 {
		t.Errorf("split winners: TeamWinner = %d, want 0", w)
	}
}
