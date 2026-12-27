package heuristic

import (
	"math/rand/v2"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// wide_board_cost_internal_test.go pins the answers of the reads #8623
// made cheaper.

// bestMatching is maxWeightMatching by trying everything.
func bestMatching(profit [][]int, targets int, used []bool) int {
	if len(profit) == 0 {
		return 0
	}
	best := bestMatching(profit[1:], targets, used)
	for t, w := range profit[0] {
		if w <= 0 || used[t] {
			continue
		}
		used[t] = true
		best = max(best, w+bestMatching(profit[1:], targets, used))
		used[t] = false
	}
	return best
}

func TestMaxWeightMatchingIsTheBestOne(t *testing.T) {
	r := rand.New(rand.NewPCG(8623, 1))
	for range 2000 {
		blockers, targets := r.IntN(6), r.IntN(6)
		profit := make([][]int, blockers)
		for b := range profit {
			profit[b] = make([]int, targets)
			for i := range profit[b] {
				profit[b][i] = r.IntN(9) - 3
			}
		}
		want := bestMatching(profit, targets, make([]bool, targets))
		if got := maxWeightMatching(profit, targets); got != want {
			t.Fatalf("maxWeightMatching(%v, %d) = %d, the best is %d", profit, targets, got, want)
		}
	}
}

// decide's state reads the split Rank's judged, keyed by where the
// Equipment is and goes; a struct copy judges its own.
func TestHasteShareCarriesEquipSplits(t *testing.T) {
	in := hasteShareInput()
	p := New()
	p.hasteRuns = &hasteShare{seat: in.Seat}
	ranked, decided := p.newState(in), p.newState(in)
	p.shareHasteRuns(ranked, in.Seat)
	p.shareHasteRuns(decided, in.Seat)
	cards := ranked.view.Battlefield.Cards
	src := &protocol.CardView{InstanceID: "blade", Controller: ranked.me, TypeLine: "Artifact — Equipment"}
	host, target := &cards[0], &cards[1]

	want := p.judgeEquipSplit(ranked, src, host, target)
	if got := p.sharedSplit(ranked, src, host, target); got != want {
		t.Fatalf("the shared split %+v is not the judged one, %+v", got, want)
	}
	if n := len(p.hasteRuns.splits); n != 1 {
		t.Fatalf("%d splits kept, want 1", n)
	}
	// A mark on the kept answer shows who reads it.
	mark := equipSplit{ruled: true, value: 86.23}
	for k := range p.hasteRuns.splits {
		p.hasteRuns.splits[k] = mark
	}
	if got := p.sharedSplit(decided, src, host, target); got != mark {
		t.Errorf("decide's state judged again: %+v", got)
	}
	if got := p.sharedSplit(decided, src, target, host); got == mark {
		t.Errorf("the move the other way read this one's answer")
	}
	cp := *decided
	if got := p.sharedSplit(&cp, src, host, target); got == mark {
		t.Errorf("a struct copy of the state read the share")
	}
}

// A counter anthem the stack already removes pumps nothing, though the
// stack is now asked only about a permanent with such a row.
func TestADoomedCounterAnthemPumpsNothing(t *testing.T) {
	asc := protocol.CardView{InstanceID: "a", Name: "Beastmaster Ascension", Controller: "me", TypeLine: "Enchantment",
		Counters: map[string]int{"quest": 6},
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
			Fires: "creature_attacks", CounterAnthem: &protocol.CounterAnthemView{Kind: "quest", Threshold: 7, Pump: protocol.PumpView{Power: 5, Toughness: 5}}}}}}
	gob := &protocol.CardView{InstanceID: "g", Controller: "me", TypeLine: "Creature — Goblin", Power: 1, Toughness: 1}
	v := &protocol.GameView{Battlefield: protocol.ZoneView{Cards: []protocol.CardView{asc, *gob}}}
	st := &state{me: "me", myTurn: true, counterAnthems: true, step: "precombat_main", view: v,
		bf: map[string]*protocol.CardView{"a": &v.Battlefield.Cards[0], "g": &v.Battlefield.Cards[1]}, stack: map[string]*protocol.CardView{}}
	if got := counterAnthemPumped(st, []*protocol.CardView{gob})[0].Power; got != 6 {
		t.Fatalf("the seventh counter pumps the Goblin to %d, want 6", got)
	}
	answers := []string{"remove"}
	v.Stack = protocol.ZoneView{Cards: []protocol.CardView{{InstanceID: "b", Name: "Disenchant", Controller: "them", TypeLine: "Instant",
		Purpose: &protocol.PurposeView{Answers: &answers}}}}
	v.StackItems = []protocol.StackItemView{{ID: "i", Kind: "spell", Controller: "them", SourceCardID: "b", Targets: []protocol.TargetRefView{{Kind: "card", ID: "a"}}}}
	st.stack["b"] = &v.Stack.Cards[0]
	if got := counterAnthemPumped(st, []*protocol.CardView{gob})[0].Power; got != 1 {
		t.Errorf("with the Ascension about to leave, the Goblin attacks as %d, want 1", got)
	}
}
