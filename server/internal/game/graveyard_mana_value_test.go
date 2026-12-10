package game

import (
	"testing"

	"github.com/google/uuid"
)

// CardDef.GraveyardManaValue (Irrefutable Evidence, S82 S9-20): the mana
// value is N only while the card is in a graveyard.
func TestGraveyardManaValueOverride(t *testing.T) {
	const key = "test-graveyard-mana-value"
	withCatalogDefs(t, map[string]*CardDef{key: {GraveyardManaValue: 10}})
	g := newActiveGame(t)
	me := g.Seats[0]
	id := uuid.New()
	me.Hand.PushTop(Card{InstanceID: id, Name: "Evidence", TypeLine: "Instant", ManaCost: "{1}{U}", OracleID: key, Owner: me.ID, Controller: me.ID})
	mv := func() int {
		var out int
		g.ReadSnapshot(func() {
			c, _ := g.LookupCardForEffect(id)
			out = c.ManaValue()
		})
		return out
	}
	if got := mv(); got != 2 {
		t.Fatalf("in hand: %d, want 2", got)
	}
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneHand, Owner: me.ID}, ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, id); err != nil {
		t.Fatal(err)
	}
	if got := mv(); got != 10 {
		t.Fatalf("in the graveyard: %d, want 10", got)
	}
	if err := g.MoveCardByID(ZoneRef{Kind: ZoneGraveyard, Owner: me.ID}, ZoneRef{Kind: ZoneExile}, id); err != nil {
		t.Fatal(err)
	}
	if got := mv(); got != 2 {
		t.Fatalf("in exile: %d, want 2", got)
	}
}
