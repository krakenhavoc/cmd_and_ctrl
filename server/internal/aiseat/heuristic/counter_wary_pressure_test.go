package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_wary_pressure_test.go pins Config.CounterWaryWipeUnderPressure
// (#9870, bot287): seed 28700302, rounds 7 and 8, cut down. The bot holds a wipe
// into a blue seat's open Islands. Against a small board the wipe still
// waits for the counter to pass; against a board that swings for the
// bot's life it is cast now.

// pressureWipeWindow is the bot's main phase at `life`, Day of Judgment
// in hand with four Plains up. Seat 1 is blue, with three Islands open,
// six cards and two counters seen. Seat 2 has `bodies` creatures of
// power `power`.
func pressureWipeWindow(t *testing.T, life, bodies, power int, on bool) string {
	t.Helper()
	wipe := sorcery(cardID(1), 0, "Day of Judgment", "{2}{W}{W}", nil)
	wipe.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}
	var bf []protocol.CardView
	for i := range 4 {
		bf = append(bf, manaLand(cardID(20+i), 0, "Plains", "Basic Land — Plains", "{W}"))
	}
	for i := range 3 {
		bf = append(bf, manaLand(cardID(30+i), 1, "Island", "Basic Land — Island", "{U}"))
	}
	for i := range bodies {
		bf = append(bf, creature(cardID(40+i), 2, "Vampire", power, power))
	}
	opp := newSeat(1, withHandCount(6))
	oppCmdr := creature(cardID(998), 1, "Opposing Commander", 3, 3, commander())
	oppCmdr.Colors = []string{"W", "U"}
	opp.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{oppCmdr}}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(wipe), withLife(life)), opp, newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(bf...), withTurn(8, 0, "precombat_main"),
		withLog(protocol.LogEvent{Seq: 10, Kind: protocol.LogCounter, Seat: 1}, protocol.LogEvent{Seq: 11, Kind: protocol.LogCounter, Seat: 1}))
	in := input(0, v, passMove(0), castMove(t, 0, wipe.InstanceID, "Cast Day of Judgment"))
	cfg := heuristic.DefaultConfig()
	cfg.CounterWaryWipeUnderPressure = on
	cfg.CounterRiskSpent = false // the held chance is the risk here (#9957)
	if !on {
		// #10016's CounterWaryReadsLethal also stands the wait down when
		// the board swings for the bot's life, so the off arm needs both.
		cfg.CounterWaryReadsLethal = false
	}
	d := decide(t, heuristic.NewWithConfig(cfg), in)
	got := chose(t, in, d)
	t.Logf("life %d, %d×%d/%d, switch %v: %q (%s)", life, bodies, power, power, on, got, d.Reason)
	return got
}

// Six 4/4s at 20 life: the board swings for more than the bot's life, so
// the wipe goes now, counter or not. Off, it waited a turn.
func TestAWipeUnderPressureDoesNotWaitForACounter(t *testing.T) {
	if got := pressureWipeWindow(t, 20, 6, 4, true); got != "Cast Day of Judgment" {
		t.Errorf("24 power at 20 life: chose %q, want the wipe", got)
	}
	if got := pressureWipeWindow(t, 20, 6, 4, false); got == "Cast Day of Judgment" {
		t.Errorf("switch off cast the wipe; the test no longer shows the counter wait")
	}
}

// Six 2/2s at 40 life: the board threatens less than half the bot's life,
// so the wait test is unchanged and the wipe waits, as it did before.
func TestAWipeAgainstASmallBoardStillWaitsForACounter(t *testing.T) {
	on := pressureWipeWindow(t, 40, 6, 2, true)
	off := pressureWipeWindow(t, 40, 6, 2, false)
	if on != off {
		t.Errorf("12 power at 40 life: on %q, off %q; want the same", on, off)
	}
	if on == "Cast Day of Judgment" {
		t.Errorf("12 power at 40 life: cast the wipe; the test no longer shows the counter wait")
	}
	if heuristic.BaselineConfig().CounterWaryWipeUnderPressure {
		t.Fatal("BaselineConfig must leave CounterWaryWipeUnderPressure off")
	}
}
