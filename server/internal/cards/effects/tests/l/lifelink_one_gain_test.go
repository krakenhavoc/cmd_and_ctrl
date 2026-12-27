package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// lifelink_one_gain_test.go: a source with lifelink that deals damage to
// several creatures and players at the same time causes ONE life gain
// (CR 119.9: "whenever a source causes a player to gain life"); only
// several sources cause several (CR 702.15e).

const (
	angelOfVitalityOracle = "635fe908-6f58-4c9e-ac55-0775a7c6f278"
	arabellaOracle        = "7c4bbb1b-29c4-4e06-aed0-b361293a585b"
)

func lifelinkPridemate(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.B12Push(g, owner, "Ajani's Pridemate", "Creature — Cat Soldier", effectstest.B24AjanisPridemateOracle, 2, 2)
}

func lifelinkCounters(t *testing.T, g *game.Game, id uuid.UUID, want int, when string) {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.B12Counter(t, g, id, "+1/+1"); got != want {
		t.Errorf("%s: Ajani's Pridemate has %d +1/+1 counters, want %d", when, got, want)
	}
}

// A trampler's damage to its blocker and to the player is one gain.
func TestLifelinkTramplerGainsLifeOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mate := lifelinkPridemate(g, me.ID)
	// "That much life plus 1" applies once to the one gain.
	effectstest.B12Push(g, me.ID, "Angel of Vitality", "Creature — Angel", angelOfVitalityOracle, 2, 2)
	atk := effectstest.Pr7bCreature(g, me.ID, "Trampler", 6, "", nil, "lifelink", "trample")
	blk := effectstest.Pr7bCreature(g, opp.ID, "Blocker", 1, "", nil)
	mine, theirs := me.Life, opp.Life

	effectstest.Pr7aBlockedCombat(t, g, opp.ID, atk, blk)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	if opp.Life != theirs-2 {
		t.Fatalf("trample dealt %d to the player, want 2", theirs-opp.Life)
	}
	if got := me.Life - mine; got != 7 {
		t.Errorf("gained %d life, want 7 (6 damage, plus 1 once)", got)
	}
	lifelinkCounters(t, g, mate, 1, "one trampler, two recipients")
}

// Blocked by two creatures, the division comes from a prompt.
func TestLifelinkAttackerBlockedByTwoGainsLifeOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mate := lifelinkPridemate(g, me.ID)
	atk := effectstest.Pr7bCreature(g, me.ID, "Attacker", 6, "", nil, "lifelink")
	b1 := effectstest.Pr7bCreature(g, opp.ID, "Blocker", 0, "", nil)
	b2 := effectstest.Pr7bCreature(g, opp.ID, "Blocker", 0, "", nil)
	mine := me.Life

	effectstest.Pr7aBlockedCombat(t, g, opp.ID, atk, b1)
	if err := g.DeclareBlocker(b2, atk); err != nil {
		t.Fatal(err)
	}
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	var c *game.PendingChoice
	for _, p := range g.PendingChoices {
		if p != nil && p.Kind == game.PendingChoiceDamageAssignment {
			c = p
		}
	}
	if c == nil {
		t.Fatal("no damage assignment prompt")
	}
	if err := g.ResolveDamageAssignment(c.ID, me.ID, []game.DamageAssignmentEntry{{BlockerID: b1, Amount: 4}, {BlockerID: b2, Amount: 2}}, 0); err != nil {
		t.Fatal(err)
	}
	if got := me.Life - mine; got != 6 {
		t.Errorf("gained %d life, want 6", got)
	}
	lifelinkCounters(t, g, mate, 1, "one attacker, two blockers")
}

// Two sources are two gains, even in the same combat damage step.
func TestTwoLifelinkAttackersGainLifeTwice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mate := lifelinkPridemate(g, me.ID)
	a := effectstest.Pr7bCreature(g, me.ID, "A", 2, "", nil, "lifelink")
	b := effectstest.Pr7bCreature(g, me.ID, "B", 3, "", nil, "lifelink")
	mine := me.Life
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	if got := me.Life - mine; got != 5 {
		t.Errorf("gained %d life, want 5", got)
	}
	lifelinkCounters(t, g, mate, 2, "two attackers")
}

// "It deals X damage to each opponent" is one gain for a lifelink source.
func TestLifelinkDamageToEachOpponentGainsLifeOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mate := lifelinkPridemate(g, me.ID)
	doll := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Arabella, Abandoned Doll", TypeLine: "Legendary Artifact Creature — Toy",
		OracleID: arabellaOracle, Power: 1, Toughness: 3, Keywords: []string{"lifelink"}})
	mine, theirs := me.Life, opp.Life
	effectstest.DeclareAttack(t, g, opp.ID, doll)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != theirs-2 {
		t.Fatalf("Arabella dealt %d to the opponent, want 2", theirs-opp.Life)
	}
	// 2 damage to each of three opponents, and the printed "you gain X life".
	if want := 2*(len(g.Seats)-1) + 2; me.Life-mine != want {
		t.Errorf("gained %d life, want %d", me.Life-mine, want)
	}
	lifelinkCounters(t, g, mate, 2, "one gain from lifelink, one from \"you gain X life\"")
}
