package suite

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestSpentCluePosition pins #7711's Config.TrinketSkipsSpentRows on
// judged-1a87e343-417-s2: Kolaghan's Command at Ransom Note, a Clue, over
// Thought Vessel. The frozen view now carries the enters and spent marks on
// Ransom Note's surveil row (#7637, #7619), stamped as a live view sends
// them; they are stamped here again so the test does not lean on the file.
// Today's heuristic casts the Vessel, and with the switch off it still
// casts the Command.
func TestSpentCluePosition(t *testing.T) {
	const id = "judged-1a87e343-417-s2"
	var pos Position
	for _, p := range loadStrength(t) {
		if p.ID == id {
			pos = p
		}
	}
	if pos.ID == "" {
		t.Fatalf("%s not found in %s", id, strengthDir)
	}
	stamped := false
	// The battlefield and the card's rows are copied: the loaded suite is shared.
	bf := append(pos.Input.View.Battlefield.Cards[:0:0], pos.Input.View.Battlefield.Cards...)
	for i := range bf {
		if bf[i].Name != "Ransom Note" {
			continue
		}
		rows := append(bf[i].AbilityRows[:0:0], bf[i].AbilityRows...)
		for j := range rows {
			if rows[j].Kind == "triggered" {
				rows[j].Enters, rows[j].Spent = true, true
				stamped = true
			}
		}
		bf[i].AbilityRows = rows
	}
	if !stamped {
		t.Fatalf("%s: no Ransom Note enters row on the battlefield", id)
	}
	pos.Input.View.Battlefield.Cards = bf
	one := []Position{pos}
	ctx := context.Background()
	if r := Run(ctx, one, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("%s with the live marks: today's heuristic chose %q (%s)", id, r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.TrinketSkipsSpentRows = false
	if r := Run(ctx, one, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; !strings.Contains(r.Label, "Kolaghan's Command") {
		t.Errorf("%s with TrinketSkipsSpentRows off: chose %q (%s), want the Command as before", id, r.Label, r.Reason)
	}
}
