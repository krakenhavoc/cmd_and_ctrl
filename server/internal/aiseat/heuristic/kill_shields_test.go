package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kill_shields_test.go is #8667's Config.RemovalSeesShields: a destroy or
// a damage kill at an opposing creature whose shield counter or
// regeneration shield takes the kill keeps only a share of its price.
// The tables are death_returns_test.go's.

func blindToShields() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.RemovalSeesShields = false
	return heuristic.NewWithConfig(c)
}

func shieldedWurm() protocol.CardView {
	return creature(cardID(3), 1, "Shielded Wurm", 4, 4, func(c *protocol.CardView) { c.Counters = map[string]int{"shield": 1} })
}

func regeneratingWurm(cant bool) protocol.CardView {
	return creature(cardID(3), 1, "Regenerating Wurm", 4, 4, func(c *protocol.CardView) {
		c.RegenerationShields = 1
		c.CantBeRegenerated = cant
	})
}

// CR 122.1c: the destroy removes the shield counter and nothing else, so
// it goes at the Ogre. With the switch off it goes at the bigger 4/4.
func TestDestroyPassesACreatureWithAShieldCounter(t *testing.T) {
	in, atWurm, atOgre := keptPickTable(t, myGrip(cardID(20)), shieldedWurm())
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != atOgre {
		t.Errorf("the heuristic chose %q, want %q", got, atOgre)
	}
	if got := chose(t, in, decide(t, blindToShields(), in)); got != atWurm {
		t.Errorf("with RemovalSeesShields off the heuristic chose %q; the test no longer shows #8667", got)
	}
}

// CR 701.19a: a regeneration shield that is up replaces the destruction.
func TestDestroyPassesACreatureWithARegenerationShield(t *testing.T) {
	in, atWurm, atOgre := keptPickTable(t, myGrip(cardID(20)), regeneratingWurm(false))
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != atOgre {
		t.Errorf("the heuristic chose %q, want %q", got, atOgre)
	}
	on, off := rankValue(t, noHoldRemoval(), in, atWurm), rankValue(t, blindToShields(), in, atWurm)
	if !(on < off) {
		t.Errorf("a destroy at a regenerating 4/4 priced %.3f, want below the old %.3f", on, off)
	}
}

// A creature that can't be regenerated this turn keeps its whole price.
func TestDestroyKeepsItsPriceAtACreatureThatCantRegenerate(t *testing.T) {
	in, atWurm, _ := keptPickTable(t, myGrip(cardID(20)), regeneratingWurm(true))
	on, off := rankValue(t, noHoldRemoval(), in, atWurm), rankValue(t, blindToShields(), in, atWurm)
	if on != off {
		t.Errorf("priced %.3f with the switch, %.3f without; want the same", on, off)
	}
}

// An exile is no destruction: it keeps its whole price at the shielded
// creature.
func TestExileKeepsItsPriceAtAShieldedCreature(t *testing.T) {
	in, atWurm, _ := keptPickTable(t, myUnmaking(cardID(20)), shieldedWurm())
	on, off := rankValue(t, noHoldRemoval(), in, atWurm), rankValue(t, blindToShields(), in, atWurm)
	if on != off {
		t.Errorf("an exile at a shielded 4/4 priced %.3f with the switch, %.3f without; want the same", on, off)
	}
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != atWurm {
		t.Errorf("the heuristic chose %q, want the exile at the shielded creature", got)
	}
}

// CR 122.1c: the shield counter prevents the Bolt's damage.
func TestBurnPassesACreatureWithAShieldCounter(t *testing.T) {
	bear := creature(cardID(3), 1, "Shielded Bear", 3, 3, func(c *protocol.CardView) { c.Counters = map[string]int{"shield": 1} })
	bear.Abilities = []string{"flying"}
	in, atBear, atOgre := burnTable(t, myBolt(cardID(20)), bear)
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != atOgre {
		t.Errorf("the heuristic chose %q, want %q", got, atOgre)
	}
	if got := chose(t, in, decide(t, blindToShields(), in)); got != atBear {
		t.Errorf("with RemovalSeesShields off the heuristic chose %q; the test no longer shows #8667", got)
	}
}
