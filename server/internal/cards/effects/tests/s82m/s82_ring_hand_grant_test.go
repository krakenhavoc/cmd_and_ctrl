package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9899's cast half: Ring of Unity in its owner's hand says what its
// grant would give out once it resolved (CardView.GrantsMana).
func TestRingOfUnityInHandDeclaresWhatItsGrantWouldAdd(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	ring := effectstest.AvB24Hand(g, me, game.Card{Name: "Ring of Unity", TypeLine: "Artifact", OracleID: oldE002Ring, ManaCost: "{7}",
		KnownBy: map[uuid.UUID]bool{me.ID: true}})
	plain := effectstest.PushCatalogPermanent(g, me.ID, "Plain Rock", "Artifact", "", false)
	signet := effectstest.PushCatalogPermanent(g, me.ID, "Arcane Signet", "Artifact", "0bc7f093-bef0-4f1a-852c-4b75ebf54838", false)
	sol := effectstest.PushCatalogPermanent(g, me.ID, "Sol Ring", "Artifact", "6ad8011d-3471-4369-9d68-b264cc027487", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	effectstest.PushCatalogPermanent(g, them.ID, "Their Rock", "Artifact", "", false)

	var got []protocol.GrantedManaView
	view := protocol.FilterViewFor(protocol.ViewOfGame(g), me.ID.String())
	for _, s := range view.Seats {
		for _, c := range s.Hand.Cards {
			if c.InstanceID == ring.String() {
				got = c.GrantsMana
			}
		}
	}
	if len(got) != 1 {
		t.Fatalf("grants_mana %+v, want one row", got)
	}
	if got[0].Produced != "{C}{C}" || !got[0].Self {
		t.Errorf("row %+v, want {C}{C} on the Ring itself", got[0])
	}
	want := map[string]int{plain.String(): 2, signet.String(): 1, sol.String(): 0}
	if len(got[0].To) != len(want) {
		t.Fatalf("reaches %+v, want my three artifacts only", got[0].To)
	}
	for _, to := range got[0].To {
		if a, ok := want[to.ID]; !ok || a != to.Adds {
			t.Errorf("recipient %s adds %d, want %d (known %v)", to.ID, to.Adds, a, ok)
		}
	}

	// Another seat's view strips the hand, and the grant with it.
	for _, s := range protocol.FilterViewFor(protocol.ViewOfGame(g), them.ID.String()).Seats {
		for _, c := range s.Hand.Cards {
			if len(c.GrantsMana) > 0 {
				t.Errorf("an opponent's view carries %s's grant", c.Name)
			}
		}
	}
}
