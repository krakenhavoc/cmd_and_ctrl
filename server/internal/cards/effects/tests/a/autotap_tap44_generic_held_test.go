package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap44_generic_held_test.go — tap44: a held card whose cost is
// generic mana alone was never judged, because any mana pays it. Beside
// Eldrazi Temple that is not so: its {C}{C} pays only a colourless
// Eldrazi spell. With the Temple and two Islands, a {1}{U} spell was paid
// with the Temple's {C} and an Island, and a held Eldrazi Mimic {2} was
// stranded; the two Islands pay the {1}{U} and leave the Temple's two for
// the Mimic.

const (
	tap44TempleOracle    = "7fab8d65-af51-47d3-8f10-2676bf6e8ba3"
	tap44MimicOracle     = "cddb3ec4-01a2-4f4d-a690-3486c73c3df8"
	tap44MindStoneOracle = "c97361b5-af16-4a7b-af85-a429dbaf4ad2"
)

// tap44TempleBoard seats Eldrazi Temple and two Islands in seat 0's main
// phase, with a {1}{U} sorcery in hand.
func tap44TempleBoard(t *testing.T) (g *game.Game, me *game.Player, temple uuid.UUID, islands []uuid.UUID, spell uuid.UUID) {
	t.Helper()
	g, me, _ = effectstest.SpendTable(t)
	temple = effectstest.PushCatalogPermanent(g, me.ID, "Eldrazi Temple", "Land", tap44TempleOracle, false)
	for i := 0; i < 2; i++ {
		islands = append(islands, effectstest.PushCatalogPermanent(g, me.ID, "Island", "Basic Land — Island", "", false))
	}
	spell = effectstest.HandSpell(me, "Think It Over", "Sorcery", "{1}{U}")
	return g, me, temple, islands, spell
}

func tap44Held(me *game.Player, name, typeLine, oracle, cost string) uuid.UUID {
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, ManaCost: cost,
		Power: 3, Toughness: 2, Owner: me.ID, Controller: me.ID})
	return id
}

func tap44Cast(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID, what string) {
	t.Helper()
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("%s: %v", what, err)
	}
}

// The Islands pay the {1}{U}, and the Temple's {C}{C} then casts the held
// Mimic.
func TestAutoTapKeepsEldraziTempleForAHeldGenericEldrazi(t *testing.T) {
	g, me, temple, islands, spell := tap44TempleBoard(t)
	mimic := tap44Held(me, "Eldrazi Mimic", "Creature — Eldrazi", tap44MimicOracle, "{2}")
	tap44Cast(t, g, me, spell, "the {1}{U} sorcery")
	assertTapped(t, g, temple, false, "Eldrazi Temple")
	for _, id := range islands {
		assertTapped(t, g, id, true, "an Island")
	}
	effectstest.ResolveTopOfStack(t, g)
	tap44Cast(t, g, me, mimic, "Eldrazi Mimic after the sorcery")
}

// Guard: a held colourless card the Temple's {C}{C} can't pay for (Mind
// Stone is no Eldrazi) is still not judged, so the Temple's {C} pays as
// before and an Island is kept.
func TestAutoTapStillSpendsTheTemplesColorlessBesideAHeldNonEldrazi(t *testing.T) {
	g, me, temple, islands, spell := tap44TempleBoard(t)
	tap44Held(me, "Mind Stone", "Artifact", tap44MindStoneOracle, "{2}")
	tap44Cast(t, g, me, spell, "the {1}{U} sorcery")
	assertTapped(t, g, temple, true, "Eldrazi Temple")
	untapped := 0
	for _, id := range islands {
		if c, ok := effectstest.BattlefieldCard(g, id); ok && !c.Tapped {
			untapped++
		}
	}
	if untapped != 1 {
		t.Errorf("%d Islands untapped, want 1", untapped)
	}
}

// Guard: nothing held, the same.
func TestAutoTapStillSpendsTheTemplesColorlessWithNothingHeld(t *testing.T) {
	g, me, temple, _, spell := tap44TempleBoard(t)
	tap44Cast(t, g, me, spell, "the {1}{U} sorcery")
	assertTapped(t, g, temple, true, "Eldrazi Temple")
}
