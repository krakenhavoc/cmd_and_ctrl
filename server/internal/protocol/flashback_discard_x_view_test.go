package protocol

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// flashback_discard_x_view_test.go — S82 #5458: Conflagrate's
// "Flashback—{R}{R}, Discard X cards" ships on the graveyard copy as a
// discard offer whose `pay_options` are the caster's hand, marked
// `count_from_x` with a floor of 0, so the hand picker takes any number
// and the number picked is the cast's x_value (as for "exile X cards").

const viewConflagrateOracle = "0de0bc10-9699-47f9-bb98-b5bac2063756"

func TestFlashbackDiscardXOfferListsTheHandAsTheX(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	conflagrate, a, b := uuid.New(), uuid.New(), uuid.New()
	mine := map[uuid.UUID]bool{me.ID: true}
	g.WithWriteLock(func() {
		me.Hand.Cards = nil
		me.Graveyard.PushTop(game.Card{InstanceID: conflagrate, Name: "Conflagrate", TypeLine: "Sorcery",
			ManaCost: "{X}{X}{R}", OracleID: viewConflagrateOracle, Owner: me.ID, Controller: me.ID, KnownBy: mine})
		me.Hand.PushTop(game.Card{InstanceID: a, Name: "Fuel A", TypeLine: "Instant", Owner: me.ID, Controller: me.ID, KnownBy: mine})
		me.Hand.PushTop(game.Card{InstanceID: b, Name: "Fuel B", TypeLine: "Instant", Owner: me.ID, Controller: me.ID, KnownBy: mine})
	})
	v := ViewOfGameFor(g, me.ID.String())
	var card *CardView
	for _, s := range v.Seats {
		if s.ID != me.ID.String() {
			continue
		}
		for i := range s.Graveyard.Cards {
			if s.Graveyard.Cards[i].InstanceID == conflagrate.String() {
				card = &s.Graveyard.Cards[i]
			}
		}
	}
	if card == nil {
		t.Fatal("Conflagrate is not in its owner's graveyard view")
	}
	if len(card.AlternativeCosts) != 1 {
		t.Fatalf("offers = %+v, want the flashback offer", card.AlternativeCosts)
	}
	o := card.AlternativeCosts[0]
	if o.Key != "flashback" || !o.Discards || o.ManaCost != "{R}{R}" {
		t.Errorf("offer = %+v, want the flashback discard offer for {R}{R}", o)
	}
	if o.PayOptions == nil || !o.PayOptions.CountFromX || o.PayOptions.Min != 0 || o.PayOptions.Max != 2 {
		t.Fatalf("pay_options = %+v, want count_from_x over the two hand cards", o.PayOptions)
	}
	got := slices.Clone(o.PayOptions.Cards)
	slices.Sort(got)
	want := []string{a.String(), b.String()}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("pay_options = %v, want the two hand cards %v", got, want)
	}
}
