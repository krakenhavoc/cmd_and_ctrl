package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_f280_cards_test.go — gap7 batch f280 (#6479).

const f280CritterOracle = "65a5c950-5e53-4560-882a-e574155223f7"

func f280Named(g *game.Game, name string) []game.Card {
	var out []game.Card
	g.WithWriteLock(func() {
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Name == name {
				out = append(out, c)
			}
		}
	})
	return out
}

func TestF280CritterMakesACameraAndAttachesItToItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.PowerUpMain(t, g)
	me := g.Seats[0]
	critter := effectstest.CastPowerUpCreature(t, g, me, "Critter, Behind the Camera", "Legendary Creature — Critter", "{G}{U}{R}", "{G}{U}{R}", f280CritterOracle, 2)
	effectstest.AssistCardSettle(t, g, me.ID, nil, true)
	cams := f280Named(g, "Camera")
	if len(cams) != 1 {
		t.Fatalf("%d Camera tokens, want 1", len(cams))
	}
	cam := cams[0]
	if !cam.IsToken() || !cam.IsArtifact() || !cam.HasSubtype("Equipment") || len(cam.Colors) != 0 {
		t.Errorf("Camera = %+v, want a colorless Equipment artifact token", cam)
	}
	if cam.AttachedTo.ID != critter {
		t.Errorf("the Camera is attached to %s, want Critter", cam.AttachedTo.ID)
	}
}

func f280Table(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.PowerUpMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	critter := effectstest.CastPowerUpCreature(t, g, me, "Critter, Behind the Camera", "Legendary Creature — Critter", "{G}{U}{R}", "{G}{U}{R}", f280CritterOracle, 2)
	effectstest.AssistCardSettle(t, g, me.ID, nil, true)
	cam := f280Named(g, "Camera")[0].InstanceID
	return g, me, opp, critter, cam
}

func TestF280EquippedCreatureCombatDamageExilesAGraveyardCardWithARecordingCounter(t *testing.T) {
	g, me, opp, critter, _ := f280Table(t)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	victim := effectstest.PpGraveyardCard(g, opp, "Divination", "Sorcery", effectstest.SpellControlDivinationOracle)

	// An unequipped creature does nothing.
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Graveyard.Size() != 1 {
		t.Fatalf("graveyard %d, want 1", opp.Graveyard.Size())
	}

	// Equipped Critter exiles it with a recording counter.
	effectstest.DealCombatDamageToPlayer(g, critter, opp.ID, 2)
	effectstest.AssistCardSettle(t, g, me.ID, &game.TargetRef{Kind: game.TargetCard, ID: victim}, true)
	var ok bool
	g.WithWriteLock(func() {
		for _, c := range g.Exile.Cards {
			if c.InstanceID == victim && c.Counters[effects.RecordingCounter] == 1 {
				ok = true
			}
		}
	})
	if !ok {
		t.Errorf("the card is not in exile with a recording counter")
	}
}

func TestF280CritterSacrificesAnEquipmentToCastARecordedCardFree(t *testing.T) {
	g, me, opp, critter, cam := f280Table(t)
	bear := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.PushTop(game.Card{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}",
			Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID,
			Counters: map[string]int{effects.RecordingCounter: 1}})
	})
	// Critter is summoning sick: a later turn.
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToPrecombatMainOf(t, g, 0)
	if err := g.ActivateCatalogAbility(me.ID, critter, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{cam}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(f280Named(g, "Camera")) != 0 {
		t.Errorf("the Camera was not sacrificed")
	}
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("cast the recorded card from exile: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(f280Named(g, "Bear")) != 1 {
		t.Errorf("the Bear did not enter the battlefield")
	}
}
