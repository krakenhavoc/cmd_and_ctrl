package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// selvalaTriggered casts a creature with Selvala and `incumbent` (its
// power) on the battlefield, both seat 1's, and passes until the creature
// has entered and Selvala's trigger waits on the stack.
func selvalaTriggered(t *testing.T, power, incumbent int) (g *game.Game, caster *game.Player, entered, other uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	caster = g.Seats[0]
	owner := g.Seats[1]
	effectstest.PushDiesCreatureForTest(g, owner.ID, "Selvala, Heart of the Wilds",
		effectstest.SelvalaHeartOracle, "Legendary Creature — Elf Scout", 2, 3)
	other = effectstest.B16Creature(g, owner.ID, "Incumbent", "Creature — Beast", incumbent, incumbent, "G")
	entered = e7CastCreature(t, g, caster, "Newcomer", power, power)
	for i := 0; i < 8 && !g.Battlefield.Contains(entered); i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if effectstest.StackFullyEmpty(g) {
		t.Fatal("Selvala did not trigger: the powers are compared as the ability resolves, not as the creature enters")
	}
	return g, caster, entered, other
}

// The powers are compared as the ability resolves (her ruling), so a
// creature that wasn't the biggest as it entered draws once it is.
func TestSelvalaComparesPowerAsTheAbilityResolves(t *testing.T) {
	g, caster, _, incumbent := selvalaTriggered(t, 5, 6)
	effectstest.DestroyNow(t, g, incumbent)
	hand := caster.Hand.Size()
	effectstest.AnswerLatestTriggerPrompt(t, g, caster.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := caster.Hand.Size() - hand; got != 1 {
		t.Errorf("drew %d cards, want 1", got)
	}
}

// A creature that has left is compared by the power it left with, pumps
// included (her ruling, CR 608.2h).
func TestSelvalaUsesThePowerADeadCreatureLeftWith(t *testing.T) {
	g, caster, entered, _ := selvalaTriggered(t, 3, 5)
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(entered, game.CounterPlusOne, 3); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.DestroyNow(t, g, entered)
	hand := caster.Hand.Size()
	effectstest.AnswerLatestTriggerPrompt(t, g, caster.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if got := caster.Hand.Size() - hand; got != 1 {
		t.Errorf("drew %d cards, want 1", got)
	}
}

// One that left with too little power draws nothing, and its controller
// isn't asked.
func TestSelvalaAsksNothingForADeadCreatureThatWasSmaller(t *testing.T) {
	g, caster, entered, _ := selvalaTriggered(t, 6, 5)
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(entered, game.CounterMinusOne, 2); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.DestroyNow(t, g, entered)
	hand := caster.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ConfirmForTriggerPrompt(g, caster.ID) != nil {
		t.Error("asked to draw for a creature that left with power 4 beside a 5/5")
	}
	if got := caster.Hand.Size() - hand; got != 0 {
		t.Errorf("drew %d cards, want 0", got)
	}
}
