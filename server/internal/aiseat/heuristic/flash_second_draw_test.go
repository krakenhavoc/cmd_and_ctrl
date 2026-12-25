package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Tests for flash_second_draw.go (#7974). suite/issue7974_test.go replays
// the judged windows.

func wantCast(t *testing.T, in aiseat.Input, want string) {
	t.Helper()
	if d := decideWith(t, in, nil); moveLabel(in, d) != want {
		t.Errorf("the bot chose %q (%s), want %q", moveLabel(in, d), d.Reason, want)
	}
}

func wantOffNot(t *testing.T, in aiseat.Input, off func(*heuristic.Config), not string) {
	t.Helper()
	if d := decideWith(t, in, off); moveLabel(in, d) == not {
		t.Fatalf("with the switch off the bot still chose %q (%s): the test shows nothing", not, d.Reason)
	}
}

// secondDraws is a flash creature that draws on an opponent's second card.
func secondDraws() protocol.CardView {
	c := commando(cardID(20))
	c.AbilityRows = []protocol.AbilityRowView{firingRow(protocol.PurposeView{Fires: "opponent_second_draw", Draws: 1})}
	return c
}

func howlingMine(tapped bool) protocol.CardView {
	return protocol.CardView{InstanceID: cardID(30), Name: "Howling Mine", TypeLine: "Artifact", ManaCost: "{2}",
		Owner: seatID(1).String(), Controller: seatID(1).String(), KnownByYou: true, Tapped: tapped,
		AbilityRows: []protocol.AbilityRowView{firingRow(protocol.PurposeView{DrawStepDraws: 1})}}
}

func TestFlashedInBeforeTheSecondDraws(t *testing.T) {
	off := func(c *heuristic.Config) { c.FlashForSecondDraws = false }
	for _, w := range []struct {
		active int
		step   string
	}{{0, "end"}, {1, "upkeep"}} {
		in := flashTable(t, secondDraws(), w.active, w.step, howlingMine(false))
		wantOffNot(t, in, off, castFlash)
		wantCast(t, in, castFlash)
	}
}

func TestFlashStaysHeldWithoutASecondDraw(t *testing.T) {
	for name, in := range map[string]aiseat.Input{
		"one draw a turn":          flashTable(t, secondDraws(), 0, "end"),
		"a tapped Howling Mine":    flashTable(t, secondDraws(), 0, "end", howlingMine(true)),
		"no such trigger":          flashTable(t, commando(cardID(20)), 0, "end", howlingMine(false)),
		"the bot's own main phase": flashTable(t, secondDraws(), 0, "precombat_main", howlingMine(false)),
		"after that draw step":     flashTable(t, secondDraws(), 1, "precombat_main", howlingMine(false)),
	} {
		t.Run(name, func(t *testing.T) { wantCast(t, in, "Pass priority") })
	}
}
