package testsbr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const callousOppressorOracle = "de14f6a9-1c62-42e9-b174-3e8b1080e0dc"

func TestCallousOppressorIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(callousOppressorOracle)
	if !ok || spec.Name != "Callous Oppressor" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Callous Oppressor: ok %v, spec %+v", ok, spec)
	}
	if len(spec.UntapOptOuts) != 1 {
		t.Errorf("%d untap opt-outs, want 1", len(spec.UntapOptOuts))
	}
}

// callousOppressorEnters casts the Oppressor for the active player, who
// picks seat 1 to choose; seat 1 answers `tribe`. It returns the game, the
// Oppressor, seat 1's Goblin and Elf.
func callousOppressorEnters(t *testing.T, tribe string) (g *game.Game, oppressor, goblin, elf uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	goblin = effectstest.B12Creature(g, opp.ID, "Their Goblin", "Creature — Goblin", 2, 2)
	elf = effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf", 1, 1)
	oppressor = effectstest.CastAndResolveCreature(t, g, "Callous Oppressor", "Creature — Octopus", callousOppressorOracle)
	if len(g.Seats) > 2 {
		effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
	}
	effectstest.AnswerCreatureType(t, g, opp.ID, tribe)
	if c, _ := effectstest.BattlefieldCard(g, oppressor); c.NamedTribe != tribe {
		t.Fatalf("the chosen type is %q, want %q", c.NamedTribe, tribe)
	}
	effectstest.Unsick(g, oppressor)
	return g, oppressor, goblin, elf
}

func TestCallousOppressorAnOpponentChoosesTheType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastAndResolveCreature(t, g, "Callous Oppressor", "Creature — Octopus", callousOppressorOracle)
	if c := effectstest.PendingOfKind(g, game.PendingChoiceCreatureType); c != nil && c.Chooser == me.ID {
		t.Fatal("the Oppressor's controller was asked the creature type")
	}
}

func TestCallousOppressorStealsOnlyCreaturesNotOfTheChosenType(t *testing.T) {
	g, oppressor, goblin, elf := callousOppressorEnters(t, "Goblin")
	me := g.Seats[g.Turn.ActiveSeat]
	if err := g.ActivateCatalogAbility(me.ID, oppressor, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(goblin)}); err == nil {
		t.Fatal("targeted a creature of the chosen type")
	}
	effectstest.B16Activate(t, g, me.ID, oppressor, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(elf)})
	effectstest.PassPriorityAroundTable(t, g)
	if c := callousControllerOf(g, elf); c != me.ID {
		t.Fatalf("the Elf is controlled by %s, want the Oppressor's controller", c)
	}
	// The control lasts only while the Oppressor remains tapped.
	g.WithWriteLock(func() {
		if err := g.UntapTargetForEffect(oppressor); err != nil {
			t.Fatalf("untap: %v", err)
		}
	})
	if c := callousControllerOf(g, elf); c == me.ID {
		t.Error("the control outlasted the Oppressor untapping")
	}
}

// callousControllerOf reads a permanent's controller through a fresh layer
// pass (the control change is a layer-2 effect).
func callousControllerOf(g *game.Game, id uuid.UUID) uuid.UUID {
	var out uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				out = c.Controller
			}
		}
	})
	return out
}
