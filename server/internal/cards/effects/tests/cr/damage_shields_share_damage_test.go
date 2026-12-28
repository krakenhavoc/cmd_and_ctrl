package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// damage_shields_share_damage_test.go — #9708, CR 615.7: two charged
// shields that meet one damage step are not both spent on one attacker.

const (
	shareHealingSalve = "8da8644c-75a1-4fe9-8e94-900d948d631c"
	shareNomadsEnKor  = "b8d395a3-0bfe-45c3-bb3a-820d4f235b88"
)

// throughCombatDamage walks to the end of combat, dividing every shield in
// the engine's order.
func throughCombatDamage(t *testing.T, g *game.Game) {
	t.Helper()
	for range 40 {
		if c := effectstest.LatestChoiceOfKind(g, game.PendingChoiceDivideShield); c != nil {
			if err := g.ResolveDivideShield(c.ID, c.Chooser, game.DefaultShieldDivision(c.DivideShield)); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if c := effectstest.LatestChoiceOfKind(g, game.PendingChoiceReplacementOrder); c != nil {
			if err := g.ResolveReplacementOrder(c.ID, c.Chooser, c.ReplacementEffectIDs); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if c := effectstest.LatestChoiceOfKind(g, game.PendingChoiceDamageAssignment); c != nil {
			split := []game.DamageAssignmentEntry{}
			for i, id := range c.DamageAssignment.BlockerIDs {
				split = append(split, game.DamageAssignmentEntry{BlockerID: id, Amount: max(0, 1-i)})
			}
			if err := g.ResolveDamageAssignment(c.ID, c.Chooser, split, 0); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if g.Turn.Step == game.StepEndCombat {
			return
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	t.Fatal("combat never ended")
}

// "Prevent the next 3 damage that would be dealt to any target this turn",
// twice, against two attackers with 3 power.
func TestTwoHealingSalvesStopTwoAttackers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[1], g.Seats[0]
	a := effectstest.Pr7Creature(g, opp.ID, "Ogre", 3, "R")
	b := effectstest.Pr7Creature(g, opp.ID, "Bear", 3, "G")
	effectstest.AdvanceToMain(t, g)
	for range 2 {
		salve := game.NewCard("Healing Salve", me.ID)
		salve.TypeLine, salve.OracleID = "Instant", shareHealingSalve
		me.Hand.PushTop(salve)
		if err := g.CastSpell(me.ID, salve.InstanceID, game.CastSpellParams{Modes: []int{1}, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	life := me.Life
	effectstest.DeclareAttack(t, g, me.ID, a, b)
	throughCombatDamage(t, g)
	if me.Life != life {
		t.Errorf("life %d, want %d", me.Life, life)
	}
}

// "{0}: The next 1 damage that would be dealt to this creature this turn is
// dealt to target creature you control instead", twice, against two 1/1
// blockers.
func TestNomadsEnKorTwiceSurvivesTwoBlockers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	nomads := effectstest.B21Push(g, me.ID, "Nomads en-Kor", "Creature — Kor Nomad Soldier", shareNomadsEnKor, 1, 1, "W")
	wall := effectstest.B12Creature(g, me.ID, "Wall", "Creature — Wall", 0, 7)
	x := effectstest.B12Creature(g, opp.ID, "X", "Creature — Rat", 1, 1)
	y := effectstest.B12Creature(g, opp.ID, "Y", "Creature — Rat", 1, 1)
	effectstest.DeclareAttack(t, g, opp.ID, nomads)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	for _, id := range []uuid.UUID{x, y} {
		if err := g.DeclareBlocker(id, nomads); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.FinishBlockDeclarations(t, g)
	for range 2 {
		if err := g.ActivateCatalogAbility(me.ID, nomads, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: wall}}, Strict: true}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	throughCombatDamage(t, g)
	if !g.Battlefield.Contains(nomads) || effectstest.Pr6Marked(g, wall) != 2 {
		t.Errorf("Nomads alive %v (want true), Wall damage %d (want 2)", g.Battlefield.Contains(nomads), effectstest.Pr6Marked(g, wall))
	}
}
