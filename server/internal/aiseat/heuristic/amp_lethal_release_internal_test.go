package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// amp_lethal_release_internal_test.go pins #10135 (Config.AmpLethalRelease)
// on judged138's window judged-4cc4ef7d-2028-s3: the bot on 16, 10 combat
// damage coming, and a third seat's Gisela doubling it to 20.

const pongifyGisela = "Cast Pongify targeting Gisela, Blade of Goldnight"

func ampReleaseLabel(t *testing.T, cfg Config, in aiseat.Input) string {
	t.Helper()
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label
}

// withMyLife is in with the deciding seat's life set to life.
func withMyLife(in aiseat.Input, life int) aiseat.Input {
	seats := append(in.View.Seats[:0:0], in.View.Seats...)
	for i := range seats {
		if seats[i].ID == in.Seat.String() {
			seats[i].Life = life
		}
	}
	in.View.Seats = seats
	return in
}

func TestHeldRemovalGoesAtTheAmplifierThatMakesTheSwingLethal(t *testing.T) {
	in := loadStrengthWindow(t, "judged-4cc4ef7d-2028-s3")
	if got := ampReleaseLabel(t, DefaultConfig(), in); got != pongifyGisela {
		t.Errorf("on 16 against 10 doubled to 20: chose %q, want %q", got, pongifyGisela)
	}
	off := DefaultConfig()
	off.AmpLethalRelease = false
	if got := ampReleaseLabel(t, off, in); got != "Pass priority" {
		t.Errorf("switch off: chose %q, want the hold that was the miss", got)
	}
	if BaselineConfig().AmpLethalRelease {
		t.Error("BaselineConfig must hold such removal as before")
	}
}

// On 21 the doubled 20 doesn't kill, and the removal is held as before.
func TestAmplifierRemovalIsHeldWhenTheSwingIsNotLethal(t *testing.T) {
	in := withMyLife(loadStrengthWindow(t, "judged-4cc4ef7d-2028-s3"), 21)
	if got := ampReleaseLabel(t, DefaultConfig(), in); got != "Pass priority" {
		t.Errorf("on 21 against 20: chose %q, want the hold", got)
	}
}

// On 10 the undoubled 10 kills too: removing Gisela saves nothing, and
// the amplifier rule doesn't let the removal go.
func TestAmplifierRemovalIsNotReleasedWhenTheSwingKillsWithoutIt(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	in := withMyLife(loadStrengthWindow(t, "judged-4cc4ef7d-2028-s3"), 10)
	st := p.newState(in)
	for _, m := range in.Moves {
		if m.Label == pongifyGisela && p.releasesLethalAmp(st, m) {
			t.Errorf("on 10, 10 damage without Gisela still kills: %q was released", m.Label)
		}
	}
	in16 := loadStrengthWindow(t, "judged-4cc4ef7d-2028-s3")
	st16 := p.newState(in16)
	released := false
	for _, m := range in16.Moves {
		if m.Label == pongifyGisela {
			released = p.releasesLethalAmp(st16, m)
		}
	}
	if !released {
		t.Error("on 16 the Pongify at Gisela must be released")
	}
	if got, want := st16.ampedCombatDamage(nil), 20; got != want {
		t.Errorf("damage coming with Gisela: %d, want %d", got, want)
	}
}
