package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// holdup_tapped_sources_test.go is #6770's Config.HoldUpChargesTappedSources
// (holdup_tapped_sources.go), judged62's `judged-3017aefc-1425-s2`.

func noTappedSources() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldUpChargesTappedSources = false
	return heuristic.NewWithConfig(c)
}

// stationDorkTable is judged-3017aefc-1425-s2's shape: the bot's main
// phase with one Mountain and a mana creature untapped, Counterspell
// ({R}{R}) in hand, and a station that taps the mana creature. Three
// opponents hold cards; one has a large board.
func stationDorkTable(t *testing.T, step string) (protocol.GameView, []legal.Move) {
	t.Helper()
	dork := manaDork(cardID(2), "Llanowar Loamspeaker", 1, 2, "{R}")
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(counterspell(cardID(20))), withLife(30)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withTurn(9, 0, step),
		withBattlefield(seriemaView(cardID(1), 0), dork, land(cardID(10), 0),
			creature(cardID(30), 1, "Laelia", 7, 7), creature(cardID(31), 1, "Drana", 4, 4)),
	)
	return v, []legal.Move{passMove(0), stationActivate(t, 0, cardID(1), cardID(2))}
}

// The station's cost taps the creature that pays Counterspell's second
// {R}. The hold now sees that, and the bot keeps Counterspell up.
func TestStationKeepsTheCounterspellsManaCreature(t *testing.T) {
	v, moves := stationDorkTable(t, "postcombat_main")
	if i, why := decideOn(t, noTappedSources(), v, moves...); i != 1 {
		t.Fatalf("switch off: chose %d (%s); want the station, the test shows nothing", i, why)
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 0 || !strings.HasPrefix(why, "hold up: 2 mana for Counterspell") {
		t.Errorf("chose %d (%s), want a pass that holds up Counterspell", i, why)
	}
}

// With a second Mountain the station leaves {R}{R}: it goes ahead.
func TestStationGoesAheadWhenTheCounterspellStaysPayable(t *testing.T) {
	v, moves := stationDorkTable(t, "postcombat_main")
	v.Battlefield.Cards = append(v.Battlefield.Cards, land(cardID(11), 0))
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("chose %d (%s), want the station: two Mountains pay Counterspell", i, why)
	}
}

func TestBaselineDoesNotChargeTappedSources(t *testing.T) {
	if heuristic.BaselineConfig().HoldUpChargesTappedSources {
		t.Error("BaselineConfig charges tapped sources; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().HoldUpChargesTappedSources {
		t.Error("DefaultConfig does not charge an activation's tapped mana sources (#6770)")
	}
}
