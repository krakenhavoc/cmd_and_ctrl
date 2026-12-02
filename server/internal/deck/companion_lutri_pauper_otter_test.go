package deck

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// Lutri, Pauper Otter's condition reads each starting-deck card's
// printing: only a common printing (the black expansion symbol) passes.
func TestLutriPauperOtterFlagsEveryPrintingThatIsNotCommon(t *testing.T) {
	printing := func(name, rarity string) cards.Card {
		c := rprCard(name, "Creature — Bear", "{1}{G}")
		c.Rarity = rarity
		return c
	}
	got := offendingNames(lutriPauperOtterOracleID,
		printing("Common Bear", "common"),
		printing("Uncommon Bear", "uncommon"),
		printing("Rare Bear", "rare"),
		printing("Mythic Bear", "mythic"),
		printing("Special Bear", "special"),
		printing("Bonus Bear", "bonus"),
		printing("Unknown Bear", ""),
	)
	want := []string{"Uncommon Bear", "Rare Bear", "Mythic Bear", "Special Bear", "Bonus Bear", "Unknown Bear"}
	if len(got) != len(want) {
		t.Fatalf("offenders %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("offender %d is %q, want %q", i, got[i], want[i])
		}
	}
	if c, ok := companionConditions[lutriPauperOtterOracleID]; !ok || c.Offenders == nil || c.Text == "" {
		t.Error("Lutri, Pauper Otter's condition is not registered")
	}
}
