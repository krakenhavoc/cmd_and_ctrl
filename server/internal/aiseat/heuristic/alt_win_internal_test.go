package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// alt_win_internal_test.go pins Config.PriceAltWins' grades (#8277): each
// declared kind read met, one step away or far from the view.

func altWinCard(id, controller, typeLine string, w protocol.WinConditionView) protocol.CardView {
	return protocol.CardView{InstanceID: id, Name: id, Owner: controller, Controller: controller,
		TypeLine: typeLine, KnownByYou: true, Purpose: &protocol.PurposeView{WinsGame: &w}}
}

func altWinState(t *testing.T, opp func(*protocol.PlayerView), bf ...protocol.CardView) *state {
	t.Helper()
	v := protocol.GameView{ID: "g", Turn: protocol.TurnView{Seq: 9, Number: 9, Step: "precombat_main"}}
	v.Seats = []protocol.PlayerView{{ID: seatA.String(), Seat: 0, Life: 40}, {ID: seatB.String(), Seat: 1, Life: 40,
		Library: protocol.ZoneView{Kind: "library", Count: 60}}}
	if opp != nil {
		opp(&v.Seats[1])
	}
	v.Battlefield = protocol.ZoneView{Kind: "battlefield", Cards: bf}
	return NewWithConfig(DefaultConfig()).newState(aiseat.Input{View: v, Seat: seatA})
}

func TestAltWinGrades(t *testing.T) {
	cfg := DefaultConfig()
	b := seatB.String()
	life := func(n int) func(*protocol.PlayerView) { return func(p *protocol.PlayerView) { p.Life = n } }
	lib := func(n int) func(*protocol.PlayerView) { return func(p *protocol.PlayerView) { p.Library.Count = n } }
	hand := func(n int) func(*protocol.PlayerView) { return func(p *protocol.PlayerView) { p.Hand.Count = n } }
	felidar := altWinCard("felidar", b, "Creature — Cat Beast", protocol.WinConditionView{Kind: "life_at_least", N: 40})
	asc := altWinCard("asc", b, "Enchantment", protocol.WinConditionView{Kind: "self_counters_at_least", N: 20, Counter: "growth"})
	tyrant := altWinCard("tyrant", b, "Creature — Dragon", protocol.WinConditionView{Kind: "controls_at_least", N: 4, Type: "Artifact"})
	labman := altWinCard("labman", b, "Creature — Human Wizard", protocol.WinConditionView{Kind: "draw_from_empty_library"})
	tris := altWinCard("tris", b, "Creature — Human Wizard", protocol.WinConditionView{Kind: "hand_exactly", N: 13})
	arts := []protocol.CardView{{InstanceID: "t1", Controller: b, TypeLine: "Token Artifact — Treasure"}, {InstanceID: "t2", Controller: b, TypeLine: "Artifact"}, {InstanceID: "t3", Controller: b, TypeLine: "Artifact Creature — Golem"}}
	cases := []struct {
		name     string
		st       *state
		card     string
		entering bool
		want     altWinGrade
	}{
		{"Felidar at 44", altWinState(t, life(44), felidar), "felidar", false, altWinMet},
		{"Felidar at 36", altWinState(t, life(36), felidar), "felidar", false, altWinNear},
		{"Felidar at 35", altWinState(t, life(35), felidar), "felidar", false, altWinFar},
		{"Ascendancy at 18", altWinState(t, nil, withCounters(asc, "growth", 18)), "asc", false, altWinNear},
		{"Ascendancy at 20", altWinState(t, nil, withCounters(asc, "growth", 20)), "asc", false, altWinMet},
		{"Ascendancy at 5", altWinState(t, nil, withCounters(asc, "growth", 5)), "asc", false, altWinFar},
		{"Tyrant with 3 artifacts of 4", altWinState(t, nil, append([]protocol.CardView{tyrant}, arts...)...), "tyrant", false, altWinNear},
		{"Tyrant with 1 artifact of 4", altWinState(t, nil, tyrant, arts[0]), "tyrant", false, altWinFar},
		{"Lab Man on an empty library", altWinState(t, lib(0), labman), "labman", false, altWinMet},
		{"Lab Man on one card", altWinState(t, lib(1), labman), "labman", false, altWinNear},
		{"Lab Man on 30", altWinState(t, lib(30), labman), "labman", false, altWinFar},
		{"Triskaidekaphile at 13", altWinState(t, hand(13), tris), "tris", false, altWinMet},
		{"Triskaidekaphile at 7", altWinState(t, hand(7), tris), "tris", false, altWinFar},
	}
	for _, c := range cases {
		card := c.st.bf[c.card]
		if got := c.st.altWinGradeOf(cfg, card, b, c.entering); got != c.want {
			t.Errorf("%s: grade %d, want %d", c.name, got, c.want)
		}
	}
	// The bot's own alternate win has no removal floor.
	mine := altWinCard("mine", seatA.String(), "Creature — Cat Beast", protocol.WinConditionView{Kind: "life_at_least", N: 40})
	st := altWinState(t, nil, mine)
	if f := st.altWinFloor(cfg, st.bf["mine"], seatA.String(), false); f != 0 {
		t.Errorf("the bot's own Sovereign has floor %.2f, want 0", f)
	}
}

func withCounters(c protocol.CardView, kind string, n int) protocol.CardView {
	c.Counters = map[string]int{kind: n}
	return c
}

// A second cast of Approach of the Second Sun is read from the log: the
// first is remembered after it has left it.
func TestSecondCastIsRememberedAcrossTheLog(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	b := seatB.String()
	approach := altWinCard("approach", b, "Sorcery", protocol.WinConditionView{Kind: "second_cast"})
	build := func(seq uint64) *state {
		v := protocol.GameView{ID: "g", Turn: protocol.TurnView{Seq: 9, Number: 9, Step: "precombat_main"}}
		v.Seats = []protocol.PlayerView{{ID: seatA.String(), Seat: 0, Life: 40}, {ID: b, Seat: 1, Life: 40}}
		v.Stack = protocol.ZoneView{Kind: "stack", Cards: []protocol.CardView{approach}}
		v.StackItems = []protocol.StackItemView{{ID: "approach", Kind: "spell", Controller: b, SourceCardID: "approach"}}
		v.Log = []protocol.LogEvent{{Seq: seq, Kind: protocol.LogCast, Seat: 1, CardID: "approach"}}
		return p.newState(aiseat.Input{View: v, Seat: seatA})
	}
	cfg := p.cfg
	if g := build(10).altWinGradeOf(cfg, &approach, b, true); g != altWinFar {
		t.Errorf("first cast: grade %d, want far", g)
	}
	if g := build(10).altWinGradeOf(cfg, &approach, b, true); g != altWinFar {
		t.Errorf("the same log entry read twice: grade %d, want far", g)
	}
	if g := build(500).altWinGradeOf(cfg, &approach, b, true); g != altWinMet {
		t.Errorf("second cast: grade %d, want met", g)
	}
}
