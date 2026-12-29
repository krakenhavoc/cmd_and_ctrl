package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_stops_kill_any_life_test.go pins Config.SweepStopsKillAnyLife
// (#9910, bot287): seed 28700202, round 12, cut down. At 14 life, with
// two ground 4/4s, the bot faces an indestructible 10/10 flier and a 6/6
// flier: 16 in the air. Wrath of God leaves the 10/10, which can't kill
// it. Above Weights.DangerLife (10) #8077's bonus never came, so the
// commander was cast and the swing killed the bot that round.

func anyLifeInput(t *testing.T, life int, foes ...protocol.CardView) aiseat.Input {
	t.Helper()
	mine := []protocol.CardView{
		creature(cardID(20), 0, "Angrath's Marauders", 4, 4),
		creature(cardID(21), 0, "Graywater's Fixer", 4, 4),
	}
	in := stopsKillInput(t, life, mine, foes...)
	// After combat, as in the window: the 4/4s have attacked, so the wipe
	// doesn't wait for them (swing_before_sweep.go).
	in.View.Turn.Step = "postcombat_main"
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.Controller == mine[0].Controller && c.Power > 0 {
			c.Tapped = true
		}
	}
	return in
}

func anyLifePick(t *testing.T, on bool, in aiseat.Input) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.SweepStopsKillAnyLife = on
	d := decide(t, heuristic.NewWithConfig(cfg), in)
	t.Logf("on=%v: %s", on, d.Reason)
	return chose(t, in, d)
}

func TestAWipeThatStopsALethalSwingIsCastAboveDangerLife(t *testing.T) {
	big := creature(cardID(10), 1, "Valgavoth", 10, 10, keywords("flying", "indestructible"), commander())
	rakdos := creature(cardID(11), 1, "Rakdos", 6, 6, keywords("flying", "trample"))
	in := anyLifeInput(t, 14, big, rakdos)
	if got := anyLifePick(t, true, in); got != "Wrath of God" {
		t.Errorf("at 14 life before 16 flying power: cast %q, want the wipe", got)
	}
	if got := anyLifePick(t, false, in); got == "Wrath of God" {
		t.Errorf("switch off cast the wipe; the test no longer shows the difference")
	}
	if heuristic.BaselineConfig().SweepStopsKillAnyLife {
		t.Fatal("BaselineConfig must leave SweepStopsKillAnyLife off")
	}
}

// A swing short of the bot's life, or one the wipe doesn't stop, changes
// nothing.
func TestAWipeAboveDangerLifeGetsNothingWhenTheSwingIsNotLethal(t *testing.T) {
	big := creature(cardID(10), 1, "Valgavoth", 10, 10, keywords("flying", "indestructible"), commander())
	// 13 in the air at 14 life: not lethal.
	in := anyLifeInput(t, 14, big, creature(cardID(11), 1, "Drake", 3, 3, keywords("flying")))
	if on, off := anyLifePick(t, true, in), anyLifePick(t, false, in); on != off {
		t.Errorf("13 power at 14 life: the switch changed the cast from %q to %q", off, on)
	}
	// Two indestructible fliers: the wipe leaves 16, still lethal.
	god := creature(cardID(11), 1, "God", 6, 6, keywords("flying", "indestructible"))
	in = anyLifeInput(t, 14, big, god)
	if on, off := anyLifePick(t, true, in), anyLifePick(t, false, in); on != off {
		t.Errorf("a swing the wipe doesn't stop: the switch changed the cast from %q to %q", off, on)
	}
}
