package protocol

import (
	"testing"

	"github.com/google/uuid"
)

// command_zone_rows_test.go — #6659: the command zone carries
// `ability_rows` (and `purpose`) as the hand does. A seat decides to cast
// its commander there, and a bot priced every commander's cast as a bare
// body while the zone sent none. A commander in the command zone is
// public (CR 903.6), so every viewer sees them.
func TestAbilityRowsInTheCommandZoneForEveryViewer(t *testing.T) {
	stubAbilityRowFixtures(t)
	g := buildActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	titan := rowsFixtureCard("Fixture Titan", "Legendary Creature — Giant", rowsFixtureTitan, me.ID)
	titan.IsCommander = true
	g.WithWriteLock(func() {
		titan.KnownBy = map[uuid.UUID]bool{me.ID: true, opp.ID: true}
		me.Command.PushTop(titan)
	})

	want := []AbilityRowView{
		{Kind: "triggered", Label: "3 damage divided among one, two, or three targets"},
		{Kind: "static", Label: "Power/toughness effect"},
		{Kind: "activated", Label: "{R}: Fixture Titan gets +1/+0 until end of turn."},
	}
	v := ViewOfGame(g)
	for _, viewer := range []struct{ name, id string }{
		{"owner", me.ID.String()}, {"opponent", opp.ID.String()}, {"spectator", SpectatorViewerID},
	} {
		t.Run(viewer.name, func(t *testing.T) {
			fv := FilterViewFor(v, viewer.id)
			var seat *PlayerView
			for i := range fv.Seats {
				if fv.Seats[i].ID == me.ID.String() {
					seat = &fv.Seats[i]
				}
			}
			if seat == nil {
				t.Fatal("seat missing")
			}
			got := findCardView(t, seat.Command, titan.InstanceID)
			if got == nil {
				t.Fatal("commander missing from the command zone")
			}
			if len(got.AbilityRows) != len(want) {
				t.Fatalf("command zone ability_rows = %+v, want %+v", got.AbilityRows, want)
			}
			for i := range want {
				if got.AbilityRows[i] != want[i] {
					t.Errorf("row %d = %+v, want %+v", i, got.AbilityRows[i], want[i])
				}
			}
		})
	}
}
