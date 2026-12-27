package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Guardian Project's "if" is an intervening one: it is checked again as the
// ability resolves (CR 603.4). Its rulings: a creature put into your
// graveyard in response shares its name with itself there, and a second
// creature of the name arriving in response does too, so neither draws.
func TestGuardianProjectChecksTheNameAgainAsItResolves(t *testing.T) {
	setup := func(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		project := effectstest.PushCatalogPermanent(g, me.ID, "Guardian Project", "Enchantment", effectstest.B02GuardianProjectOracle, false)
		bear := effectstest.CastFromHand(t, g, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, game.CastSpellParams{})
		for i := 0; i < 8 && effectstest.TriggerOnStack(g, project) == nil; i++ {
			if err := g.PassPriority(); err != nil {
				t.Fatal(err)
			}
		}
		if effectstest.TriggerOnStack(g, project) == nil {
			t.Fatal("the entry never triggered")
		}
		return g, me, bear
	}
	drawn := func(t *testing.T, g *game.Game, me *game.Player) int {
		before := me.Hand.Size()
		effectstest.PassPriorityAroundTable(t, g)
		return me.Hand.Size() - before
	}

	t.Run("nothing changes: a card", func(t *testing.T) {
		g, me, _ := setup(t)
		if got := drawn(t, g, me); got != 1 {
			t.Errorf("drew %d, want 1", got)
		}
	})
	t.Run("the creature dies in response: no card", func(t *testing.T) {
		g, me, bear := setup(t)
		effectstest.CastFromHandForTest(t, g, me, "Lightning Bolt", "Instant", "", effectstest.LightningBoltOracle,
			game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}})
		if got := drawn(t, g, me); got != 0 {
			t.Errorf("drew %d with the creature's own card in the graveyard, want 0", got)
		}
	})
	t.Run("the creature is bounced in response: a card", func(t *testing.T) {
		g, me, bear := setup(t)
		g.WithWriteLock(func() {
			if err := (effects.BounceToHand{Target: bear}).Apply(effects.NewContext(g, &game.StackItem{Controller: me.ID})); err != nil {
				t.Fatal(err)
			}
		})
		if got := drawn(t, g, me); got != 1 {
			t.Errorf("drew %d, want 1: nothing shares its name", got)
		}
	})
	t.Run("a second of the name arrives in response: no card for the first", func(t *testing.T) {
		g, me, _ := setup(t)
		effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		if got := drawn(t, g, me); got != 0 {
			t.Errorf("drew %d with another Bear under your control, want 0", got)
		}
	})
}
