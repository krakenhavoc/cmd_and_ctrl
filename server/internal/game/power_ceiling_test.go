package game

import "testing"

// power_ceiling_test.go — S82 gap7 f001 (#6479): "creatures with power 7
// or greater can't attack or block" (Hedron Fields of Agadeem) is judged on
// the FINISHED power (CR 613.11), like the floor: a layer-7c anthem lifts a
// creature into the bar and a -1/-1 counter takes it back out.

const testPowerCeilingOracle = "test-power-ceiling-7"

func TestPowerCeilingReadsTheFinishedPower(t *testing.T) {
	withPowerFloorStatics(t)
	prev := CatalogStaticAbilities
	CatalogStaticAbilities = func(key string) []StaticAbility {
		if key == testPowerCeilingOracle {
			return []StaticAbility{{
				Layer:     Layer6Ability,
				AppliesTo: func(target *Card, _ *Game, _ *Card) bool { return target.IsCreature() },
				Apply:     func(c *Characteristic, _ *Card, _ *Game, _ *Card) { c.AttackBlockPowerCeiling = 7 },
			}}
		}
		return prev(key)
	}
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	pushPowerFloorCard(t, g, opp, "Hedron Fields", testPowerCeilingOracle, 0, 1)
	giant := pushCombatant(t, g, me, "Giant", 4, 4)
	if a, b := powerFloorRestricted(t, g, giant); a || b {
		t.Fatalf("a 4/4 is barred (attack %v, block %v)", a, b)
	}
	pushPowerFloorCard(t, g, me, "Anthem", testPowerAnthemOracle, 0, 1)
	if a, b := powerFloorRestricted(t, g, giant); !a || !b {
		t.Fatalf("a 7/4 after a +3/+0 anthem can attack %v / block %v, want neither", !a, !b)
	}
	if err := g.AddCounter(giant, CounterMinusOne, 1); err != nil {
		t.Fatalf("AddCounter: %v", err)
	}
	if a, b := powerFloorRestricted(t, g, giant); a || b {
		t.Errorf("a 6/3 is still barred (attack %v, block %v)", a, b)
	}
}
