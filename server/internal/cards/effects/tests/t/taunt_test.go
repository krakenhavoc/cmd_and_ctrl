package testst

import (
	"errors"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// taunt_test.go — S82 seam forced-attack-on-you (#5458, #5630).

const tauntOracle = "24cf7fad-233b-49fd-b2a1-a29e3e30041c"

func TestTauntIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(tauntOracle)
	if !ok {
		t.Fatal("Taunt is not in the catalog")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("completeness %v with %d caveats, want Full with none", spec.Completeness, len(spec.Caveats))
	}
}

func tauntRecords(g *game.Game) int {
	n := 0
	for _, e := range g.ScopedEffects {
		for _, m := range e.Mods {
			if m.Kind == game.ModAttackPlayerIfAble {
				n++
			}
		}
	}
	return n
}

// CR 508.1d: in a four-player game Taunt at the opponent two seats on
// binds only that opponent's creatures, only in their next turn: the
// opponent in between owes nothing; the target's creature, and one they
// gained after Taunt resolved, must attack Taunt's controller (attacking
// another player or a planeswalker of Taunt's controller is refused); the
// turn after theirs asks nothing.
func TestTauntBindsThatPlayersCreaturesToAttackYouInTheirNextTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, first, target, last := g.Seats[0], g.Seats[1], g.Seats[2], g.Seats[3]
	effectstest.PushVanillaCreature(g, first.ID, "First Bear", 2, 2)
	targetBear := effectstest.PushVanillaCreature(g, target.ID, "Target Bear", 2, 2)
	effectstest.PushVanillaCreature(g, last.ID, "Last Bear", 2, 2)
	effectstest.ToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Taunt", "Sorcery", tauntOracle, []game.TargetRef{{Kind: game.TargetPlayer, ID: target.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	if tauntRecords(g) != 1 {
		t.Fatal("Taunt registered no requirement")
	}
	walker := effectstest.PushGideon(g, me.ID, "Gideon Jura", "7340dbcb-4b26-4038-be8c-a89e76294221", 6)
	late := effectstest.PushVanillaCreature(g, target.ID, "Late Bear", 2, 2)

	effectstest.AdvanceToDeclareAttackersOf(t, g, 1)
	if err := effectstest.LeaveDeclareAttackers(g); err != nil {
		t.Fatalf("the first opponent's empty declaration: %v, want none owed", err)
	}

	effectstest.AdvanceToDeclareAttackersOf(t, g, 2)
	var re *game.AttackRequirementError
	if err := effectstest.LeaveDeclareAttackers(g); !errors.As(err, &re) {
		t.Fatalf("the target's empty declaration = %v, want an attack requirement refusal", err)
	}
	if err := g.DeclareAttacker(targetBear, last.ID); !errors.Is(err, game.ErrAttackRequirement) {
		t.Fatalf("attacking another player instead = %v, want ErrAttackRequirement", err)
	}
	if err := g.DeclareAttacker(targetBear, walker); !errors.Is(err, game.ErrAttackRequirement) {
		t.Fatalf("attacking Taunt's controller's planeswalker instead = %v, want ErrAttackRequirement", err)
	}
	if err := g.DeclareAttacker(targetBear, me.ID); err != nil {
		t.Fatalf("attack Taunt's controller: %v", err)
	}
	if err := effectstest.LeaveDeclareAttackers(g); !errors.Is(err, game.ErrAttackRequirement) {
		t.Fatalf("the late Bear home = %v, want ErrAttackRequirement (the set is read live)", err)
	}
	if err := g.DeclareAttacker(late, me.ID); err != nil {
		t.Fatalf("attack with the late Bear: %v", err)
	}
	if err := effectstest.LeaveDeclareAttackers(g); err != nil {
		t.Fatalf("both Bears at Taunt's controller: %v", err)
	}

	effectstest.AdvanceToDeclareAttackersOf(t, g, 3)
	if err := effectstest.LeaveDeclareAttackers(g); err != nil {
		t.Fatalf("the last opponent's empty declaration: %v", err)
	}
	if n := tauntRecords(g); n != 0 {
		t.Errorf("%d requirement records outlived the target's next turn", n)
	}
}

// Taunt needs a target player: a cast naming none is refused.
func TestTauntNeedsATargetPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMain(t, g)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Taunt", "Sorcery", tauntOracle, nil); err == nil {
		t.Error("Taunt was cast with no target")
	}
}
