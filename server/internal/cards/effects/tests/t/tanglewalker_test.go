package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const tanglewalkerOracle = "00e9c357-5d0b-45cc-a5fd-70ac1f327d28"

func TestTanglewalkerIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(tanglewalkerOracle)
	if !ok || spec.Name != "Tanglewalker" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Tanglewalker: ok %v, spec %+v", ok, spec)
	}
}

// tanglewalkerTable sets up Tanglewalker and a Bear on the active player's
// side, an opposing blocker, and (when artifactLand) an artifact land, or a
// plain land and a plain artifact, on the defender's side. It returns the game,
// Tanglewalker, the Bear and the blocker, with both attacking the defender and
// the game at declare blockers.
func tanglewalkerTable(t *testing.T, artifactLand bool) (*game.Game, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	walker := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Tanglewalker", TypeLine: "Creature — Dryad", Colors: []string{"G"},
		OracleID: tanglewalkerOracle, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Wall", 0, 4)
	if artifactLand {
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Seat of the Synod", TypeLine: "Artifact Land", Owner: opp.ID, Controller: opp.ID,
		})
	} else {
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Island", TypeLine: "Basic Land — Island", Owner: opp.ID, Controller: opp.ID,
		})
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Sol Ring", TypeLine: "Artifact", Owner: opp.ID, Controller: opp.ID,
		})
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, a := range []uuid.UUID{walker, bear} {
		if err := g.DeclareAttacker(a, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	return g, walker, bear, blocker
}

func TestTanglewalkerCreaturesCantBeBlockedWhileDefenderHasAnArtifactLand(t *testing.T) {
	g, walker, bear, blocker := tanglewalkerTable(t, true)
	if err := g.DeclareBlocker(blocker, bear); err == nil {
		t.Error("another creature you control was blocked while the defender controls an artifact land")
	}
	if err := g.DeclareBlocker(blocker, walker); err == nil {
		t.Error("Tanglewalker itself was blocked while the defender controls an artifact land")
	}
}

func TestTanglewalkerNeedsOnePermanentThatIsBothArtifactAndLand(t *testing.T) {
	g, _, bear, blocker := tanglewalkerTable(t, false)
	if err := g.DeclareBlocker(blocker, bear); err != nil {
		t.Errorf("a land and a separate artifact made the creature unblockable: %v", err)
	}
}

func TestTanglewalkerDoesNotProtectOpponentsCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	// The defender controls Tanglewalker; the attacker controls the artifact land.
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Tanglewalker", TypeLine: "Creature — Dryad", Colors: []string{"G"},
		OracleID: tanglewalkerOracle, Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID,
	})
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Seat of the Synod", TypeLine: "Artifact Land", Owner: opp.ID, Controller: opp.ID,
	})
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Wall", 0, 4)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(blocker, bear); err != nil {
		t.Errorf("an opponent's Tanglewalker made my creature unblockable: %v", err)
	}
}
