package protocol

import (
	"testing"

	"github.com/google/uuid"
)

// stack_rows_test.go — #6696: the stack carries `ability_rows` as the
// hand does. A seat deciding whether to counter a permanent spell reads
// what its triggered rows will do once it resolves (Grave Pact's edict
// for each death); before, the stack sent the card's purpose alone. A
// spell on the stack is public (CR 405.1), so every viewer sees them.
func TestAbilityRowsOnTheStackForEveryViewer(t *testing.T) {
	stubAbilityRowFixtures(t)
	g := buildActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	titan := rowsFixtureCard("Fixture Titan", "Creature — Giant", rowsFixtureTitan, me.ID)
	g.WithWriteLock(func() {
		titan.KnownBy = map[uuid.UUID]bool{me.ID: true, opp.ID: true}
		g.Stack.PushTop(titan)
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
			got := findCardView(t, fv.Stack, titan.InstanceID)
			if got == nil {
				t.Fatal("spell missing from the stack")
			}
			if len(got.AbilityRows) != len(want) {
				t.Fatalf("stack ability_rows = %+v, want %+v", got.AbilityRows, want)
			}
			for i := range want {
				if got.AbilityRows[i] != want[i] {
					t.Errorf("row %d = %+v, want %+v", i, got.AbilityRows[i], want[i])
				}
			}
		})
	}
}
