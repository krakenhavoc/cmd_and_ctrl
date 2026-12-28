package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestCanopyCoverIsNotHexproof: "enchanted creature can't be the target of
// spells or abilities your opponents control" is said by the Aura, so "your"
// is the Aura's controller, and there is no hexproof for Shadowspear to take.
func TestCanopyCoverIsNotHexproof(t *testing.T) {
	const swordsOracle = "b1544f21-7e98-461b-aed5-e748b0168c52"
	table := func(t *testing.T, owner int) (*game.Game, uuid.UUID, func(seat int) error) {
		g := effectstest.NewCatalogGame(t)
		// Seat 1's creature, under the Canopy Cover of seat `owner`.
		bear := effectstest.B12Creature(g, g.Seats[1].ID, "Bear", "Creature — Bear", 2, 2)
		cover := effectstest.B12Push(g, g.Seats[owner].ID, "Canopy Cover", "Enchantment — Aura", effectstest.CanopyCoverOracle, 0, 0)
		g.WithWriteLock(func() {
			if err := g.AttachForEffect(cover, game.TargetRef{Kind: game.TargetCard, ID: bear}); err != nil {
				t.Fatal(err)
			}
		})
		effectstest.ToMain(t, g)
		return g, bear, func(seat int) error {
			p := g.Seats[seat]
			swords := game.Card{InstanceID: uuid.New(), Name: "Swords to Plowshares", TypeLine: "Instant", OracleID: swordsOracle, Owner: p.ID, Controller: p.ID}
			p.Hand.PushTop(swords)
			return g.CastSpell(p.ID, swords.InstanceID, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}})
		}
	}

	t.Run("Shadowspear does not lift it", func(t *testing.T) {
		g, _, swords := table(t, 1)
		me := g.Seats[0]
		spear := effectstest.PushCatalogPermanent(g, me.ID, "Shadowspear", effectstest.EquipTypeLine, effectstest.ShadowspearOracle, false)
		if err := g.ActivateCatalogAbility(me.ID, spear, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatalf("activate Shadowspear: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if err := swords(0); err == nil {
			t.Error("an opponent targeted the enchanted creature after Shadowspear")
		}
	})
	t.Run("the Aura's controller may target it", func(t *testing.T) {
		_, _, swords := table(t, 0)
		if err := swords(0); err != nil {
			t.Errorf("the Aura's controller can't target the creature an opponent controls: %v", err)
		}
	})
	t.Run("the creature's controller may not, as an opponent of the Aura's", func(t *testing.T) {
		_, _, swords := table(t, 0)
		if err := swords(1); err == nil {
			t.Error("an opponent of the Aura's controller targeted the enchanted creature")
		}
	})
}
