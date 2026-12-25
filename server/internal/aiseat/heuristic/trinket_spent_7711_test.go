package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestRampGoesBeforeRemovalAtASpentClue: a Clue whose "when this enters"
// row has fired (Ransom Note, judged-1a87e343-417-s2) is a trinket, so the
// rock goes before the removal (Config.TrinketSkipsSpentRows, #7711). A
// triggered row the view does not mark as spent keeps the artifact an
// engine, and the removal still goes first.
func TestRampGoesBeforeRemovalAtASpentClue(t *testing.T) {
	off := earlyWithout(func(c *heuristic.Config) { c.TrinketSkipsSpentRows = false })
	kill := earlyCard(30, "Shatter", "Instant", "{2}{B}", func(c *protocol.CardView) { c.TargetMode = "permanent" })
	r := plainRock(31, "Vessel", "{2}")
	six := creature(cardID(32), 0, "Drowner", 5, 5, func(c *protocol.CardView) { c.ManaCost = "{5}{B}" })
	clue := func(trigger protocol.AbilityRowView) protocol.CardView {
		c := earlyCard(60, "Note", "Artifact", "{1}", func(c *protocol.CardView) {
			c.AbilityRows = []protocol.AbilityRowView{trigger, {Kind: "activated", Label: "Draw a card"}}
			c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Label: "Draw a card", SacrificeSelf: true, ManaCost: "{2}"}}
		})
		c.Owner, c.Controller = seatID(1).String(), seatID(1).String()
		return c
	}
	for _, tc := range []struct {
		name    string
		target  protocol.CardView
		want    string
		wantOff string
	}{
		{"spent enters row", clue(protocol.AbilityRowView{Kind: "triggered", Label: "Surveil 1", Enters: true, Spent: true}), "Cast Vessel", "Cast Shatter"},
		{"enters row, a view older than spent", clue(protocol.AbilityRowView{Kind: "triggered", Label: "Surveil 1", Enters: true}), "Cast Vessel", "Cast Shatter"},
		{"an engine's trigger", clue(protocol.AbilityRowView{Kind: "triggered", Label: "Whenever you cast a spell, scry 1"}), "Cast Shatter", "Cast Shatter"},
	} {
		v := earlyBoard(3, []protocol.CardView{kill, r, six}, append(swamps(3, 40), tc.target))
		moves := []legal.Move{passMove(0), castMove(t, 0, kill.InstanceID, "Cast Shatter", cardTarget(tc.target.InstanceID)), castMove(t, 0, r.InstanceID, "Cast Vessel")}
		if got := chosen(t, heuristic.New(), v, moves...); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
		if got := chosen(t, off, v, moves...); got != tc.wantOff {
			t.Errorf("%s, switch off: chose %q, want %q", tc.name, got, tc.wantOff)
		}
	}
}
