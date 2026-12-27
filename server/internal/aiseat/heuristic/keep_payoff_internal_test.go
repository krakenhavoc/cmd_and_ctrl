package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// keep_payoff_internal_test.go is #9118 (judged112), Config.KeepDeathPayoff
// (keep_payoff.go): Carrion Feeder no longer eats Blood Artist for its
// counter.

const feederEatsArtist = "Carrion Feeder: Sacrifice a creature: put a +1/+1 counter on this creature (sacrificing Blood Artist)"

func noKeepDeathPayoff() Config {
	c := DefaultConfig()
	c.KeepDeathPayoff = false
	return c
}

// Seed 11200102 round 5: Teysa Karlov, Blood Artist and three 1/1 flying
// Spirits beside a fresh Carrion Feeder. Seed 11200105 round 4: Teysa and
// Blood Artist are the Feeder's only other creatures.
func TestFeederKeepsBloodArtist(t *testing.T) {
	for _, path := range []string{
		"testdata/judged112-feeder-artist-spirits.json.gz",
		"testdata/judged112-feeder-artist-teysa.json.gz",
	} {
		in := loadTestdataInput(t, path)
		if got := decideLabel(t, noKeepDeathPayoff(), in); got != feederEatsArtist {
			t.Fatalf("%s, switch off: chose %q, want the logged %q", path, got, feederEatsArtist)
		}
		got := decideLabel(t, DefaultConfig(), in)
		if strings.Contains(got, "(sacrificing Blood Artist)") || strings.Contains(got, "(sacrificing Teysa Karlov)") {
			t.Errorf("%s: chose %q, want the payoff and Teysa kept", path, got)
		}
	}
}

// The charge: 0.60 a row, twice for Teysa, per creature that stays up to
// outletFodderCap. Nothing without an outlet that stays, for a
// creature with no payoff row, or with the switch off.
func TestKeptPayoffCost(t *testing.T) {
	in := loadTestdataInput(t, "testdata/judged112-feeder-artist-spirits.json.gz")
	p := New()
	st := p.newState(in)
	var artist, spirit, feeder, teysa *protocol.CardView
	for _, c := range st.bf {
		if c.Controller != st.me {
			continue
		}
		switch c.Name {
		case "Blood Artist":
			artist = c
		case "Spirit":
			spirit = c
		case "Carrion Feeder":
			feeder = c
		case "Teysa Karlov":
			teysa = c
		}
	}
	if artist == nil || spirit == nil || feeder == nil || teysa == nil {
		t.Fatal("the window lacks a card the test reads")
	}
	ids := []string{artist.InstanceID}
	if got, want := p.keptPayoffCost(st, artist, ids), p.cfg.DeathPayoff*2*outletFodderCap; got != want {
		t.Errorf("Blood Artist beside Teysa costs %.2f more, want %.2f", got, want)
	}
	if got, want := p.keptPayoffCost(st, artist, []string{artist.InstanceID, teysa.InstanceID}), p.cfg.DeathPayoff*outletFodderCap; got != want {
		t.Errorf("Blood Artist with Teysa costs %.2f more, want %.2f", got, want)
	}
	if got := p.keptPayoffCost(st, spirit, []string{spirit.InstanceID}); got != 0 {
		t.Errorf("a Spirit costs %.2f more, want 0", got)
	}
	if got := p.keptPayoffCost(st, artist, []string{artist.InstanceID, feeder.InstanceID}); got != 0 {
		t.Errorf("with the outlet gone too, Blood Artist costs %.2f more, want 0", got)
	}
	if got := NewWithConfig(noKeepDeathPayoff()).keptPayoffCost(st, artist, ids); got != 0 {
		t.Errorf("switch off: %.2f, want 0", got)
	}
}

func TestKeepDeathPayoffDefaults(t *testing.T) {
	if BaselineConfig().KeepDeathPayoff {
		t.Error("BaselineConfig has KeepDeathPayoff on")
	}
	if !DefaultConfig().KeepDeathPayoff {
		t.Error("DefaultConfig has KeepDeathPayoff off")
	}
}
