package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b881_test.go — Legends, batch 881 (#5639): the lands. Each test
// plays the real catalog entry.

const (
	oldB881Cathedral   = "4b9922b9-c5b5-467e-8a5b-1e45e862194d"
	oldB881Tabernacle  = "69b409b3-fa16-4c79-8b46-215a7036ed46"
	oldB881Tolaria     = "9879a4f3-3b9c-45cf-af03-7f2ae4c689b4"
	oldB881Mountain    = "af147bb6-aa46-4fc9-af96-de3740c19fd5"
	oldB881Guildhouse  = "bf29b215-d4f5-4641-97ef-b65d4c463e72"
	oldB881Citadel     = "d410027b-1c22-461e-939d-06a2c851352e"
	oldB881Pendelhaven = "f70e72e1-9abe-485b-9fea-e8b35352f5b3"
	oldB881Quay        = "f71f01bc-caae-426b-a25a-bfbfeb9feb67"
)

func TestOldB881EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB881Cathedral: "Cathedral of Serra", oldB881Tabernacle: "The Tabernacle at Pendrell Vale",
		oldB881Tolaria: "Tolaria", oldB881Mountain: "Mountain Stronghold",
		oldB881Guildhouse: "Adventurers' Guildhouse", oldB881Citadel: "Unholy Citadel",
		oldB881Pendelhaven: "Pendelhaven", oldB881Quay: "Seafarer's Quay",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v; want Full with none", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func oldB881Creature(g *game.Game, owner uuid.UUID, typeLine string, p, tough int, colors ...string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Test " + typeLine, TypeLine: typeLine,
		Power: p, Toughness: tough, Owner: owner, Controller: owner, Colors: colors,
	})
}

func TestOldB881BandsLandsGrantOnlyToTheirColourOfLegend(t *testing.T) {
	for _, tc := range []struct{ oracle, name, color string }{
		{oldB881Cathedral, "Cathedral of Serra", "W"},
		{oldB881Mountain, "Mountain Stronghold", "R"},
		{oldB881Guildhouse, "Adventurers' Guildhouse", "G"},
		{oldB881Citadel, "Unholy Citadel", "B"},
		{oldB881Quay, "Seafarer's Quay", "U"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			legend := oldB881Creature(g, me.ID, "Legendary Creature — Human", 2, 2, tc.color)
			plain := oldB881Creature(g, me.ID, "Creature — Human", 2, 2, tc.color)
			offColor := "G"
			if tc.color == "G" {
				offColor = "R"
			}
			other := oldB881Creature(g, me.ID, "Legendary Creature — Human", 2, 2, offColor)
			theirs := oldB881Creature(g, opp.ID, "Legendary Creature — Human", 2, 2, tc.color)
			land := effectstest.B12Push(g, me.ID, tc.name, "Land", tc.oracle, 0, 0)
			for what, want := range map[string]struct {
				id   uuid.UUID
				gets bool
			}{
				"a legendary creature of its colour": {legend, true},
				"a nonlegendary creature":            {plain, false},
				"a legendary creature of another":    {other, false},
				"an opponent's legendary creature":   {theirs, false},
			} {
				if got := effectstest.HasEffectiveKeyword(t, g, want.id, game.BandsWithOtherLegendary); got != want.gets {
					t.Errorf("%s: has bands with other legendary creatures = %v, want %v", what, got, want.gets)
				}
			}
			if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, land); err != nil {
				t.Fatal(err)
			}
			if effectstest.HasEffectiveKeyword(t, g, legend, game.BandsWithOtherLegendary) {
				t.Error("the grant outlived the land")
			}
		})
	}
}

func TestOldB881TolariaTapsForBlueAndStripsBandingInAnyUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tolaria := effectstest.B12Push(g, me.ID, "Tolaria", "Legendary Land", oldB881Tolaria, 0, 0)
	banded := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Banded Legend", TypeLine: "Legendary Creature — Human", Power: 2, Toughness: 2,
		Owner: opp.ID, Controller: opp.ID, Keywords: []string{game.KeywordBanding, game.BandsWithOtherLegendary, "flying"},
	})
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, tolaria, 0, game.ActivateAbilityParams{
		Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: banded}},
	}); err == nil {
		t.Fatal("Tolaria stripped banding outside an upkeep step")
	}
	effectstest.WalkToUpkeepOfSeat0(t, g)
	effectstest.Pr7Activate(t, g, me.ID, tolaria, 0, game.ActivateAbilityParams{
		Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: banded}},
	})
	if effectstest.HasEffectiveKeyword(t, g, banded, game.KeywordBanding) || effectstest.HasEffectiveKeyword(t, g, banded, game.BandsWithOtherLegendary) {
		t.Error("the creature kept banding or bands with other")
	}
	if !effectstest.HasEffectiveKeyword(t, g, banded, "flying") {
		t.Error("losing banding took flying too")
	}
}

func TestOldB881TolariaAndPendelhavenTapForTheirColour(t *testing.T) {
	for _, tc := range []struct{ oracle, name, line, color string }{
		{oldB881Tolaria, "Tolaria", "Legendary Land", "U"},
		{oldB881Pendelhaven, "Pendelhaven", "Legendary Land", "G"},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		land := effectstest.B12Push(g, me.ID, tc.name, tc.line, tc.oracle, 0, 0)
		effectstest.ActivateManaFor(t, g, me.ID, land, 0, game.ManaAbilityParams{})
		if got := me.ManaPool.CountColor(tc.color); got != 1 {
			t.Errorf("%s: %d %s mana in the pool, want 1", tc.name, got, tc.color)
		}
	}
}

func TestOldB881PendelhavenPumpsOnlyAOneOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	land := effectstest.B12Push(g, me.ID, "Pendelhaven", "Legendary Land", oldB881Pendelhaven, 0, 0)
	small := effectstest.B12Creature(g, me.ID, "Mite", "Creature — Insect", 1, 1)
	big := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, land, 0, game.ActivateAbilityParams{
		Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: big}},
	}); err == nil {
		t.Fatal("a 2/2 was a legal target")
	}
	effectstest.Pr7Activate(t, g, me.ID, land, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: small}},
	})
	if p, tough := effectstest.PtOf(t, g, small); p != 2 || tough != 3 {
		t.Errorf("the 1/1 is %d/%d, want 2/3", p, tough)
	}
}

func TestOldB881TabernacleTaxesEveryCreatureAtItsControllersUpkeep(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B12Push(g, me.ID, "The Tabernacle at Pendrell Vale", "Legendary Land", oldB881Tabernacle, 0, 0)
		mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		effectstest.WalkToUpkeepOfSeat0(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		if pay {
			effectstest.FloatMana(t, g, me, "{G}")
		}
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		if got := g.Battlefield.Contains(mine); got != pay {
			t.Errorf("paid %v: my creature on the battlefield = %v", pay, got)
		}
	}
}

func TestOldB881TabernacleAsksAnOpponentsCreatureOfItsOwnController(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "The Tabernacle at Pendrell Vale", "Legendary Land", oldB881Tabernacle, 0, 0)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, opp.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirs) {
		t.Error("the opponent declined the tax and kept their creature")
	}
}
