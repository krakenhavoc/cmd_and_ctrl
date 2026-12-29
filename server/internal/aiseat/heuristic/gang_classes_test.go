package heuristic

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// oldGangTries is gangJoinUnder's walk before #10073: the class of each
// candidate found against every earlier one, then every pair i < j.
func oldGangTries(cands []*protocol.CardView) [][]int {
	var out [][]int
	rep := make([]int, len(cands))
	for i := range cands {
		rep[i] = i
		for j := 0; j < i; j++ {
			if rep[j] == j && sameBlocker(cands[i], cands[j]) {
				rep[i] = j
				break
			}
		}
	}
	for i := range cands {
		if rep[i] == i {
			out = append(out, []int{i})
		}
	}
	seenPair := map[[2]int]bool{}
	for i := range cands {
		for j := i + 1; j < len(cands); j++ {
			key := [2]int{min(rep[i], rep[j]), max(rep[i], rep[j])}
			if seenPair[key] {
				continue
			}
			seenPair[key] = true
			out = append(out, []int{i, j})
		}
	}
	return out
}

// #10073: the class walk tries exactly what the pair walk tried, in the
// same order, on boards of a few kinds of blocker mixed at random.
func TestBlockerClassTriesMatchThePairWalk(t *testing.T) {
	r := rand.New(rand.NewPCG(rand.Uint64(), 10073))
	kinds := []protocol.CardView{
		{Power: 1, Toughness: 1, TypeLine: "Token Creature — Soldier"},
		{Power: 1, Toughness: 1, TypeLine: "Token Creature — Soldier", Abilities: []string{"flying"}},
		{Power: 2, Toughness: 2, TypeLine: "Token Creature — Wolf"},
		{Power: 2, Toughness: 2, TypeLine: "Token Creature — Wolf", DamageMarked: 1},
		{Power: 0, Toughness: 4, TypeLine: "Creature — Wall", Abilities: []string{"defender"}},
		{Power: 3, Toughness: 3, TypeLine: "Creature — Beast", Colors: []string{"G"}},
	}
	for round := 0; round < 200; round++ {
		n := r.IntN(40)
		k := 1 + r.IntN(len(kinds))
		cands := make([]*protocol.CardView, n)
		for i := range cands {
			c := kinds[r.IntN(k)]
			cands[i] = &c
		}
		got, want := blockerClassTries(cands), oldGangTries(cands)
		if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
			t.Fatalf("round %d (%d candidates, %d kinds): tries %v, the pair walk %v", round, n, k, got, want)
		}
	}
}

// #10073: anchoredGang skips a blocker identical to the one before it,
// and finds the same gang as when it priced every one, on rows of a few
// kinds of blocker mixed and run together at random.
func TestAnchoredGangSkipsRepeatsWithTheSameAnswer(t *testing.T) {
	in := loadStrengthInput(t, "bad-attack-3c45c5b7-1303-s1")
	p := New()
	st := p.newState(in)
	var def *SeatEval
	for _, c := range st.bf {
		if c.Name == "Oblivion Sower" {
			def = st.evals[c.Controller]
		}
	}
	if def == nil {
		t.Fatal("no defender on the board")
	}
	kinds := []protocol.CardView{
		{Name: "Soldier", Power: 1, Toughness: 1, TypeLine: "Token Creature — Soldier"},
		{Name: "Wolf", Power: 2, Toughness: 2, TypeLine: "Token Creature — Wolf"},
		{Name: "Spider", Power: 1, Toughness: 3, TypeLine: "Token Creature — Spider", Abilities: []string{"reach"}},
		{Name: "Knight", Power: 2, Toughness: 2, TypeLine: "Token Creature — Knight", Abilities: []string{"first strike"}},
		{Name: "Snake", Power: 1, Toughness: 1, TypeLine: "Token Creature — Snake", Abilities: []string{"deathtouch"}},
		{Name: "Wall", Power: 0, Toughness: 5, TypeLine: "Creature — Wall", Abilities: []string{"defender"}},
	}
	attackers := []protocol.CardView{
		{Name: "Giant", Power: 5, Toughness: 5, TypeLine: "Creature — Giant"},
		{Name: "Brute", Power: 3, Toughness: 6, TypeLine: "Creature — Brute", Abilities: []string{"menace"}},
		{Name: "Duelist", Power: 2, Toughness: 4, TypeLine: "Creature — Duelist", Abilities: []string{"first strike"}},
		{Name: "Ox", Power: 1, Toughness: 7, TypeLine: "Creature — Ox"},
	}
	r := rand.New(rand.NewPCG(rand.Uint64(), 10073))
	t.Cleanup(func() { anchoredSkipsRepeats = true })
	found := 0
	for round := 0; round < 300; round++ {
		var blockers []*protocol.CardView
		for len(blockers) < 30 {
			kind := kinds[r.IntN(1+r.IntN(len(kinds)))]
			for n := 1 + r.IntN(6); n > 0; n-- {
				c := kind
				c.InstanceID = fmt.Sprintf("b%d", len(blockers))
				c.Controller = def.ID
				blockers = append(blockers, &c)
			}
		}
		a := attackers[r.IntN(len(attackers))]
		a.InstanceID, a.Controller = "atk", st.me
		menaceJoins, dying := r.IntN(2) == 0, r.IntN(2) == 0
		anchoredSkipsRepeats = true
		got := p.anchoredGang(st, def, &a, blockers, menaceJoins, dying)
		anchoredSkipsRepeats = false
		want := p.anchoredGang(st, def, &a, blockers, menaceJoins, dying)
		if !slices.Equal(got, want) {
			t.Fatalf("round %d (%s, menace joins %v, dying %v): gang %v, pricing every blocker %v", round, a.Name, menaceJoins, dying, got, want)
		}
		if want != nil {
			found++
		}
	}
	if found < 50 {
		t.Errorf("only %d of 300 boards had a gang: the test is not exercising anchoredGang", found)
	}
}
