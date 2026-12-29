package protocol

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9954 (bot336): the two graveyard pickers that exile "any number" up to
// a floor ship their options in delve's policy-neutral payment order, as
// escape's do (#9889), and carry a "Choose for me" set (`pay_default`):
// the engine's cheapest sufficient pick over that order. Collect
// evidence N as the price takes the order's prefix that reaches N;
// Nethergoyf's card-type floor takes a minimal set that reaches N types.
// A card the caster can still use from the graveyard (CR 113.6: a
// flashback card here) is listed last and left out of the default.

// floorExileOffer finds the one alternative-cost offer stamped on the
// graveyard card `spell` in seat 0's view.
func floorExileOffer(t *testing.T, g *game.Game, me *game.Player, spell uuid.UUID) *AlternativeCostView {
	t.Helper()
	v := ViewOfGameFor(g, me.ID.String())
	for i := range v.Seats[0].Graveyard.Cards {
		c := &v.Seats[0].Graveyard.Cards[i]
		if c.InstanceID == spell.String() && len(c.AlternativeCosts) == 1 {
			return &c.AlternativeCosts[0]
		}
	}
	t.Fatalf("the graveyard card carries no single alternative-cost offer")
	return nil
}

// floorExileGame sets up seat 0 with a graveyard-castable spell under
// `oracle` that offers `cost`, plus a flashback card under `fbOracle`.
func floorExileGame(t *testing.T, oracle, fbOracle string, cost game.AlternativeCost) (*game.Game, *game.Player, func(name, typeLine, manaCost, oracleID string) uuid.UUID) {
	t.Helper()
	g := buildActiveGame(t)
	me := g.Seats[0]
	prevZones := game.CatalogCastableZones
	game.CatalogCastableZones = func(id string) []game.ZoneKind {
		if id == oracle || id == fbOracle {
			return []game.ZoneKind{game.ZoneGraveyard}
		}
		if prevZones != nil {
			return prevZones(id)
		}
		return nil
	}
	t.Cleanup(func() { game.CatalogCastableZones = prevZones })
	withAltCosts(t, oracle, cost)
	seen := map[uuid.UUID]bool{}
	for _, p := range g.Seats {
		seen[p.ID] = true
	}
	me.Graveyard.Cards = nil
	push := func(name, typeLine, manaCost, oracleID string) uuid.UUID {
		c := game.NewCard(name, me.ID)
		c.KnownBy = seen
		c.TypeLine = typeLine
		c.ManaCost = manaCost
		c.OracleID = oracleID
		me.Graveyard.PushTop(c)
		return c.InstanceID
	}
	return g, me, push
}

func TestCollectEvidencePayOptionsComeInPaymentOrderWithADefault(t *testing.T) {
	const oracle, fbOracle = "test-view-evidence-9954", "test-view-evidence-fb-9954"
	g, me, push := floorExileGame(t, oracle, fbOracle, game.AlternativeCost{
		Key:             "collect_evidence",
		Label:           "Collect evidence 4 rather than pay this spell's mana cost",
		FromZone:        game.ZoneGraveyard,
		CollectEvidence: game.CollectEvidenceCost(4, "collect evidence 4"),
	})
	// Pushed flashback card first, so zone order alone would list it
	// first and a prefix would spend it.
	fb := push("Test Flashback", "Sorcery", "{3}{R}", fbOracle)
	deadA := push("Dead Instant", "Instant", "{1}{U}", "")
	spell := push("Test Evidence", "Creature — Detective", "{4}{U}", oracle)
	deadB := push("Dead Sorcery", "Sorcery", "{2}{B}", "")
	deadC := push("Dead Creature", "Creature — Bear", "{1}{G}", "")

	offer := floorExileOffer(t, g, me, spell)
	if offer.PayOptions == nil {
		t.Fatalf("the offer carries no pay_options")
	}
	wantOrder := []string{deadA.String(), deadB.String(), deadC.String(), fb.String()}
	if !slices.Equal(offer.PayOptions.Cards, wantOrder) {
		t.Errorf("pay_options = %v, want the dead cards in graveyard order, then the flashback card %v", offer.PayOptions.Cards, wantOrder)
	}
	// 2 + 3 reaches 4: the order's prefix, the flashback card kept.
	wantDefault := []string{deadA.String(), deadB.String()}
	if !slices.Equal(offer.PayDefault, wantDefault) {
		t.Errorf("pay_default = %v, want the prefix reaching mana value 4 %v", offer.PayDefault, wantDefault)
	}
}

func TestCardTypeFloorPayOptionsComeInPaymentOrderWithAMinimalDefault(t *testing.T) {
	const oracle, fbOracle = "test-view-goyf-9954", "test-view-goyf-fb-9954"
	g, me, push := floorExileGame(t, oracle, fbOracle, game.AlternativeCost{
		Key:      "escape",
		Label:    "Escape—{2}{B}, Exile any number of other cards from your graveyard with three or more card types among them",
		ManaCost: "{2}{B}",
		FromZone: game.ZoneGraveyard,
		ExileAnyFromGraveyard: &game.ExileCost{
			AnyNumber: true, From: game.ZoneGraveyard, CardTypesAtLeast: 3,
			Label: "any number of other cards from your graveyard with three or more card types among them",
		},
	})
	fb := push("Test Flashback", "Sorcery", "{3}{R}", fbOracle)
	instA := push("Instant A", "Instant", "{U}", "")
	instB := push("Instant B", "Instant", "{U}", "")
	spell := push("Test Goyf", "Creature — Lhurgoyf", "{B}", oracle)
	artCreature := push("Art Creature", "Artifact Creature — Golem", "{3}", "")
	land := push("Spent Land", "Land", "", "")

	offer := floorExileOffer(t, g, me, spell)
	if offer.PayOptions == nil {
		t.Fatalf("the offer carries no pay_options")
	}
	wantOrder := []string{land.String(), instA.String(), instB.String(), artCreature.String(), fb.String()}
	if !slices.Equal(offer.PayOptions.Cards, wantOrder) {
		t.Errorf("pay_options = %v, want land, dead cards, then the flashback card %v", offer.PayOptions.Cards, wantOrder)
	}
	// The walk takes the land, Instant A, skips Instant B (no new type)
	// and stops at the Art Creature (four types). It then drops what the
	// rest can do without, latest first: Instant A goes, since Land,
	// Artifact and Creature are three.
	got := offer.PayDefault
	if len(got) == 0 {
		t.Fatalf("pay_default is empty, want a sufficient set")
	}
	if slices.Contains(got, fb.String()) || slices.Contains(got, instB.String()) {
		t.Errorf("pay_default = %v spends the flashback card or a second instant", got)
	}
	for _, id := range got {
		if !slices.Contains(offer.PayOptions.Cards, id) {
			t.Errorf("pay_default holds %s, which is not an option", id)
		}
	}
	if want := []string{land.String(), artCreature.String()}; !slices.Equal(got, want) {
		t.Errorf("pay_default = %v, want the minimal set Spent Land + Art Creature (three types) %v", got, want)
	}
}

// A graveyard that can't reach the floor ships no default.
func TestFloorExilePayDefaultIsAbsentBelowTheFloor(t *testing.T) {
	const oracle, fbOracle = "test-view-evidence-short-9954", "test-view-evidence-short-fb-9954"
	g, me, push := floorExileGame(t, oracle, fbOracle, game.AlternativeCost{
		Key:             "collect_evidence",
		Label:           "Collect evidence 10 rather than pay this spell's mana cost",
		FromZone:        game.ZoneGraveyard,
		CollectEvidence: game.CollectEvidenceCost(10, "collect evidence 10"),
	})
	push("Dead Instant", "Instant", "{1}{U}", "")
	spell := push("Test Evidence", "Creature — Detective", "{4}{U}", oracle)
	push("Dead Sorcery", "Sorcery", "{2}{B}", "")
	v := ViewOfGameFor(g, me.ID.String())
	for i := range v.Seats[0].Graveyard.Cards {
		c := &v.Seats[0].Graveyard.Cards[i]
		if c.InstanceID != spell.String() {
			continue
		}
		for _, ac := range c.AlternativeCosts {
			if len(ac.PayDefault) > 0 {
				t.Errorf("pay_default = %v below the floor, want none", ac.PayDefault)
			}
		}
	}
}
