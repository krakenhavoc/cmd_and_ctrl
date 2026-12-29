package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spare_land_tutor_internal_test.go pins #9965 (bot301, seed 30100006,
// replayed on develop 5e18f9b42 as `--seed 30100004 --games 3`, game 3):
// the round-10 cleanup discard, frozen from the decision log.

func spareTutorCfg(on bool) Config {
	cfg := DefaultConfig()
	cfg.SpareRampSeesLandTutors = on
	return cfg
}

func handKeep(t *testing.T, in aiseat.Input, cfg Config, name string) float64 {
	t.Helper()
	st := NewWithConfig(cfg).newState(in)
	for _, h := range st.seatHand() {
		if h.Name == name {
			return st.handKeepValue(cfg, &h)
		}
	}
	t.Fatalf("%s not in hand", name)
	return 0
}

// Round 10, Hakbal at 11 mana sources: Cultivate fetches a land to the
// battlefield and one to hand, both past the need, so it is spare ramp.
// It kept 3.00, its mana value, above Amulet of Vigor and Fertilid.
//
// Eldrazi Confluence ({2}{C}{C}) still goes: no source on the
// battlefield makes {C}, and Arch of Orazca in hand makes one of the two,
// so it is short with Arch and further without. The guard: a spell that
// only fetches lands is capped as before, and the cap still waits for
// RampWantCap.
func TestCultivatePastTheNeedIsSpareRamp9965(t *testing.T) {
	in := loadTestdataInput(t, "testdata/bot301-9965-confluence-over-cultivate.json.gz")
	on, off := handKeep(t, in, spareTutorCfg(true), "Cultivate"), handKeep(t, in, spareTutorCfg(false), "Cultivate")
	amulet := handKeep(t, in, spareTutorCfg(true), "Amulet of Vigor")
	if on >= amulet || off <= amulet {
		t.Errorf("Cultivate keeps %.2f with the switches, %.2f without, Amulet of Vigor %.2f; want below the Amulet, and above it off", on, off, amulet)
	}
}

// Guard: below RampWantCap Cultivate keeps its mana value.
func TestCultivateBelowTheCapKeepsItsPrice9965(t *testing.T) {
	in := loadTestdataInput(t, "testdata/bot301-9965-confluence-over-cultivate.json.gz")
	cfg := spareTutorCfg(true)
	cfg.RampWantCap = 20
	on := handKeep(t, in, cfg, "Cultivate")
	cfg.SpareRampSeesLandTutors = false
	if off := handKeep(t, in, cfg, "Cultivate"); on != off {
		t.Errorf("Cultivate keeps %.2f with the switch, %.2f without, below RampWantCap; want the same", on, off)
	}
}

func TestLandTutorRampReadsOnlyALandSearch(t *testing.T) {
	cultivate := &protocol.PurposeView{SearchesLibrary: true, Lands: 1, TutorsLandToHand: 1, Tutors: 1, Answers: &[]string{"value"}}
	if n, ok := landTutorRamp(cultivate); !ok || n != 2 {
		t.Errorf("Cultivate: %d, %v; want 2 lands", n, ok)
	}
	for name, ps := range map[string]*protocol.PurposeView{
		"a tutor for any card too":   {Lands: 1, TutorsLandToHand: 1, Tutors: 2},
		"a draw too":                 {Lands: 1, TutorsLandToHand: 1, Tutors: 1, Draws: 1},
		"no land to the battlefield": {TutorsLandToHand: 1, Tutors: 1},
		"nothing":                    nil,
	} {
		if _, ok := landTutorRamp(ps); ok {
			t.Errorf("%s: read as spare ramp", name)
		}
	}
}
