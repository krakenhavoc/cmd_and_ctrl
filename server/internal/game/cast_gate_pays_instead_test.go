package game

import (
	"testing"

	"github.com/google/uuid"
)

// S8-27: CastQuery.PaysInsteadOfManaCost, Htbr's "alternative costs or
// without paying their mana costs".
func TestCastQueryPaysInsteadOfManaCost(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	card := Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Owner: me.ID, Controller: me.ID}
	for _, tc := range []struct {
		claim string
		want  bool
	}{
		{"", false},
		{"flashback", true},
		{"evoke", true},
		{AltCostKeyRetrace, false}, // an additional cost paid with the mana cost (CR 702.81a)
	} {
		q := CastQuery{Game: g, Card: card, Controller: me.ID, FromZone: ZoneHand, AlternativeCost: tc.claim}
		if got := q.PaysInsteadOfManaCost(); got != tc.want {
			t.Errorf("claim %q: %v, want %v", tc.claim, got, tc.want)
		}
	}
	// A permission that prices the cast replaces the mana cost.
	g.Exile.PushTop(card)
	g.GrantCastPermissionOverCardForEffect(card.InstanceID, CastPermission{Player: me.ID, Duration: g.UntilEndOfTurnDuration(), Cost: "{0}"})
	q := CastQuery{Game: g, Card: card, Controller: me.ID, FromZone: ZoneExile}
	if !q.PaysInsteadOfManaCost() {
		t.Error("a {0} permission from exile does not count as not paying the mana cost")
	}
}
