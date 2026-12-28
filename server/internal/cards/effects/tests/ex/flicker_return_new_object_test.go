package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// flicker_return_new_object_test.go — #9410: "return the exiled card at the
// beginning of the next end step" is about the object that was exiled. A card
// that left exile and was exiled again is a new one (CR 400.7, 603.7c).

const (
	flickerwispReturnOracle = "b23a3d30-6b8e-4aad-890f-db0c3af43ace"
	journeyReturnOracle     = "4a080242-412d-4968-ad57-2667dab977f5"
	cosmicReturnOracle      = "cddccc2a-a76e-48b3-b4dd-dfeab89e1619"
	returnSwordsOracle      = "b1544f21-7e98-461b-aed5-e748b0168c52"
	returnMurderOracle      = "938b4e2c-88d9-4637-bc00-e228920c9a78"
)

func returnTestCreature(g *game.Game, me *game.Player, commander bool) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Test Hero", TypeLine: "Legendary Creature — Elf", ManaCost: "{2}{G}",
		Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID, IsCommander: commander,
	})
}

func castAt(t *testing.T, g *game.Game, name, typeLine, oracle string, target uuid.UUID) {
	t.Helper()
	var targets []game.TargetRef
	if target != uuid.Nil {
		targets = []game.TargetRef{{Kind: game.TargetCard, ID: target}}
	}
	effectstest.CastCatalogSpell(t, g, name, typeLine, oracle, targets)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestFlickerwispDoesNotReturnACommanderExiledAgain(t *testing.T) {
	for _, recast := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		hero := returnTestCreature(g, me, true)
		castAt(t, g, "Flickerwisp", "Creature — Elemental", flickerwispReturnOracle, uuid.Nil)
		effectstest.PickTriggerTarget(t, g, me.ID, hero)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerCommanderReturn(t, g, me.ID, recast)
		if recast {
			if err := g.CastSpell(me.ID, hero, game.CastSpellParams{FromZone: "command"}); err != nil {
				t.Fatal(err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			castAt(t, g, "Swords to Plowshares", "Instant", returnSwordsOracle, hero)
			effectstest.AnswerCommanderReturn(t, g, me.ID, false)
		}
		if !g.Exile.Contains(hero) {
			t.Fatal("the commander is not in exile")
		}
		effectstest.AdvanceTo(t, g, game.StepEnd)
		effectstest.PassPriorityAroundTable(t, g)
		if got := g.Exile.Contains(hero); got != recast {
			t.Errorf("recast and exiled again %v: still in exile = %v, want %v", recast, got, recast)
		}
	}
}

// The same for a card that went to the graveyard and was exiled again, across
// a return with a counter (Otherworldly Journey) and one a replacement set up
// before the card was in exile (Cosmic Intervention).
func TestEndStepReturnIgnoresACardExiledAgain(t *testing.T) {
	for _, c := range []struct {
		name  string
		exile func(*testing.T, *game.Game, uuid.UUID)
	}{
		{"Otherworldly Journey", func(t *testing.T, g *game.Game, id uuid.UUID) {
			castAt(t, g, "Otherworldly Journey", "Instant — Arcane", journeyReturnOracle, id)
		}},
		{"Cosmic Intervention", func(t *testing.T, g *game.Game, id uuid.UUID) {
			castAt(t, g, "Cosmic Intervention", "Instant", cosmicReturnOracle, uuid.Nil)
			castAt(t, g, "Murder", "Instant", returnMurderOracle, id)
		}},
	} {
		for _, again := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			hero := returnTestCreature(g, g.Seats[0], false)
			c.exile(t, g, hero)
			if !g.Exile.Contains(hero) {
				t.Fatalf("%s: the creature is not in exile", c.name)
			}
			if again {
				g.WithWriteLock(func() {
					if err := g.PutCardsIntoGraveyardKeyedForEffect([]uuid.UUID{hero}, game.KeyedTail{}); err != nil {
						t.Fatal(err)
					}
					if err := g.ExileCardForEffect(hero); err != nil {
						t.Fatal(err)
					}
				})
			}
			effectstest.AdvanceTo(t, g, game.StepEnd)
			effectstest.PassPriorityAroundTable(t, g)
			if got := g.Exile.Contains(hero); got != again {
				t.Errorf("%s, exiled again %v: still in exile = %v, want %v", c.name, again, got, again)
			}
		}
	}
}
