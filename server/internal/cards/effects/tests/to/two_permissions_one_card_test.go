package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const (
	twoPermissionsForge = "994bc16d-fdc6-475c-96df-beeb4d5aa03e"
	twoPermissionsElsha = "da339200-ed26-42e4-b24f-b96bc4daef7c"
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
