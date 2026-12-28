package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// Firemane Commando's rulings: another player draws if they attacked a
// planeswalker you control or a battle you protect, and once the ability
// triggers it doesn't matter what happens to the attacking creatures.
func TestFiremaneCommandoReadsWhoTheDeclaredCreaturesAttacked(t *testing.T) {
	for _, tc := range []struct {
		name   string
		firing int // the seat, counted from the attacker, with the Commando
		attack func(tb atkPermTable, a, b uuid.UUID) map[uuid.UUID]uuid.UUID
		dies   bool
		drawn  int
	}{
		{"your planeswalker", 2, func(tb atkPermTable, a, b uuid.UUID) map[uuid.UUID]uuid.UUID {
			return map[uuid.UUID]uuid.UUID{a: tb.walker, b: tb.walker}
		}, false, 1},
		{"a battle you protect", 3, func(tb atkPermTable, a, b uuid.UUID) map[uuid.UUID]uuid.UUID {
			return map[uuid.UUID]uuid.UUID{a: tb.battle, b: tb.s[1].ID}
		}, false, 1},
		{"you", 1, func(tb atkPermTable, a, b uuid.UUID) map[uuid.UUID]uuid.UUID {
			return map[uuid.UUID]uuid.UUID{a: tb.s[1].ID, b: tb.s[2].ID}
		}, false, 0},
		{"you, with a creature destroyed in response", 1, func(tb atkPermTable, a, b uuid.UUID) map[uuid.UUID]uuid.UUID {
			return map[uuid.UUID]uuid.UUID{a: tb.s[1].ID, b: tb.s[2].ID}
		}, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tb := newAtkPermTable(t)
			effectstest.B12Push(tb.g, tb.s[tc.firing].ID, "Firemane Commando", "Creature — Angel Soldier", effectstest.B17FiremaneCommandoOracle, 4, 3)
			a, b := tb.bear(0), tb.bear(0)
			hand := tb.s[0].Hand.Size()
			effectstest.AttackInDeclareAttackers(t, tb.g, tc.attack(tb, a, b))
			// The attacker's pass is what declares the attack.
			if err := tb.g.PassPriority(); err != nil {
				t.Fatal(err)
			}
			if tc.dies {
				tb.g.WithWriteLock(func() {
					if err := tb.g.DestroyPermanentForEffect(a); err != nil {
						t.Fatal(err)
					}
				})
			}
			effectstest.LockInAttacks(t, tb.g)
			effectstest.PassPriorityAroundTable(t, tb.g)
			if n := tb.s[0].Hand.Size() - hand; n != tc.drawn {
				t.Errorf("the attacker drew %d, want %d", n, tc.drawn)
			}
		})
	}
}
