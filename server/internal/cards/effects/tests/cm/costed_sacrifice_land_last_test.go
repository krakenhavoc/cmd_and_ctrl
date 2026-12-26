package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// costed_sacrifice_land_last_test.go — tap51 (#8266). When a payment must
// sacrifice something, a land that sacrifices itself for mana ranked
// level with a Treasure or a Lotus Petal, so Archaeological Dig's
// any-colour row was spent for a {U} a Treasure beside it paid, and the
// player lost a land for good. Inside the sacrifice tier a land now
// comes after every noncreature sacrifice; a creature body keeps its
// place behind both (#1242).

const (
	tap51Dig    = "cf438848-da86-4db6-b3b8-4dd8570be3b8"
	tap51Vein   = "616d6013-24f4-4999-9bf3-5b0764e52fa6"
	tap51Temple = "5578cf33-62f5-456c-a58c-f744a25df79b"
	tap51Petal  = "32e5339e-9e4f-46f8-b305-f9d6d3ba8bb5"
)

var (
	tap51DigRow    = [3]string{"Archaeological Dig", "Land", tap51Dig}
	tap51VeinRow   = [3]string{"Crystal Vein", "Land", tap51Vein}
	tap51TempleRow = [3]string{"Svyelunite Temple", "Land", tap51Temple}
	tap51PetalRow  = [3]string{"Lotus Petal", "Artifact", tap51Petal}
	tap51IslandRow = [3]string{"Island", "Basic Land — Island", tap45Island}
)

func tap51Gone(g *game.Game, id uuid.UUID) bool {
	return effectstest.FindBattlefieldCardByID(g, id) == nil
}

func tap51Treasure(g *game.Game, p *game.Player) uuid.UUID {
	var id uuid.UUID
	g.WithWriteLock(func() { id = effectstest.PushToken(g, p.ID, effects.TreasureToken()) })
	return id
}

func tap51Cast(t *testing.T, g *game.Game, p *game.Player, cost string) {
	t.Helper()
	spell := effectstest.HandSpell(p, "Probe Spell", "Sorcery", cost)
	if err := g.CastSpell(p.ID, spell, game.CastSpellParams{AutoTap: true}); err != nil {
		t.Fatalf("%s: %v", cost, err)
	}
}

// Archaeological Dig's "{T}, Sacrifice: Add one mana of any color" and a
// Treasure both pay a {U}; the Treasure is cracked and the land stays.
// On develop the Dig was sacrificed.
func TestAutoTapCracksATreasureBeforeSacrificingALand(t *testing.T) {
	g, p, ids := tap45Board(t, tap51DigRow)
	treasure := tap51Treasure(g, p)
	tap51Cast(t, g, p, "{U}")
	if tap51Gone(g, ids["Archaeological Dig"][0]) {
		t.Error("Archaeological Dig sacrificed for a {U} a Treasure pays")
	}
	if !tap51Gone(g, treasure) {
		t.Error("Treasure kept")
	}
}

// The same with a Lotus Petal, and with an Island paying the first {U}.
func TestAutoTapSacrificesALandAfterAPetal(t *testing.T) {
	g, p, ids := tap45Board(t, tap51DigRow, tap51PetalRow)
	tap51Cast(t, g, p, "{U}")
	if tap51Gone(g, ids["Archaeological Dig"][0]) {
		t.Error("Archaeological Dig sacrificed for a {U} a Lotus Petal pays")
	}
	if !tap51Gone(g, ids["Lotus Petal"][0]) {
		t.Error("Lotus Petal kept")
	}

	g, p, ids = tap45Board(t, tap51DigRow, tap51IslandRow)
	treasure := tap51Treasure(g, p)
	tap51Cast(t, g, p, "{U}{U}")
	if tap51Gone(g, ids["Archaeological Dig"][0]) {
		t.Error("{U}{U}: Archaeological Dig sacrificed beside an Island and a Treasure")
	}
	if !tap51Gone(g, treasure) || !tap45Tapped(g, ids["Island"][0]) {
		t.Error("{U}{U}: want the Island tapped and the Treasure cracked")
	}
}

// Guards. A land is still sacrificed when nothing else pays, and the
// boards where a land's plain row and a Treasure already paid stay as
// they were.
func TestAutoTapLandSacrificeGuards(t *testing.T) {
	g, p, ids := tap45Board(t, tap51DigRow)
	tap51Cast(t, g, p, "{U}")
	if !tap51Gone(g, ids["Archaeological Dig"][0]) {
		t.Error("Archaeological Dig alone: its sacrifice row should pay {U}")
	}

	g, p, ids = tap45Board(t, tap51VeinRow)
	treasure := tap51Treasure(g, p)
	tap51Cast(t, g, p, "{2}")
	if tap51Gone(g, ids["Crystal Vein"][0]) || !tap45Tapped(g, ids["Crystal Vein"][0]) || !tap51Gone(g, treasure) {
		t.Error("Crystal Vein + Treasure, {2}: want the Vein's {C} and the Treasure")
	}

	g, p, ids = tap45Board(t, tap51TempleRow)
	treasure = tap51Treasure(g, p)
	tap51Cast(t, g, p, "{U}{1}")
	if tap51Gone(g, ids["Svyelunite Temple"][0]) || !tap51Gone(g, treasure) {
		t.Error("Svyelunite Temple + Treasure, {U}{1}: want the Temple's {U} and the Treasure")
	}

	// #1242: a creature body is still the last sacrifice. Crystal Vein's
	// {C}{C} pays {2} alone, and the Spawn is kept (#8266 leaves a land
	// against a Spawn to the owner).
	g, p, ids = tap45Board(t, tap51VeinRow)
	var spawn uuid.UUID
	g.WithWriteLock(func() { spawn = effectstest.PushToken(g, p.ID, effects.EldraziSpawnToken()) })
	tap51Cast(t, g, p, "{2}")
	if tap51Gone(g, spawn) {
		t.Error("Crystal Vein + Spawn, {2}: the Spawn was spent")
	}
	if !tap51Gone(g, ids["Crystal Vein"][0]) {
		t.Error("Crystal Vein + Spawn, {2}: want the Vein's {C}{C}")
	}
}
