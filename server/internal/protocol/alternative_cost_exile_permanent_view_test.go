package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// alternative_cost_exile_permanent_view_test.go — S9-12: an offer's
// battlefield half ("Exile a land you control", Lunar Hatchling's escape)
// ships the additional cost's exile picker on the offer, for the caster
// only, and the offer is withheld while nothing could pay it.

func TestAlternativeCostOfferCarriesItsExilePermanentPicker(t *testing.T) {
	const oracle = "test-view-escape-exile-land"
	g := buildActiveGame(t)
	me := g.Seats[0]
	withAltCosts(t, oracle, game.AlternativeCost{
		Key: "pitch", Label: "Exile a land you control rather than pay this spell's mana cost",
		ExilePermanents: &game.ExilePermanentsCost{Count: 1, CardType: "land", Label: "a land you control"},
	})
	spell := game.NewCard("Test Pitch", me.ID)
	spell.TypeLine = "Instant"
	spell.ManaCost = "{3}{U}"
	spell.OracleID = oracle
	spell.KnownBy = map[uuid.UUID]bool{me.ID: true}
	me.Hand.PushTop(spell)

	if got := offerKeys(t, g, me, spell.InstanceID); len(got) != 0 {
		t.Fatalf("with no land, offers = %v, want none", got)
	}
	land := game.NewCard("Island", me.ID)
	land.TypeLine = "Basic Land — Island"
	g.Battlefield.PushTop(land)

	v := ViewOfGameFor(g, me.ID.String())
	card := cardInZone(v.Seats[0].Hand, spell.InstanceID)
	if card == nil || len(card.AlternativeCosts) != 1 {
		t.Fatalf("with a land, the offer should be shown: %+v", card)
	}
	offer := card.AlternativeCosts[0]
	if offer.ExilePermanentLabel != "a land you control" || offer.ExilePermanentOptions == nil ||
		len(offer.ExilePermanentOptions.Cards) != 1 || offer.ExilePermanentOptions.Cards[0] != land.InstanceID.String() {
		t.Errorf("offer exile picker = %q %+v, want the one Island", offer.ExilePermanentLabel, offer.ExilePermanentOptions)
	}
	if pub := publicAlternativeCosts(card.AlternativeCosts); pub[0].ExilePermanentOptions != nil || pub[0].ExilePermanentLabel == "" {
		t.Errorf("the public copy should keep the label and drop the seat's options: %+v", pub[0])
	}
}
