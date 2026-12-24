package heuristic

import "testing"

// A sink below a kill's price is still taken last (#4559); only one priced
// at LethalBonus or more is weighed against the casts (#7848).
func TestKillSinkReadsOnlyAKillPrice(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	for _, c := range []struct {
		v    float64
		want bool
	}{
		{0.5, false},
		{p.cfg.LethalBonus - 0.01, false},
		{p.cfg.LethalBonus, true},
		{50, true},
	} {
		if got := p.killSink(c.v); got != c.want {
			t.Errorf("killSink(%.2f) = %t, want %t", c.v, got, c.want)
		}
	}
	cfg := DefaultConfig()
	cfg.KillSinkFirst = false
	if NewWithConfig(cfg).killSink(50) {
		t.Error("with KillSinkFirst off a +50 sink is still read as a kill")
	}
}
