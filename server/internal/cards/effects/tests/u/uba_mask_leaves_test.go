package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Each player may play lands and cast spells from among cards they exiled
// with this artifact this turn" is a static ability: it applies only while the
// artifact is on the battlefield (CR 611.3b), and one that has left and come
// back is a new object that exiled nothing (CR 400.7). Shared Fate's is the
// same, with no "this turn", and its ruling says so.
func TestCardsExiledWithAPermanentArePlayedOnlyWhileItIsThere(t *testing.T) {
	for _, c := range []struct{ name, typeLine, oracle string }{
		{"Uba Mask", "Artifact", "766c644c-04fe-4b01-93dd-09a50d78d01f"},
		{"Shared Fate", "Enchantment", "e23bf5fe-e494-473e-8502-606106ee1820"},
	} {
		for _, gone := range []string{"stays", "leaves", "returns"} {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMainOf(t, g, 0)
			source := effectstest.PushCatalogPermanent(g, me.ID, c.name, c.typeLine, c.oracle, false)
			// Shared Fate takes the only opponent's library with a card.
			for _, p := range g.Seats[2:] {
				g.WithWriteLock(func() { p.Library.Cards = nil })
			}
			from := me
			if c.name == "Shared Fate" {
				from = opp
			}
			top := uuid.New()
			from.Library.PushTop(game.Card{InstanceID: top, Name: "Top Card", TypeLine: "Instant", ManaCost: "{0}", Owner: from.ID, Controller: from.ID})
			g.WithWriteLock(func() {
				if err := g.DrawNForEffect(me.ID, 1); err != nil {
					t.Fatalf("draw: %v", err)
				}
			})
			if z := g.FindCardZoneForEffect(top); z == nil || z.Kind != game.ZoneExile {
				t.Fatalf("%s: the card was not exiled", c.name)
			}
			switch gone {
			case "leaves":
				effectstest.LeaveBattlefield(t, g, me.ID, source)
			case "returns":
				effectstest.BounceAndReturnForTest(t, g, source, me.ID)
			}
			err := g.CastSpell(me.ID, top, game.CastSpellParams{FromZone: "exile"})
			if gone == "stays" && err != nil {
				t.Errorf("%s on the battlefield: the exiled card could not be cast: %v", c.name, err)
			}
			if gone != "stays" && err == nil {
				t.Errorf("%s %s: the exiled card was still cast", c.name, gone)
			}
		}
	}
}
