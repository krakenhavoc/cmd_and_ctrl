package testsms

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const norinTheWaryOracle = "b8b51a29-a2be-4b97-a73c-ea512d3d5622"

func norinTheWaryPush(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.B12Push(g, owner, "Norin the Wary", "Legendary Creature — Human Warrior", norinTheWaryOracle, 2, 1)
}

// norinTheWaryOnBattlefield lists the Norins on the battlefield, by object.
func norinTheWaryOnBattlefield(g *game.Game) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.OracleID == norinTheWaryOracle {
			out = append(out, c)
		}
	}
	return out
}

func norinTheWaryReturnsAtEndStep(t *testing.T, g *game.Game, owner uuid.UUID) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	back := norinTheWaryOnBattlefield(g)
	if len(back) != 1 {
		t.Fatalf("%d Norins on the battlefield after the end step, want 1", len(back))
	}
	if got := effectstest.ControllerOf(t, g, back[0].InstanceID); got != owner {
		t.Errorf("Norin returned under %v, want its owner %v", got, owner)
	}
	if g.Exile.Contains(back[0].InstanceID) {
		t.Error("Norin is still in exile")
	}
}

func TestNorinTheWaryIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(norinTheWaryOracle)
	if !ok || spec.Name != "Norin the Wary" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registered=%v name=%q completeness=%s caveats=%v", ok, spec.Name, spec.Completeness, spec.Caveats)
	}
}

func TestNorinTheWaryIsExiledWhenAPlayerCastsASpellAndReturnsAtTheEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	norin := norinTheWaryPush(g, me.ID)
	effectstest.CastCatalogSpell(t, g, "Plain Instant", "Instant", "bbbbbbbb-0000-0000-0000-00000000b8b5", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(norin) {
		t.Fatal("Norin is still on the battlefield after a spell was cast")
	}
	if !g.Exile.Contains(norin) {
		t.Fatal("Norin did not go to exile")
	}
	norinTheWaryReturnsAtEndStep(t, g, me.ID)
}

func TestNorinTheWaryIsExiledWhenAnotherPlayersCreatureAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	// Norin is the defending player's: "a creature attacks" is any creature.
	norin := norinTheWaryPush(g, opp.ID)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	if effectstest.TriggerOnStack(g, norin) == nil && len(g.PendingTriggers) == 0 {
		t.Fatal("no Norin trigger after a creature attacked")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(norin) || !g.Exile.Contains(norin) {
		t.Fatal("Norin was not exiled when a creature attacked")
	}
	norinTheWaryReturnsAtEndStep(t, g, opp.ID)
}

// Two attackers trigger it twice; the first instance exiles Norin and the
// second finds it gone (CR 400.7), so only one return is scheduled.
func TestNorinTheWaryTwoAttackersExileItOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	norin := norinTheWaryPush(g, me.ID)
	bear := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, norin, bear)
	if n := effectstest.TriggersOnStackFrom(g, norin); n != 2 {
		t.Fatalf("%d Norin triggers on the stack after two attackers, want 2", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(norin) || !g.Exile.Contains(norin) {
		t.Fatal("Norin was not exiled when it and another creature attacked")
	}
	returns := 0
	for _, d := range g.DelayedTriggers {
		if d != nil && d.Label == "Norin the Wary — return Norin the Wary" {
			returns++
		}
	}
	if returns != 1 {
		t.Errorf("%d delayed returns scheduled, want 1", returns)
	}
	norinTheWaryReturnsAtEndStep(t, g, me.ID)
}

// "Under its owner's control": a Norin someone else has taken comes back
// to the player who owns it.
func TestNorinTheWaryReturnsUnderItsOwnersControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	norin := norinTheWaryPush(g, opp.ID)
	if !g.GainControlForEffect(uuid.New(), norin, me.ID, game.IndefiniteDuration(), "test — take Norin") {
		t.Fatal("gaining control of Norin registered nothing")
	}
	if got := effectstest.ControllerOf(t, g, norin); got != me.ID {
		t.Fatalf("Norin is controlled by %v before the spell, want %v", got, me.ID)
	}
	effectstest.CastCatalogSpell(t, g, "Plain Instant", "Instant", "bbbbbbbb-0000-0000-0000-00000000b8b6", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(norin) {
		t.Fatal("Norin is still on the battlefield after a spell was cast")
	}
	norinTheWaryReturnsAtEndStep(t, g, opp.ID)
}
