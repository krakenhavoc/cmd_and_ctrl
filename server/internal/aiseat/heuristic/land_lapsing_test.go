package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exiledOrHand is seat 0's precombat main on turn 7: lands untapped
// lands, hand land in the hand beside the cards in rest, and ex in exile
// under an impulse grant for seat 0 that ends with until. The hand land's
// move comes first, as the server lists them.
func exiledOrHand(t *testing.T, lands int, until string, hand, ex protocol.CardView, rest ...protocol.CardView) aiseat.Input {
	t.Helper()
	seat := newSeat(0, withHand(append([]protocol.CardView{hand}, rest...)...))
	seat.LandDropsPerTurn = 1
	ex.ExilePlay = &protocol.ExilePlayView{Player: seatID(0).String(), Until: until}
	v := newView(
		[]protocol.PlayerView{seat, newSeat(1)},
		withBattlefield(manaLands(lands, 0, 100)...),
		withTurn(7, 0, "precombat_main"),
	)
	v.Exile = protocol.ZoneView{Kind: "exile", Count: 1, Cards: []protocol.CardView{ex}}
	return input(0, v, passMove(0),
		topZoneLandMove(t, 0, hand.InstanceID, "Play "+hand.Name, "hand"),
		topZoneLandMove(t, 0, ex.InstanceID, "Play "+ex.Name+" from exile", "exile"))
}

func withoutLapsingLand() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.LapsingLandFirst = false
	return c
}

// Seed 13800004 round 7 in small: an Island in hand and an Island in
// exile that Stella Lee's impulse lets the bot play this turn only. The
// exiled one is the free card; the hand one keeps.
func TestLapsingExiledLandGoesBeforeTheHandLand(t *testing.T) {
	in := exiledOrHand(t, 7, "end_of_turn", topTestLand(cardID(1), "Island"), topTestLand(cardID(2), "Exiled Island"))
	const ex = "Play Exiled Island from exile"
	if got := topChosenLabel(t, heuristic.DefaultConfig(), in); got != ex {
		t.Errorf("chose %q; want %q", got, ex)
	}
	if got := topChosenLabel(t, withoutLapsingLand(), in); got == ex {
		t.Errorf("switch off chose %q; want the hand land (the move order's tie)", got)
	}
}

// Seed 13800000 round 8 in small: nothing to cast, a tapland in hand and
// an exiled land that lapses next turn. The idle-tapland tie-break chose
// the hand tapland; the exiled land goes first.
func TestLapsingExiledLandGoesBeforeAnIdleTapland(t *testing.T) {
	in := exiledOrHand(t, 4, "end_of_next_turn", topTestLand(cardID(1), "Bridge", topEntersTapped()), topTestLand(cardID(2), "Geyser"))
	const ex = "Play Geyser from exile"
	if got := topChosenLabel(t, heuristic.DefaultConfig(), in); got != ex {
		t.Errorf("chose %q; want %q", got, ex)
	}
	if got := topChosenLabel(t, withoutLapsingLand(), in); got != "Play Bridge" {
		t.Errorf("switch off chose %q; want Play Bridge (the idle tapland)", got)
	}
}

// One drop, a four-drop in hand at three lands: the untapped hand land
// casts it this turn and the tapped exiled land does not, so the hand
// land keeps its place.
func TestHandLandThatCastsTheTurnsSpellBeatsALapsingLand(t *testing.T) {
	four := creature(cardID(3), 0, "Four Drop", 4, 4)
	four.ManaCost = "{3}{R}"
	in := exiledOrHand(t, 3, "end_of_turn", topTestLand(cardID(1), "Mountain"), topTestLand(cardID(2), "Tapped Exile", topEntersTapped()), four)
	if got := topChosenLabel(t, heuristic.DefaultConfig(), in); got != "Play Mountain" {
		t.Errorf("chose %q; want Play Mountain, which casts Four Drop", got)
	}
}

// A land in exile under a grant with no end keeps its place: nothing is
// lost by playing the hand land first.
func TestExiledLandWithoutAnEndKeepsItsPlace(t *testing.T) {
	in := exiledOrHand(t, 7, "", topTestLand(cardID(1), "Island"), topTestLand(cardID(2), "Exiled Island"))
	label := "Play Exiled Island from exile"
	on := rankValue(t, heuristic.NewWithConfig(heuristic.DefaultConfig()), in, label)
	off := rankValue(t, heuristic.NewWithConfig(withoutLapsingLand()), in, label)
	if on != off {
		t.Errorf("exiled land priced %.3f with the switch, %.3f without; want no change for a grant with no end", on, off)
	}
}
