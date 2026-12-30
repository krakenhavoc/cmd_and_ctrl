package heuristic

import "testing"

// #10121 (judged137, seed 13710202, turn 11): at 12 life with no
// creatures, the bot had Redemption Arc on Demon of Fate's Design and
// {1}{W} open. It took Tocasia's Dig Site's surveil (+0.50) over the Arc's
// exile (+11.96), which SinkManaLast held back as a repeatable sink, and
// the 6/6 swung with four more creatures for 16. The window is the
// strength position, as the decision log recorded it.
func TestRedemptionArcExilesBeforeTheSurveil(t *testing.T) {
	in := loadTestdataInput(t, "../suite/testdata/strength/judged-3d721648-533-s0.json.gz")
	// With the switch on the exile is the window's best move. The plan
	// casts Laser Screwdriver first, a mana source that still leaves
	// {1}{W} for the exile after it.
	switch got := decideLabel(t, DefaultConfig(), in); got {
	case "Redemption Arc: {1}{W}: Exile enchanted creature.", "Cast Laser Screwdriver":
	default:
		t.Errorf("switch on: chose %q, want the Arc's exile (or the rock that pays for it)", got)
	}
	off := DefaultConfig()
	off.HostExileNotSink = false
	// #10204 (sink_over_line.go, under KillSinkFirst) takes the same sink first: off too.
	off.KillSinkFirst = false
	if got := decideLabel(t, off, in); got != "Tocasia's Dig Site: {3}, {T}: Surveil 1." {
		t.Errorf("switch off: chose %q, want the logged surveil", got)
	}
}

// The exile row is a one-shot only on an Aura the bot controls that is
// attached; the Dig Site's row is not one.
func TestHostExileOneShot(t *testing.T) {
	in := loadTestdataInput(t, "../suite/testdata/strength/judged-3d721648-533-s0.json.gz")
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	arc, dig := -1, -1
	for i, m := range in.Moves {
		switch m.Label {
		case "Redemption Arc: {1}{W}: Exile enchanted creature.":
			arc = i
		case "Tocasia's Dig Site: {3}, {T}: Surveil 1.":
			dig = i
		}
	}
	if arc < 0 || dig < 0 {
		t.Fatal("the position lost its moves")
	}
	if !p.hostExileOneShot(st, in.Moves[arc]) {
		t.Error("the Arc's exile: want a one-shot")
	}
	if p.hostExileOneShot(st, in.Moves[dig]) {
		t.Error("the Dig Site's surveil: want no one-shot")
	}
	off := NewWithConfig(func() Config { c := DefaultConfig(); c.HostExileNotSink = false; return c }())
	if off.hostExileOneShot(st, in.Moves[arc]) {
		t.Error("switch off: want no one-shot")
	}
}
