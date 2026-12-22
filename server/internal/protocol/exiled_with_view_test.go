package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7119: a face-up card in exile names the permanent it is exiled with
// (CR 607.2a) while that permanent is the object that exiled it. A card
// linked to nothing, and a card whose permanent left and came back, name
// none. #6665: a face-down card names it too, but not to a seat that may
// not look at the card.
func TestExiledWithNamesTheLinkedPermanent(t *testing.T) {
	vat, gone := uuid.New(), uuid.New()
	g := &game.Game{
		Battlefield: &game.Zone{Cards: []game.Card{{InstanceID: vat, ObjectEpoch: 2}, {InstanceID: gone, ObjectEpoch: 5}}},
		Exile: &game.Zone{Cards: []game.Card{
			{InstanceID: uuid.New(), ExiledWith: game.PermissionCardRef{ID: vat, Epoch: 2}},
			{InstanceID: uuid.New(), ExiledWith: game.PermissionCardRef{ID: vat, Epoch: 2}, FaceDown: true},
			{InstanceID: uuid.New()},
			{InstanceID: uuid.New(), ExiledWith: game.PermissionCardRef{ID: gone, Epoch: 4}},
		}},
	}
	zone := ZoneView{Cards: make([]CardView, len(g.Exile.Cards))}
	stampExiledWith(&zone, g)
	for i, want := range []string{vat.String(), vat.String(), "", ""} {
		if got := zone.Cards[i].ExiledWith; got != want {
			t.Errorf("card %d: exiled_with %q, want %q", i, got, want)
		}
	}
	hidden := zone.Cards[1]
	hidden.FaceDown = true
	if got := redactCardForViewer(hidden, false).ExiledWith; got != "" {
		t.Errorf("a face-down card names %q to a seat that may not look at it", got)
	}
}
