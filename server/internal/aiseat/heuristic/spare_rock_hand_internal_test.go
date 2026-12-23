package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

const (
	mindStoneDraw = "Mind Stone: {1}, {T}, Sacrifice Mind Stone: Draw a card."
	sphereDraw    = "Commander's Sphere: Sacrifice this artifact: Draw a card."
)

func spareRockChose(t *testing.T, in aiseat.Input, cfg Config) string {
	t.Helper()
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label
}

// keepHand leaves only the named cards in the bot's hand.
func keepHand(in *aiseat.Input, names ...string) {
	for i := range in.View.Seats {
		if in.View.Seats[i].ID != in.Seat.String() {
			continue
		}
		var hand []protocol.CardView
		for _, c := range in.View.Seats[i].Hand.Cards {
			for _, n := range names {
				if c.Name == n {
					hand = append(hand, c)
					break
				}
			}
		}
		in.View.Seats[i].Hand.Cards = hand
	}
}

func rockSpare(t *testing.T, in aiseat.Input, cfg Config, rock string) bool {
	t.Helper()
	p := NewWithConfig(cfg)
	st := p.newState(in)
	for _, c := range st.bf {
		if c.Controller == st.me && c.Name == rock {
			return p.spareManaSource(st, c, []string{c.InstanceID})
		}
	}
	t.Fatalf("%s is not on the bot's battlefield", rock)
	return false
}

// TestARockTheHandStillWantsIsKept pins #7276's judged27 windows: each
// cashed a mana rock in for a card while the hand still wanted its mana.
// With Config.SpareRockHandNeed on the rock is kept; off, it is drawn
// with as before. Two of the six still draw: judged-0625629c-1357-s3
// (seven other sources cover the hand's two dearest, 4 + 3, exactly)
// and judged-746f15a1-2729-s2 (twelve lands; the miss is the instants'
// mana held this turn, not the hand's want).
func TestARockTheHandStillWantsIsKept(t *testing.T) {
	for _, tc := range []struct {
		id, draw, why string
	}{
		// Five lands, Mind Stone; Aetherborn Marauder, Discreet Retreat,
		// Pitiless Plunderer (4 each) and Predators' Hour (2).
		{"judged-770c1b56-723-s0", mindStoneDraw, "three four-drops want six sources"},
		// Five lands and Thought Vessel; Izoni (6) and Guardian Project (4).
		{"judged-27e4ee25-938-s2", sphereDraw, "Izoni and a four-drop want ten"},
		// Talisman of Indulgence (and Glittering Stockpile, a rock too)
		// castable in this window.
		{"judged-d381aa57-1064-s1", sphereDraw, "a castable Talisman comes first"},
		// Thought Vessel castable in this window.
		{"judged-48e4bed4-1210-s3", mindStoneDraw, "a castable Thought Vessel comes first"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			in := loadStrengthPosition(t, tc.id)
			if got := spareRockChose(t, in, DefaultConfig()); got == tc.draw {
				t.Errorf("chose %q: %s", got, tc.why)
			}
			off := DefaultConfig()
			off.SpareRockHandNeed = false
			if got := spareRockChose(t, in, off); got != tc.draw {
				t.Errorf("switch off: chose %q, want the old draw %q", got, tc.draw)
			}
		})
	}
}

// TestARockIsSpareOnceTheHandIsCovered is the guard: the same boards
// with the hand cut to what the other sources cover read the rock as
// spare again.
func TestARockIsSpareOnceTheHandIsCovered(t *testing.T) {
	on := DefaultConfig()
	// Five lands cover one four-drop and the two-drop (4 + 2 = 6 > 5),
	// so keep the four-drop alone: SpareManaKeep is 5.
	in := loadStrengthPosition(t, "judged-770c1b56-723-s0")
	if rockSpare(t, in, on, "Mind Stone") {
		t.Errorf("770c1b56: Mind Stone spare with three four-drops in hand")
	}
	keepHand(&in, "Pitiless Plunderer")
	if !rockSpare(t, in, on, "Mind Stone") {
		t.Errorf("770c1b56: Mind Stone not spare with one four-drop beside five lands")
	}
	// Five lands and Sol Ring (7) cover Back in Town (3); with the
	// Talisman and Glittering Stockpile (both rocks) gone the Sphere is
	// spare.
	in = loadStrengthPosition(t, "judged-d381aa57-1064-s1")
	if rockSpare(t, in, on, "Commander's Sphere") {
		t.Errorf("d381aa57: Sphere spare with Talisman castable")
	}
	keepHand(&in, "Back in Town")
	if !rockSpare(t, in, on, "Commander's Sphere") {
		t.Errorf("d381aa57: Sphere not spare with seven sources and a three-drop")
	}
}

// TestALesserRockInHandHoldsNoDraw pins #7412 (strength9): on the
// precon M3C table (seed 560004, second seating, turn 8) the bot held
// Dreamstone Hedron's "draw three cards" ({C}{C}{C}) for a castable
// Commander's Sphere ({C}) beside nine other sources, and never cast the
// Sphere. With Config.HandRockMatchesMana on, a rock that makes less mana
// does not hold the draw; one that makes as much still comes first
// (#7276's judged-d381aa57-1064-s1 and judged-48e4bed4-1210-s3 above).
func TestALesserRockInHandHoldsNoDraw(t *testing.T) {
	const hedronDraw = "Dreamstone Hedron: {3}, {T}, Sacrifice this artifact: Draw three cards."
	in := loadStrengthPosition(t, "spare-rock-3bc6b83a-1342-s3")
	if got := spareRockChose(t, in, DefaultConfig()); got != hedronDraw {
		t.Errorf("chose %q, want the Hedron's draw", got)
	}
	if !rockSpare(t, in, DefaultConfig(), "Dreamstone Hedron") {
		t.Errorf("Hedron not spare beside nine sources and a one-mana Sphere in hand")
	}
	off := DefaultConfig()
	off.HandRockMatchesMana = false
	if rockSpare(t, in, off, "Dreamstone Hedron") {
		t.Errorf("switch off: Hedron spare, want it held for the castable Sphere as before")
	}
}
