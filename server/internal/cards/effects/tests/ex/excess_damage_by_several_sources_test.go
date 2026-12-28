package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// excess_damage_by_several_sources_test.go — "whenever a creature is dealt
// excess damage" is one trigger for the whole excess, however many sources
// deal the damage at once. Aegar's and Toralf's rulings: "A creature has been
// dealt excess damage if one or more sources deal more damage to it than the
// minimum amount of damage required to be lethal damage."

const (
	excessTogetherBand   = "a8631e87-bfc3-463b-bdd1-974ea1d79ae4"
	excessTogetherToralf = "fffcb71f-e802-436e-917d-eaa6607ab74f"
	excessTogetherAegar  = "592d847e-e3f3-425d-89f9-01ab533ad581"
)

func excessTogetherGiant(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.ApaPush(g, owner, owner, game.Card{Name: "Giant", TypeLine: "Creature — Giant", Power: 4, Toughness: 4})
}

// Two 4/4 Giants block a 3/3: 8 damage in one combat damage step, one draw.
func TestAegarDrawsOneCardWhenTwoGiantsBlockOneAttacker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	atk, aegar := g.Seats[0], g.Seats[1]
	effectstest.ApaPush(g, aegar.ID, aegar.ID, game.Card{Name: "Aegar, the Freezing Flame", TypeLine: "Legendary Creature — Giant Wizard", OracleID: excessTogetherAegar, Power: 3, Toughness: 3})
	b1, b2 := excessTogetherGiant(g, aegar.ID), excessTogetherGiant(g, aegar.ID)
	attacker := effectstest.ApaPush(g, atk.ID, atk.ID, game.Card{Name: "Attacker", TypeLine: "Creature — Bear", Power: 3, Toughness: 3})

	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, aegar.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{b1: attacker, b2: attacker})
	hand := aegar.Hand.Size()
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.B26AnswerDamageAssignments(t, g)
	effectstest.PassPriorityAroundTable(t, g)

	if got := aegar.Hand.Size() - hand; got != 1 {
		t.Errorf("Aegar drew %d cards, want 1: the attacker was dealt excess damage once", got)
	}
}

// Band Together: two 4/4s deal 8 to a 3/3 at once. Toralf deals the whole
// excess, 5, to one target.
func TestToralfDealsTheWholeExcessOfTwoSourcesOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Toralf, God of Fury", TypeLine: "Legendary Creature — God", OracleID: excessTogetherToralf, Power: 5, Toughness: 4})
	g1, g2 := excessTogetherGiant(g, me.ID), excessTogetherGiant(g, me.ID)
	victim := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Victim", TypeLine: "Creature — Bear", Power: 3, Toughness: 3})
	life := opp.Life

	effectstest.CastCatalogSpell(t, g, "Band Together", "Instant", excessTogetherBand, []game.TargetRef{
		{Kind: game.TargetCard, ID: g1}, {Kind: game.TargetCard, ID: g2}, {Kind: game.TargetCard, ID: victim},
	})
	effectstest.PassPriorityAroundTable(t, g)

	prompts := 0
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePickTarget {
			prompts++
		}
	}
	if prompts != 1 {
		t.Fatalf("Toralf's target prompts = %d, want 1", prompts)
	}
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := life - opp.Life; got != 5 {
		t.Errorf("Toralf dealt %d, want 5 (8 damage to a 3/3)", got)
	}
}

// Band Together again: Fall of Cair Andros triggers once for the 3/3, with X
// the whole excess.
func TestFallOfCairAndrosTriggersOnceForTwoSourcesTogether(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Fall of Cair Andros", "Enchantment", effectstest.FallOfCairOracle, false)
	g1, g2 := excessTogetherGiant(g, me.ID), excessTogetherGiant(g, me.ID)
	victim := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Victim", TypeLine: "Creature — Bear", Power: 3, Toughness: 3})

	effectstest.CastCatalogSpell(t, g, "Band Together", "Instant", excessTogetherBand, []game.TargetRef{
		{Kind: game.TargetCard, ID: g1}, {Kind: game.TargetCard, ID: g2}, {Kind: game.TargetCard, ID: victim},
	})
	effectstest.PassPriorityAroundTable(t, g)
	army := effectstest.ArmyOf(t, g, me.ID).InstanceID
	if got := effectstest.CountersOn(g, army, game.CounterPlusOne); got != 5 {
		t.Errorf("the Army has %d counters, want 5 (8 damage to a 3/3)", got)
	}
	// One placement on the Army for each trigger that resolved.
	placed := 0
	for _, ev := range g.Events {
		if ev.Kind == game.EventCounterPlaced && (ev.CardID == army || ev.Target == army) {
			placed++
		}
	}
	if placed != 1 {
		t.Errorf("Fall of Cair Andros amassed %d times, want 1", placed)
	}
}
