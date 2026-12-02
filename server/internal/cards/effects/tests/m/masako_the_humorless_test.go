package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const masakoOracle = "bb9e77c0-eb94-4bba-9b71-1935be280b75"

func TestMasakoIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(masakoOracle)
	if !ok || spec.Name != "Masako the Humorless" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Masako: ok %v, spec %+v", ok, spec)
	}
	if len(spec.PrintedKeywords) != 1 || spec.PrintedKeywords[0] != "flash" {
		t.Errorf("printed keywords %v, want [flash]", spec.PrintedKeywords)
	}
}

// masakoTable puts an attacking Bear on the active player's side and, on the
// defender's, a tapped Wall; Masako goes to masakoOwner (uuid.Nil: nobody).
// The game ends at declare blockers.
func masakoTable(t *testing.T, masakoFor func(me, opp *game.Player) uuid.UUID) (g *game.Game, defender uuid.UUID, attacker, wall uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	if owner := masakoFor(me, opp); owner != uuid.Nil {
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Masako the Humorless", TypeLine: "Legendary Creature — Human Advisor",
			Colors: []string{"W"}, OracleID: masakoOracle, Power: 2, Toughness: 1, Owner: owner, Controller: owner, Tapped: true,
		})
	}
	attacker = effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	wall = effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4,
		Owner: opp.ID, Controller: opp.ID, Tapped: true,
	})
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	return g, opp.ID, attacker, wall
}

// masakoOffered reports whether the engine's block generator offers `blocker`.
func masakoOffered(g *game.Game, seat, blocker uuid.UUID) bool {
	found := false
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		for _, o := range g.BlockOptionsLocked(seat, 4) {
			for _, d := range o.Blocks {
				if d.Blocker == blocker {
					found = true
				}
			}
		}
	})
	return found
}

func TestMasakoLetsYourTappedCreaturesBlock(t *testing.T) {
	g, def, attacker, wall := masakoTable(t, func(_, opp *game.Player) uuid.UUID { return opp.ID })
	if !masakoOffered(g, def, wall) {
		t.Fatal("a tapped creature was not offered as a blocker under Masako")
	}
	if !g.SeatOwesBlockDecision(def) {
		t.Error("the defender's only creature is tapped but can block: the block decision was not owed")
	}
	if err := g.DeclareBlocker(wall, attacker); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	if c := effectstest.FindBattlefieldCardForTest(g, wall); c == nil || !c.Tapped || len(c.BlockedAttackers()) != 1 {
		t.Errorf("the Wall should block and stay tapped: %+v", c)
	}
}

func TestMasakoWithoutItTappedCreaturesCantBlock(t *testing.T) {
	g, def, _, wall := masakoTable(t, func(*game.Player, *game.Player) uuid.UUID { return uuid.Nil })
	if masakoOffered(g, def, wall) {
		t.Error("a tapped creature was offered as a blocker with no Masako")
	}
	if g.SeatOwesBlockDecision(def) {
		t.Error("a seat whose only creature is tapped owed a block decision")
	}
}

func TestMasakoOnlyHelpsItsController(t *testing.T) {
	g, def, _, wall := masakoTable(t, func(me, _ *game.Player) uuid.UUID { return me.ID })
	if masakoOffered(g, def, wall) {
		t.Error("the attacker's Masako let the defender's tapped creature block")
	}
}

// CR 509.1c: a tapped creature that can block under Masako is "able to
// block", so Mortipede's "all creatures able to block this creature this turn
// do so" binds it.
func TestMasakoTappedCreaturesAreBoundByBlockRequirements(t *testing.T) {
	const mortipedeOracle = "a5122d52-cebc-435b-a077-cc64376d7a86"
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mort := effectstest.ReqCreature(g, me.ID, "Mortipede", mortipedeOracle, 4, 1, "haste")
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Masako the Humorless", TypeLine: "Legendary Creature — Human Advisor",
		Colors: []string{"W"}, OracleID: masakoOracle, Power: 2, Toughness: 1, Owner: opp.ID, Controller: opp.ID, Tapped: true,
	})
	wall := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4,
		Owner: opp.ID, Controller: opp.ID, Tapped: true,
	})
	effectstest.RavB2MustActivate(t, g, me.ID, mort, 0, game.ActivateAbilityParams{}, "C", "C", "G")
	effectstest.ReqToBlockers(t, g, mort)
	effectstest.ReqRefusal(t, g.PassPriority())
	var masako uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.OracleID == masakoOracle {
			masako = c.InstanceID
		}
	}
	if err := effectstest.ReqBlock(t, g, mort, wall, masako); err != nil {
		t.Fatal(err)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatalf("pass with both tapped creatures blocking: %v", err)
	}
}
