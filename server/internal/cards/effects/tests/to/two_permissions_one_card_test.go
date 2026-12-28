package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const (
	twoPermissionsForge    = "994bc16d-fdc6-475c-96df-beeb4d5aa03e"
	twoPermissionsElsha    = "da339200-ed26-42e4-b24f-b96bc4daef7c"
	twoPermissionsParagon  = "ecd8d7f4-7b11-4097-afc0-ef3c81edd90c"
	twoPermissionsCrucible = "33c722cf-b4bf-431f-aefd-ee96241a7fbf"
)

// CR 601.3: a player may begin a cast that an effect allows. Elsha lets an
// artifact on top of the library be cast "as though it had flash", so it can
// be cast on an opponent's turn whether or not Mystic Forge, which allows the
// same cast at sorcery speed, came first.
func TestAFlashPermissionIsUsedWhicheverCameFirst(t *testing.T) {
	for _, order := range [][2]string{{twoPermissionsForge, twoPermissionsElsha}, {twoPermissionsElsha, twoPermissionsForge}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMainOf(t, g, 1)
		for _, oracle := range order {
			effectstest.PushCatalogPermanent(g, me.ID, "Library permission", "Artifact", oracle, false)
		}
		card := uuid.New()
		me.Library.PushTop(game.Card{InstanceID: card, Name: "Everflowing Chalice", TypeLine: "Artifact", ManaCost: "{0}", Owner: me.ID, Controller: me.ID})
		for range len(g.Seats) - 1 {
			if err := g.PassPriority(); err != nil {
				t.Fatal(err)
			}
		}
		offered := false
		for _, m := range legal.EnumerateFor(g, me.ID) {
			offered = offered || (m.Type == legal.TypeCastSpell && m.Source == card)
		}
		if !offered {
			t.Errorf("%s first: the cast is not offered on the opponent's turn", order[0])
		}
		if err := g.CastSpell(me.ID, card, game.CastSpellParams{FromZone: "library"}); err != nil {
			t.Errorf("%s first: %v", order[0], err)
		}
	}
}

// Serra Paragon's one use a turn is not spent on a land Crucible of Worlds
// lets its controller play anyway, whichever came first: the player names the
// permission they use (Muldrotha, the Gravetide's ruling), and the one with
// uses to spare costs nothing.
func TestAnUnlimitedPermissionIsUsedBeforeALimitedOne(t *testing.T) {
	for _, order := range [][2]string{{twoPermissionsParagon, twoPermissionsCrucible}, {twoPermissionsCrucible, twoPermissionsParagon}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMainOf(t, g, 0)
		for _, oracle := range order {
			effectstest.PushCatalogPermanent(g, me.ID, "Graveyard permission", "Artifact", oracle, false)
		}
		land := effectstest.Batch01GraveyardCard(me, "Wastes", "Basic Land")
		if err := g.CastSpell(me.ID, land, game.CastSpellParams{FromZone: "graveyard"}); err != nil {
			t.Fatalf("%s first: playing the land: %v", order[0], err)
		}
		creature := effectstest.Batch01GraveyardCard(me, "Memnite", "Artifact Creature — Construct")
		if err := g.CastSpell(me.ID, creature, game.CastSpellParams{FromZone: "graveyard"}); err != nil {
			t.Errorf("%s first: Serra Paragon's use was spent on the land: %v", order[0], err)
		}
		// That was the one use.
		second := effectstest.Batch01GraveyardCard(me, "Ornithopter", "Artifact Creature — Thopter")
		if err := g.CastSpell(me.ID, second, game.CastSpellParams{FromZone: "graveyard"}); err == nil {
			t.Errorf("%s first: Serra Paragon was used twice", order[0])
		}
	}
}
