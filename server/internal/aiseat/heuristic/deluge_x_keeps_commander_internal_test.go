package heuristic

import (
	"strings"
	"testing"
)

// TestDelugeXKeepsTheBiggerOwnBoard is #10084's window (bot322, seed
// 3223000 round 6): the bot holds Toxic Deluge at 22 life with Valgavoth,
// Harrower of Souls (a 4/4 with six +1/+1 counters, so 10/10),
// Metamorphosis Fanatic 4/4, Harsh Mentor and Kederekt Parasite. The
// opponents' biggest creature is Hydra Omnivore, 8/8.
//
// The issue read X=8 as killing Valgavoth. It does not: -8/-8 leaves a 2/2
// until end of turn, and in the replay Valgavoth attacked undefended later
// that round. So X=8 trades the Fanatic (7.40) for the Hydra (10.37) and
// Winter (4.20), and leaves only the bot's commander on the battlefield.
// That is the right cast. X=10 is the one that kills Valgavoth, and it is
// priced below X=3 and below X=8.
func TestDelugeXKeepsTheBiggerOwnBoard(t *testing.T) {
	in := loadWindow(t, "10084-deluge-x8")
	if got, want := decideLabel(t, DefaultConfig(), in), "Cast Toxic Deluge for X=8"; got != want {
		t.Errorf("chose %q, want %q", got, want)
	}
	p := NewWithConfig(DefaultConfig())
	st := p.newState(in)
	val := map[string]float64{}
	for _, m := range in.Moves {
		if strings.HasPrefix(m.Label, "Cast Toxic Deluge for X=") {
			v, _ := p.valueOf(st, m)
			val[strings.TrimPrefix(m.Label, "Cast Toxic Deluge for X=")] = v
		}
	}
	for _, x := range []string{"3", "8", "10"} {
		if _, ok := val[x]; !ok {
			t.Fatalf("no Toxic Deluge for X=%s in the window", x)
		}
	}
	if !(val["10"] < val["3"] && val["10"] < val["8"]) {
		t.Errorf("X=10 takes Valgavoth and should price lowest: X=3 %.2f, X=8 %.2f, X=10 %.2f", val["3"], val["8"], val["10"])
	}
	// X=8 leaves Valgavoth on the battlefield.
	var valgavoth bool
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name == "Valgavoth, Harrower of Souls" {
			valgavoth = true
			if c.Toughness <= 8 {
				t.Errorf("Valgavoth is %d/%d, want toughness over 8", c.Power, c.Toughness)
			}
		}
	}
	if !valgavoth {
		t.Fatal("Valgavoth is not on the battlefield in the window")
	}
}
