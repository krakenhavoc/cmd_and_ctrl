package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

const (
	heedlessOneOracle = "c4ec45e9-1a4d-42a0-beca-e4dcdfc88fa3"
	soullessOneOracle = "27d98b94-a8a1-442b-8940-4ffab51b5164"
)

// CR 801.11 (#9148) for CmdrB5CountBattlefield's rows: Heedless One
// ("power and toughness are each equal to the number of Elves on the
// battlefield") counts only the Elves within its controller's range of
// influence. Seat 0 is a general with range 1, so seats 1 and 5 are in
// range and seats 2, 3 and 4 are not.
func TestEmperorHeedlessOneCountsOnlyWithinRange(t *testing.T) {
	g := effectstest.NewEmperorCatalogGame(t)
	elf := func(seat int) {
		effectstest.PushWipeCreature(g, g.Seats[seat].ID, "Elf", "Creature — Elf", 1, 1)
	}
	for _, seat := range []int{1, 5, 2, 3, 3, 4} {
		elf(seat)
	}
	one := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Heedless One", "Creature — Elf Avatar", heedlessOneOracle, false)
	if got := powerOf(g, one); got != 3 {
		t.Errorf("Heedless One has power %d, want 3 (itself and the Elves on either side)", got)
	}

	// Off the variant it counts the whole table.
	ffa := effectstest.NewCatalogGame(t)
	for _, p := range ffa.Seats {
		effectstest.PushWipeCreature(ffa, p.ID, "Elf", "Creature — Elf", 1, 1)
	}
	one = effectstest.PushCatalogPermanent(ffa, ffa.Seats[0].ID, "Heedless One", "Creature — Elf Avatar", heedlessOneOracle, false)
	if got, want := powerOf(ffa, one), len(ffa.Seats)+1; got != want {
		t.Errorf("a free-for-all table: power %d, want %d", got, want)
	}
}

// The same rule for CmdrB5CountAllGraveyards: Soulless One ("the number
// of Zombies on the battlefield plus the number of Zombie cards in all
// graveyards") doesn't see a graveyard outside its controller's range.
func TestEmperorSoullessOneSeesOnlyGraveyardsWithinRange(t *testing.T) {
	g := effectstest.NewEmperorCatalogGame(t)
	dead := func(seat int) uuid.UUID {
		return effectstest.PushGraveyardPermanent(g.Seats[seat], "Zombie", "Creature — Zombie", "{1}{B}")
	}
	for _, seat := range []int{0, 1, 5, 3, 4} {
		dead(seat)
	}
	effectstest.PushWipeCreature(g, g.Seats[3].ID, "Far Zombie", "Creature — Zombie", 2, 2)
	one := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Soulless One", "Creature — Zombie Avatar", soullessOneOracle, false)
	if got := powerOf(g, one); got != 4 {
		t.Errorf("Soulless One has power %d, want 4 (itself and the three graveyards in range)", got)
	}
}
