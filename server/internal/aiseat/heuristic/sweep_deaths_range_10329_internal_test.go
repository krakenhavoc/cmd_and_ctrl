package heuristic

import (
	"math"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_deaths_range_10329_internal_test.go pins Config.SweepDeathsInRange
// (#10329, emperor_range.go): at a table with limited ranges the bot's own
// sweep kills nothing out of its range (CR 801.10), and its death drains
// reach no opponent out of range.

// rangedDeathBoard is deathBoard with ranges of influence: the bot (seatA)
// reaches seatB only, as a general reaches the one opposing general beside
// it (CR 809.3a); seatC is out of its range. With ranged false nobody has a
// limited range.
func rangedDeathBoard(t *testing.T, p *Policy, ranged bool, life [3]int, bf ...protocol.CardView) *state {
	t.Helper()
	v := protocol.GameView{Turn: protocol.TurnView{Seq: 9, Number: 9, Step: "precombat_main"}}
	for i, id := range []string{seatA.String(), seatB.String(), seatC.String()} {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: id, Seat: i, Life: life[i]})
	}
	if ranged {
		v.Seats[0].RangeOfInfluence, v.Seats[0].InRange = 1, []string{seatB.String()}
		v.Seats[1].RangeOfInfluence, v.Seats[1].InRange = 1, []string{seatA.String()}
		v.Seats[2].RangeOfInfluence = 1
	}
	v.Battlefield = protocol.ZoneView{Kind: "battlefield", Cards: bf}
	return p.newState(aiseat.Input{View: v, Seat: seatA})
}

// Data188, seed 18830001 round 7: a general with Syr Konrad out priced its
// Deadly Tempest "its deaths drain 27 for lethal" while 16 of the 28
// creatures were out of its range. Here the drain and one creature of
// seatB's are in range and five of seatC's are not: two deaths can't kill
// seatB at 4, and seatC takes nothing.
func TestOwnSweepDeathsStayInRange(t *testing.T) {
	drain := protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, LoseLifeEachOpponent: 1}
	bf := []protocol.CardView{deathBody("konrad", seatA, drain), deathBody("near", seatB)}
	for _, id := range []string{"far1", "far2", "far3", "far4", "far5"} {
		bf = append(bf, deathBody(id, seatC))
	}
	life := [3]int{30, 4, 40}
	value := func(on, ranged bool) (float64, string) {
		cfg := DefaultConfig()
		cfg.SweepDeathsInRange = on
		p := NewWithConfig(cfg)
		st := rangedDeathBoard(t, p, ranged, life, bf...)
		return p.ownSweepDrainValue(st, destroyAll, 0, nil)
	}
	cfg := DefaultConfig()
	if v, why := value(false, true); v < cfg.LethalBonus {
		t.Fatalf("switch off: %v%s, want the out-of-range deaths to read lethal, or the test shows nothing", v, why)
	}
	v, why := value(true, true)
	if v >= cfg.LethalBonus {
		t.Errorf("two deaths in range called a kill on a seat at 4: %v%s", v, why)
	}
	if want := 2 * cfg.DamageToOpponent; v > want+1e-9 {
		t.Errorf("drains priced %v%s, want at most %v: seatC is out of range and takes nothing", v, why, want)
	}

	st := rangedDeathBoard(t, NewWithConfig(DefaultConfig()), true, life, bf...)
	if dead := st.sweepDeaths(destroyAll, 0, nil); len(dead) != 2 || !dead["konrad"] || !dead["near"] {
		t.Errorf("sweep deaths = %v, want konrad and near only", dead)
	}
}

// With no limited ranges the switch changes nothing.
func TestOwnSweepDeathsInRangeIsInertWithoutRanges(t *testing.T) {
	drain := protocol.PurposeView{DeathPayoff: true, DeathPayoffAnyCreature: true, LoseLifeEachOpponent: 1}
	bf := []protocol.CardView{deathBody("konrad", seatA, drain), deathBody("near", seatB), deathBody("far", seatC)}
	for _, life := range [][3]int{{30, 4, 40}, {30, 3, 2}} {
		var got [2]float64
		for i, on := range []bool{false, true} {
			cfg := DefaultConfig()
			cfg.SweepDeathsInRange = on
			p := NewWithConfig(cfg)
			got[i], _ = p.ownSweepDrainValue(rangedDeathBoard(t, p, false, life, bf...), destroyAll, 0, nil)
		}
		if math.Abs(got[0]-got[1]) > 1e-9 {
			t.Errorf("free-for-all at %v: %v without the switch, %v with it", life, got[0], got[1])
		}
	}
}
