package heuristic

import (
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// known_top_draw_internal_test.go pins Config.OneDrawReadsKnownTop (#9263,
// ADR 0247 amendment 6): an opponent's next draw, read when its view marks
// its library top LibraryTop (CR 401.5), and never from any other library
// card.

// knownTopCfg is DefaultConfig with the switch on.
func knownTopCfg() Config {
	c := DefaultConfig()
	c.OneDrawReadsKnownTop = true
	return c
}

// markedTop is c as the view sends an opponent's revealed library top.
func markedTop(c protocol.CardView) []protocol.CardView {
	c.KnownByYou = true
	c.LibraryTop = true
	return []protocol.CardView{c}
}

// filler is a known card that adds nothing to a swing and is no loop half.
func filler(owner string) protocol.CardView {
	return protocol.CardView{InstanceID: uuid.NewString(), Name: "Island", Owner: owner, Controller: owner,
		TypeLine: "Basic Land — Island", KnownByYou: true}
}

func TestOneDrawLethalReadsARevealedTop(t *testing.T) {
	// The bot at 10, no blockers; seat B (a white commander, so a low
	// base rate) swings 4 + 3 = 7, 3 short.
	beast := odlCreature("beast", seatB, 4, 4)
	bear := odlCreature("bear", seatB, 3, 3)
	b := seatB.String()
	seat := func(lib []protocol.CardView) odlSeat {
		return odlSeat{hand: odlUnseen(5), handCount: 5, library: lib, libCount: 60, commander: odlCommander(seatB, "W")}
	}
	base := 1 - math.Pow(1-oneDrawReachOther, 6)

	off := NewWithConfig(DefaultConfig())
	if got, _ := odlBoard(t, off, 10, seat(markedTop(odlBolt("top", true))), beast, bear).oneDrawLethalChance(b, 3, 2); math.Abs(got-base) > 1e-9 {
		t.Errorf("switch off, a Bolt on top: chance %.4f, want the base rate %.4f", got, base)
	}

	on := NewWithConfig(knownTopCfg())
	st := odlBoard(t, on, 10, seat(markedTop(odlBolt("top", true))), beast, bear)
	if got, reach := st.oneDrawLethalChance(b, 3, 2); got != counterKnownShare || reach != 3 {
		t.Errorf("switch on, a Bolt on top: chance %.4f reach %d, want %.4f and 3", got, reach, counterKnownShare)
	}
	cfg := knownTopCfg()
	if got := st.oneDrawLethalFloor(cfg, st.bf["beast"]); got < cfg.LethalClockFloor {
		t.Errorf("the 4/4 over a revealed Bolt: floor %.2f, want at least %.2f", got, cfg.LethalClockFloor)
	}

	// A land on top: the next draw finds nothing, so only the five
	// unseen hand cards can.
	want := 1 - math.Pow(1-oneDrawReachOther, 5)
	if got, _ := odlBoard(t, on, 10, seat(markedTop(filler(b))), beast, bear).oneDrawLethalChance(b, 3, 2); math.Abs(got-want) > 1e-9 {
		t.Errorf("switch on, a land on top: chance %.4f, want %.4f", got, want)
	}

	// Fair play: an unmarked library card, even one marked known, is not
	// the seat's next draw as far as the bot may tell.
	bolt := odlBolt("top", true)
	for _, lib := range [][]protocol.CardView{{bolt}, {hiddenCard(bolt)}, append(odlUnseen(3), bolt)} {
		if got, _ := odlBoard(t, on, 10, seat(lib), beast, bear).oneDrawLethalChance(b, 3, 2); math.Abs(got-base) > 1e-9 {
			t.Errorf("an unmarked library card moved the chance: %.4f, want %.4f", got, base)
		}
	}
	// And a marked card that is not the zone's last (no real view sends
	// one) is not its top.
	lib := append(markedTop(odlBolt("top", true)), odlUnseen(1)...)
	if got, _ := odlBoard(t, on, 10, seat(lib), beast, bear).oneDrawLethalChance(b, 3, 2); math.Abs(got-base) > 1e-9 {
		t.Errorf("a marked card under the top moved the chance: %.4f, want %.4f", got, base)
	}
}

func TestOneDrawPumpReadsARevealedTop(t *testing.T) {
	b := seatB.String()
	seat := func(lib []protocol.CardView) odlSeat {
		return odlSeat{hand: odlUnseen(5), handCount: 5, library: lib, libCount: 60, commander: odlCommander(seatB, "W")}
	}
	on := NewWithConfig(knownTopCfg())
	if got, reach := odtBoard(t, on, nil, 0, seat(markedTop(odtGrowth("top", true)))).oneDrawPumpChance(b, 3); got != counterKnownShare || reach != 3 {
		t.Errorf("a Giant Growth on top: chance %.4f reach %d, want %.4f and 3", got, reach, counterKnownShare)
	}
	want := 1 - math.Pow(1-oneDrawPumpOther, 5)
	if got, _ := odtBoard(t, on, nil, 0, seat(markedTop(filler(b)))).oneDrawPumpChance(b, 3); math.Abs(got-want) > 1e-9 {
		t.Errorf("a land on top: chance %.4f, want %.4f", got, want)
	}
	off := NewWithConfig(DefaultConfig())
	base := 1 - math.Pow(1-oneDrawPumpOther, 6)
	if got, _ := odtBoard(t, off, nil, 0, seat(markedTop(odtGrowth("top", true)))).oneDrawPumpChance(b, 3); math.Abs(got-base) > 1e-9 {
		t.Errorf("switch off: chance %.4f, want the base rate %.4f", got, base)
	}
}

func TestOneDrawLoopReadsARevealedTop(t *testing.T) {
	b := seatB.String()
	bond := loopEnchantment("bond", b, bondRow)
	blood := loopEnchantment("top", b, bloodRow)
	cfg := knownTopCfg()
	on := NewWithConfig(cfg)

	st := oneDrawBoard(t, on, loopSeat{hand: blankHand(5), handCount: 5, library: markedTop(blood), libCount: 60}, bond)
	if got := st.oneDrawLoopChance(b, false); got != counterKnownShare {
		t.Errorf("an Exquisite Blood on top: chance %.4f, want %.4f", got, counterKnownShare)
	}
	if got := st.threatRemovalValue(cfg, st.bf["bond"], 1); got < cfg.LethalClockFloor {
		t.Errorf("a lone Bond over a revealed Blood priced %.2f, want at least %.2f", got, cfg.LethalClockFloor)
	}

	want := oneDrawLoopDeckShare * 5.0 / 64.0
	if got := oneDrawBoard(t, on, loopSeat{hand: blankHand(5), handCount: 5, library: markedTop(filler(b)), libCount: 60}, bond).oneDrawLoopChance(b, false); math.Abs(got-want) > 1e-9 {
		t.Errorf("a land on top: chance %.4f, want %.4f", got, want)
	}

	// Switch off, and fair play with it on: the unmarked or hidden Blood
	// reads as nothing seen.
	base := oneDrawLoopDeckShare * 6.0 / 65.0
	unmarked := blood
	unmarked.KnownByYou = true
	for name, tc := range map[string]struct {
		p   *Policy
		lib []protocol.CardView
	}{
		"switch off":    {NewWithConfig(DefaultConfig()), markedTop(blood)},
		"unmarked":      {on, []protocol.CardView{unmarked}},
		"hidden":        {on, []protocol.CardView{hiddenCard(blood)}},
		"under the top": {on, append(markedTop(blood), blankHand(1)...)},
	} {
		if got := oneDrawBoard(t, tc.p, loopSeat{hand: blankHand(5), handCount: 5, library: tc.lib, libCount: 60}, bond).oneDrawLoopChance(b, false); math.Abs(got-base) > 1e-9 {
			t.Errorf("%s: chance %.4f, want %.4f", name, got, base)
		}
	}
}
