package testsav

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestBestowPriceIsTheAuraSpells: PriceCast answers what CastSpell charges
// for a bestowed cast. The spell is an Aura and not a creature as it is priced
// (CR 702.103b, 702.103d), so an Aura discount and a noncreature tax apply and
// a creature discount does not.
func TestBestowPriceIsTheAuraSpells(t *testing.T) {
	const satyrOracle = "aedcd2fb-813a-4915-b7b9-ac7479863462"
	for _, tc := range []struct {
		name, typeLine, oracle string
		seat, want             int
	}{
		{"nothing", "", "", 0, 5},
		{"Transcendent Envoy", "Enchantment Creature — Griffin", "f08f7814-4585-41dd-b82e-ed2ef5e24242", 0, 4},
		{"Thalia, Guardian of Thraben", "Legendary Creature — Human Soldier", "9b7f1d05-707c-4ed3-9f0e-8ced1232c2ee", 1, 6},
		{"Goreclaw, Terror of Qal Sisma", "Legendary Creature — Bear", "befb211f-37ca-4083-98d4-9ff1f28be3f2", 0, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			if tc.oracle != "" {
				effectstest.B12Push(g, g.Seats[tc.seat].ID, tc.name, tc.typeLine, tc.oracle, 2, 2)
			}
			bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
			card := game.Card{
				InstanceID: uuid.New(), Name: "Boon Satyr", TypeLine: "Enchantment Creature — Satyr",
				OracleID: satyrOracle, ManaCost: "{1}{G}{G}", Colors: []string{"G"}, Power: 4, Toughness: 2,
				Owner: me.ID, Controller: me.ID,
			}
			me.Hand.PushTop(card)
			effectstest.ToMain(t, g)
			params := game.CastSpellParams{
				Strict: true, AlternativeCost: game.BestowKey,
				Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
			}
			price, err := g.PriceCast(me.ID, card, params)
			if err != nil {
				t.Fatalf("PriceCast: %v", err)
			}
			if got := price.Total.ManaValue(); got != tc.want {
				t.Errorf("PriceCast says %d mana, want %d", got, tc.want)
			}
			// The charge itself: one short of the price is refused, the price
			// exactly is taken.
			addGreen := func(n int) {
				for range n {
					effectstest.B06AddMana(me, "G")
				}
			}
			addGreen(tc.want - 1)
			if err := g.CastSpell(me.ID, card.InstanceID, params); err == nil {
				t.Fatalf("cast for %d mana", tc.want-1)
			}
			addGreen(1)
			if err := g.CastSpell(me.ID, card.InstanceID, params); err != nil {
				t.Fatalf("cast for %d mana: %v", tc.want, err)
			}
		})
	}
}
