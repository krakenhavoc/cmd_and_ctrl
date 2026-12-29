package protocol

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9889 (trig140): escape's "exile N other cards from your graveyard"
// options ship in delve's policy-neutral payment order — lands, then
// cards with no graveyard use, then cards the caster can still use from
// there (CR 113.6: flashback here) — and the offer says so with
// `pay_ordered`, so the picker's "Choose for me" takes the first N and
// keeps the flashback card.
func TestEscapePayOptionsComeInDelvesPaymentOrder(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	const escapeOracle, flashbackOracle = "test-view-escape-9889", "test-view-flashback-9889"

	prevZones := game.CatalogCastableZones
	game.CatalogCastableZones = func(id string) []game.ZoneKind {
		if id == escapeOracle || id == flashbackOracle {
			return []game.ZoneKind{game.ZoneGraveyard}
		}
		return nil
	}
	t.Cleanup(func() { game.CatalogCastableZones = prevZones })

	prevAlts := game.CatalogAlternativeCosts
	game.CatalogAlternativeCosts = func(id string) []game.AlternativeCost {
		if id != escapeOracle {
			return nil
		}
		return []game.AlternativeCost{{
			Key:      "escape",
			Label:    "Escape—{1}{B}, Exile two other cards from your graveyard",
			ManaCost: "{1}{B}",
			FromZone: game.ZoneGraveyard,
			ExileFromGraveyard: &game.TargetSpec{
				Mode:  "card_in_graveyard",
				Label: "two other cards from your graveyard",
				Zones: []game.ZoneKind{game.ZoneGraveyard},
				CardOK: func(_ *game.Game, caster uuid.UUID, c game.Card, _ game.ZoneKind) bool {
					return c.Owner == caster
				},
				Min: 2, Max: 2,
			},
		}}
	}
	t.Cleanup(func() { game.CatalogAlternativeCosts = prevAlts })

	seen := map[uuid.UUID]bool{}
	for _, p := range g.Seats {
		seen[p.ID] = true
	}
	push := func(name, typeLine, oracleID string) uuid.UUID {
		c := game.NewCard(name, me.ID)
		c.KnownBy = seen
		c.TypeLine = typeLine
		c.OracleID = oracleID
		me.Graveyard.PushTop(c)
		return c.InstanceID
	}
	// Pushed with the flashback card first, so zone order alone would
	// list it before the dead cards.
	flashback := push("Test Flashback", "Sorcery", flashbackOracle)
	dead := push("Dead Instant", "Instant", "")
	spell := push("Test Escape", "Creature — Elk", escapeOracle)
	land := push("Spent Land", "Land", "")

	v := ViewOfGameFor(g, me.ID.String())
	var offer *AlternativeCostView
	for i := range v.Seats[0].Graveyard.Cards {
		c := &v.Seats[0].Graveyard.Cards[i]
		if c.InstanceID == spell.String() && len(c.AlternativeCosts) == 1 {
			offer = &c.AlternativeCosts[0]
		}
	}
	if offer == nil || offer.PayOptions == nil {
		t.Fatalf("the escape card carries no escape offer with pay_options")
	}
	want := []string{land.String(), dead.String(), flashback.String()}
	if !slices.Equal(offer.PayOptions.Cards, want) {
		t.Errorf("pay_options order = %v, want land, dead instant, flashback card %v", offer.PayOptions.Cards, want)
	}
	if !offer.PayOrdered {
		t.Errorf("pay_ordered = false, want true: the picker would offer no Choose for me")
	}
}

// Every other alternative cost leaves pay_ordered unset: a hand pitch's
// options (Force of Will) are in zone order, which is no default.
func TestPayOrderedIsOnlyStampedOnAGraveyardExileOfAFixedCount(t *testing.T) {
	const oracle = "test-view-pitch-9889"
	g := buildActiveGame(t)
	me := g.Seats[0]
	withAltCosts(t, oracle, game.AlternativeCost{
		Key: "pitch", Label: "Exile a card from your hand", PayLabel: "a card",
		ExileFromHand: &game.TargetSpec{
			Zones:  []game.ZoneKind{game.ZoneHand},
			CardOK: func(*game.Game, uuid.UUID, game.Card, game.ZoneKind) bool { return true },
		},
	})
	known := map[uuid.UUID]bool{me.ID: true}
	me.Hand.Cards = nil
	spell := game.NewCard("Test Pitch", me.ID)
	spell.TypeLine = "Instant"
	spell.ManaCost = "{3}{U}{U}"
	spell.OracleID = oracle
	spell.KnownBy = known
	me.Hand.PushTop(spell)
	for _, name := range []string{"Other A", "Other B"} {
		c := game.NewCard(name, me.ID)
		c.TypeLine = "Instant"
		c.KnownBy = known
		me.Hand.PushTop(c)
	}

	v := ViewOfGameFor(g, me.ID.String())
	seen := 0
	for _, hc := range v.Seats[0].Hand.Cards {
		for _, ac := range hc.AlternativeCosts {
			seen++
			if ac.PayOrdered {
				t.Errorf("%s's %s offer is stamped pay_ordered", hc.Name, ac.Key)
			}
		}
	}
	if seen == 0 {
		t.Fatalf("the pitch card carries no offer; the test checks nothing")
	}
}
