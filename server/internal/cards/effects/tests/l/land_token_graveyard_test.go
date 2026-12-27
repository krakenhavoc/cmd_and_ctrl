package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Land cards" are cards: a land token that dies isn't one (CR 108.2b).
// The same land as a card does trigger each of them.
func TestALandTokenIsNotALandCardPutIntoYourGraveyard(t *testing.T) {
	for _, tc := range []struct{ name, typeLine, oracle string }{
		{"The Gitrog Monster", "Legendary Creature — Frog Horror", effectstest.GitrogMonsterOracle},
		{"Crawling Sensation", "Enchantment", "98441834-7da0-4d9f-88a4-a342a9b2a4c3"},
		{"Sand Scout", "Creature — Human Scout", "ca9f9017-c952-4e89-b284-02396e6be0af"},
		{"Titania, Voice of Gaea", "Legendary Creature — Elemental", "42bccda5-1754-4619-b94f-7a72f934a718"},
		{"Skola Grovedancer", "Enchantment Creature — Satyr Druid", "0e3246ef-e0b4-49bc-a715-b69c4b6be461"},
		{"Yuma, Proud Protector", "Legendary Creature — Human Ranger", "b8a0b967-3b5b-46f5-830b-5c8f1037784a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.E7Main(t, g)
			effectstest.B12Push(g, me.ID, tc.name, tc.typeLine, tc.oracle, 6, 6)

			var token uuid.UUID
			g.WithWriteLock(func() {
				if err := g.CreateTokenForEffect(me.ID, game.Card{Name: "Dune", TypeLine: "Token Land — Desert"}, 1); err != nil {
					t.Fatal(err)
				}
			})
			for _, c := range g.Battlefield.Cards {
				if c.Name == "Dune" {
					token = c.InstanceID
				}
			}
			effectstest.DestroyNow(t, g, token)
			if !effectstest.StackFullyEmpty(g) {
				t.Error("a land token dying triggered it")
			}
			effectstest.PassPriorityAroundTable(t, g)

			card := effectstest.PushCatalogPermanent(g, me.ID, "Dune", "Land — Desert", "", false)
			effectstest.DestroyNow(t, g, card)
			if effectstest.StackFullyEmpty(g) {
				t.Error("a land card dying did not trigger it")
			}
		})
	}
}
