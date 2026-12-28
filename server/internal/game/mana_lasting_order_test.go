package game

import (
	"testing"

	"github.com/google/uuid"
)

// Of two mana of one colour, a payment spends the one that empties soonest,
// for a coloured pip and for a generic cost alike (ADR 0040, 2026-12-28).
func TestManaThatEmptiesSoonestIsSpentFirst(t *testing.T) {
	mark := func(k ManaRiderKind) []ManaSpendRider { return []ManaSpendRider{{Kind: k}} }
	turn := ManaToken{Color: "R", Source: uuid.New(), Riders: mark(ManaRiderKeepUntilEndOfTurn)}
	combat := ManaToken{Color: "R", Source: uuid.New(), Riders: mark(ManaRiderKeepUntilEndOfCombat)}
	plain := ManaToken{Color: "R", Source: uuid.New()}
	for _, cost := range []string{"{R}", "{1}"} {
		var pool ManaPool
		pool.AddMana(turn, combat, plain)
		for _, want := range []ManaToken{plain, combat, turn} {
			parsed, err := ParseCost(cost)
			if err != nil {
				t.Fatal(err)
			}
			spent, full := pool.SpendWhatPaysForWith(parsed, 0, ManaSpendContext{}, SpendPreserveColors)
			if !full || len(spent) != 1 || spent[0].Source != want.Source {
				t.Fatalf("%s: spent %+v, want the mana with riders %v", cost, spent, want.Riders)
			}
		}
	}
}

// A restriction still outranks how long the mana lasts.
func TestRestrictedManaIsSpentBeforeManaThatEmptiesSooner(t *testing.T) {
	restricted := ManaToken{Color: "R", Source: uuid.New(), Restrictions: []string{ManaRestrictCast},
		Riders: []ManaSpendRider{{Kind: ManaRiderKeepUntilEndOfTurn}}}
	var pool ManaPool
	pool.AddMana(ManaToken{Color: "R", Source: uuid.New()}, restricted)
	parsed, err := ParseCost("{1}")
	if err != nil {
		t.Fatal(err)
	}
	spent, full := pool.SpendWhatPaysForWith(parsed, 0, creatureSpendContext(), SpendPreserveColors)
	if !full || len(spent) != 1 || spent[0].Source != restricted.Source {
		t.Fatalf("spent %+v, want the restricted mana", spent)
	}
}
