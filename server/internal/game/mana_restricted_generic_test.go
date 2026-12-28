package game

import (
	"testing"

	"github.com/google/uuid"
)

// ADR 0040 §4: restricted mana is spent first, for a generic cost too and
// whatever its colour. The generic half used to take colourless mana first, so
// Sol Ring's {C}{C} paid for a creature and Ancient Ziggurat's {G} was left
// with nothing it could pay for.
func TestRestrictedManaPaysGenericCostsFirstWhateverItsColor(t *testing.T) {
	ziggurat := ManaToken{Color: "G", Source: uuid.New(), Restrictions: []string{ManaRestrictCast, ManaRestrictType("Creature")}, Count: 2}
	solRing := ManaToken{Color: "C", Source: uuid.New(), Count: 2}
	cost, _ := ParseCost("{2}")
	for _, pool := range []ManaPool{{ziggurat, solRing}, {solRing, ziggurat}} {
		if _, ok := pool.SpendManaFor(cost, 0, creatureSpendContext()); !ok {
			t.Fatal("spend failed")
		}
		if pool.Total() != 2 || pool.CountColor("C") != 2 {
			t.Errorf("left %+v, want Sol Ring's {C}{C}", pool)
		}
	}

	// A spell the restriction doesn't admit leaves it alone, and among
	// unrestricted mana colourless still goes first.
	pool := ManaPool{ziggurat, {Color: "R", Source: uuid.New(), Count: 2}, solRing}
	if _, ok := pool.SpendManaFor(cost, 0, instantSpendContext()); !ok {
		t.Fatal("spend failed")
	}
	if pool.CountColor("G") != 2 || pool.CountColor("R") != 2 || pool.CountColor("C") != 0 {
		t.Errorf("left %+v, want {G}{G}{R}{R}", pool)
	}
}
