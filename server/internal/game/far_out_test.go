package game

import "testing"

// S10-10: a Far Out mode prompt accepts the printed count (with its
// repeats) or one or more different modes, and its selections are only
// those.
func TestFarOutModePickAcceptsPrintedOrDistinct(t *testing.T) {
	c := &PendingChoice{
		Kind:            PendingChoiceModePick,
		ModeOptionIndex: []int{0, 1, 2},
		ModeMin:         1, ModeMax: 3,
		ModeRepeatable: true,
		ModeFarOut:     true,
		ModePrintedMin: 3, ModePrintedMax: 3,
	}
	for _, tc := range []struct {
		modes []int
		ok    bool
	}{
		{[]int{0, 0, 0}, true}, // printed: three, repeats allowed
		{[]int{0, 1}, true},    // Far Out: one or more different
		{[]int{2}, true},
		{[]int{0, 0}, false}, // neither: two, with a repeat
		{nil, false},
	} {
		if err := validateModePick(c, tc.modes); (err == nil) != tc.ok {
			t.Errorf("%v: err %v, want ok %v", tc.modes, err, tc.ok)
		}
	}
	for _, sel := range ModePickSelections(c, 100) {
		if validateModePick(c, sel) != nil {
			t.Errorf("selection %v is offered but refused", sel)
		}
	}
}

// S10-10: a spell resolves in per-mode passes only with more modes than
// its count, on a bullet with no Effect of its own.
func TestModePassesOnlyOverTheCount(t *testing.T) {
	ms := &ModeSpec{Min: 1, Max: 1, Options: []ModeOption{{Label: "a"}, {Label: "b"}}}
	if modePassesFor(&StackItem{Modes: []int{0}}, ms) {
		t.Error("one mode of a choose-one spell resolved in passes")
	}
	if !modePassesFor(&StackItem{Modes: []int{0, 1}}, ms) {
		t.Error("two modes of a choose-one spell did not resolve in passes")
	}
	ms.ResolvesEveryMode = true
	if modePassesFor(&StackItem{Modes: []int{0, 1}}, ms) {
		t.Error("a spell that resolves every mode itself resolved in passes")
	}
}
