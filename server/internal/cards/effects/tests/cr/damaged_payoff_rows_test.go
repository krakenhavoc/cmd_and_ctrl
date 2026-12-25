package testscr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// damaged_payoff_rows_test.go is #7099's catalog half: which "whenever
// this creature is dealt damage" rows pay their controller, and which
// one-sided bites declare their biter.

func specNamed(t *testing.T, name string) effects.Spec {
	t.Helper()
	for _, s := range effects.All() {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("%s is not registered", name)
	return effects.Spec{}
}

func TestDamagedPayoffRows(t *testing.T) {
	for name, want := range map[string]bool{
		"Boros Reckoner":         true,
		"Ripjaw Raptor":          true,
		"Mogg Maniac":            true,
		"Smaug the Impenetrable": true,
		"Jackal Pup":             false, // the damage is its controller's
		"Coalhauler Swine":       false, // each player's
		"Phyrexian Negator":      false, // its controller sacrifices
		"Wall of Souls":          false, // combat damage only
	} {
		got := false
		for _, tr := range specNamed(t, name).Triggered {
			got = got || tr.DamagedPayoff
		}
		if got != want {
			t.Errorf("%s: DamagedPayoff is %v, want %v", name, got, want)
		}
	}
}

func TestPlainBitesDeclareTheirBiter(t *testing.T) {
	for _, name := range []string{
		"Aggressive Instinct", "Bite Down", "Contest of Claws", "Cosmic Hunger", "Devouring Tendrils", "Fall of the Hammer",
		"Flying Kick", "Horrific Assault", "Piercing Exhale", "Quarrel", "Rabid Bite", "Rocky Rebuke",
		"Run Over", "Stump Stomp", "Tail Slash", "Tenderize", "Wing Puncture",
	} {
		p := specNamed(t, name).Purpose
		if p.Targets == nil || !(*p.Targets)[0].Bites {
			t.Errorf("%s does not declare its biter", name)
		}
	}
}

// #8308: a bite whose biter gets a +1/+1 counter first declares the
// counter, on the card or on its mode.
func TestCounterThenBitesDeclareTheirCounter(t *testing.T) {
	for _, name := range []string{"Felling Blow", "Domri's Ambush"} {
		p := specNamed(t, name).Purpose
		if p.Targets == nil || !(*p.Targets)[0].Bites || (*p.Targets)[0].BiterCounters != 1 {
			t.Errorf("%s declares %+v, want a biter with 1 counter", name, p.Targets)
		}
	}
	charm := specNamed(t, "Archdruid's Charm")
	if charm.Modes == nil || len(charm.Modes.Options) != 3 {
		t.Fatalf("Archdruid's Charm has modes %+v", charm.Modes)
	}
	p := charm.Modes.Options[1].Purpose
	if p.Targets == nil || !(*p.Targets)[0].Bites || (*p.Targets)[0].BiterCounters != 1 {
		t.Errorf("Archdruid's Charm's second bullet declares %+v, want a biter with 1 counter", p.Targets)
	}
	for i, o := range charm.Modes.Options {
		if i != 1 && o.Purpose.Targets != nil {
			t.Errorf("Archdruid's Charm's bullet %d declares targets %+v", i, o.Purpose.Targets)
		}
	}
}
