package heuristic

import "testing"

// half_life_plain_fog_internal_test.go pins #8145's
// Config.HalfLifePlainFogs (half_life_fog.go's plainFog) on data88's seed
// 8888100, round 9: seat 1's attack takes 18 of the bot's 26 life with
// Riot Control's mana open. With the switch the plain fog gets #6770's
// half-life price and is cast; off, it was +0.90 and the bot passed.
func TestAPlainFogIsCastAgainstHalfTheBotsLife(t *testing.T) {
	const fog = "Cast Riot Control"
	in := loadStrengthPosition(t, "judged-42963dc4-1498-s0")
	if got := spareRockChose(t, in, DefaultConfig()); got != fog {
		t.Errorf("chose %q, want %q against 18 of 26 life", got, fog)
	}
	off := DefaultConfig()
	off.HalfLifePlainFogs = false
	if got := spareRockChose(t, in, off); got != "Pass priority" {
		t.Errorf("switch off: chose %q, want the old pass", got)
	}
}

// The guard: the same attack against 60 life is under half of it, so the
// fog is still kept.
func TestAPlainFogIsKeptUnderHalfTheBotsLife(t *testing.T) {
	in := loadStrengthPosition(t, "judged-42963dc4-1498-s0")
	for i := range in.View.Seats {
		if in.View.Seats[i].ID == in.Seat.String() {
			in.View.Seats[i].Life = 60
		}
	}
	if got := spareRockChose(t, in, DefaultConfig()); got != "Pass priority" {
		t.Errorf("at 60 life against 18: chose %q, want the fog kept", got)
	}
}
