package protocol

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #10207: a counter that sent the spell anywhere but its owner's
// graveyard says where, since its one event is the only record of the
// move (a signature spell sent home at an Oathbreaker table, a
// flashback spell exiled). A graveyard counter reads as before.
func TestACounterLineNamesADestinationThatIsNotTheGraveyard(t *testing.T) {
	for _, tc := range []struct {
		zone game.ZoneKind
		want string
	}{
		{"", "Counterspell countered Overrun"},
		{game.ZoneGraveyard, "Counterspell countered Overrun"},
		{game.ZoneCommand, "Counterspell countered Overrun; it was put into the command zone"},
		{game.ZoneExile, "Counterspell countered Overrun; it was exiled"},
		{game.ZoneLibrary, "Counterspell countered Overrun; it was put into a library"},
		{game.ZoneHand, "Counterspell countered Overrun; it was returned to hand"},
	} {
		t.Run(string(tc.zone), func(t *testing.T) {
			g := buildMainPhaseGame(t)
			counter := battlefieldCard(t, g, "Counterspell", "Instant", g.Seats[1].ID)
			overrun := battlefieldCard(t, g, "Overrun", "Sorcery", g.Seats[0].ID)
			g.WithWriteLock(func() {
				g.EmitEvent(game.Event{Kind: game.EventCounterSpell, Source: counter, Target: overrun, CardID: overrun, CounteredTo: tc.zone})
			})
			e := findLog(t, ViewOfGame(g).Log, LogCounter)
			if e.Text != tc.want {
				t.Errorf("line = %q, want %q", e.Text, tc.want)
			}
			if tc.zone == game.ZoneCommand && e.NewZone != string(game.ZoneCommand) {
				t.Errorf("new_zone = %q, want command", e.NewZone)
			}
			if (tc.zone == "" || tc.zone == game.ZoneGraveyard) && (e.NewZone != "" || e.OldZone != "") {
				t.Errorf("a graveyard counter carries zones %q → %q, want none", e.OldZone, e.NewZone)
			}
		})
	}
}
