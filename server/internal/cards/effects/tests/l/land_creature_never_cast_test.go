package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 305.9: "If an object is both a land and another card type, it can be
// played only as a land. It can't be cast as a spell." So "you may cast
// creature spells from the top of your library" opens nothing for a Dryad
// Arbor, which is a creature card and never a creature spell.
func TestCastCreaturesFromTheTopDoesNotPlayALandCreature(t *testing.T) {
	for _, c := range []struct{ name, typeLine, oracle string }{
		{"Vizier of the Menagerie", "Creature — Snake Cleric", "4f890d42-e4f1-4eed-aa6c-718865de8927"},
		{"Garruk's Horde", "Creature — Beast", "b9da511e-a57f-43c2-aa97-902f3b4c55fb"},
		{"Elven Chorus", "Enchantment", "4d5df2d9-06bf-4bec-9be0-dabe75a858fb"},
		{"Eladamri, Korvecdal", "Legendary Creature — Elf Warrior", "9aff3d55-e25d-4f06-a783-c3aa9eb9fd50"},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMainOf(t, g, 0)
		effectstest.PushCatalogPermanent(g, me.ID, c.name, c.typeLine, c.oracle, false)
		arbor := effectstest.TopLibraryCard(me, "Dryad Arbor", "Land Creature — Forest Dryad")
		if landPlayOffered(g, me.ID, arbor) {
			t.Errorf("%s: Dryad Arbor is offered as a land play", c.name)
		}
		if err := g.CastSpell(me.ID, arbor, game.CastSpellParams{FromZone: "library"}); err == nil {
			t.Errorf("%s: Dryad Arbor was played from the top of the library", c.name)
		}
		if g.Battlefield.Contains(arbor) {
			t.Errorf("%s: Dryad Arbor is on the battlefield", c.name)
		}
		// The same permission still opens a creature spell.
		creature := effectstest.TopLibraryCard(me, "Memnite", "Artifact Creature — Construct")
		if err := g.CastSpell(me.ID, creature, game.CastSpellParams{FromZone: "library"}); err != nil {
			t.Errorf("%s: casting a creature spell from the top: %v", c.name, err)
		}
	}
}
