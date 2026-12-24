package coverage

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestCastDiscountsSayWhatTheirCardsCharge holds every declared
// Purpose.CastDiscount (#6659) to the card's own CostModifiers: for a grid
// of spells, the declaration takes off exactly what the engine's rows do,
// from the controller's spells and from nobody else's.
func TestCastDiscountsSayWhatTheirCardsCharge(t *testing.T) {
	typeLines := []string{
		"Instant", "Sorcery", "Artifact", "Enchantment", "Legendary Enchantment", "Enchantment — Saga",
		"Enchantment — Aura", "Artifact — Equipment", "Creature — Bear", "Artifact Creature — Golem",
		"Legendary Creature — Human", "Creature — Dinosaur", "Creature — Merfolk", "Creature — Human Wizard",
		"Creature — Demon", "Creature — Horror", "Creature — Nightmare", "Kindred Instant — Merfolk",
		"Planeswalker — Jace", "Legendary Planeswalker — Jace",
	}
	me, them := uuid.New(), uuid.New()
	n := 0
	for _, s := range effects.All() {
		d := s.Purpose.CastDiscount
		if d == nil {
			continue
		}
		n++
		source := game.Card{InstanceID: uuid.New(), Name: s.Name, OracleID: s.OracleID, Owner: me, Controller: me}
		for _, tl := range typeLines {
			for _, color := range []string{"", "W", "U", "B", "R", "G"} {
				for _, power := range []int{0, 3, 4, 5} {
					spell := game.Card{InstanceID: uuid.New(), Name: "Spell", TypeLine: tl, Power: power, Owner: me, Controller: me}
					if color != "" {
						spell.Colors = []string{color}
					}
					want := 0
					if saysDiscount(d, tl, color, power) {
						want = d.Amount
					}
					q := game.CostQuery{Card: spell, Controller: me, Source: source, FromZone: game.ZoneHand}
					if got := reductionOf(s.CostModifiers, q); got != want {
						t.Errorf("%s: a %q spell of color %q and power %d costs {%d} less, declared {%d}", s.Name, tl, color, power, got, want)
					}
					q.Controller = them
					if got := reductionOf(s.CostModifiers, q); got != 0 {
						t.Errorf("%s declares a CastDiscount for its controller and cheapens an opponent's %q too", s.Name, tl)
					}
				}
			}
		}
	}
	if n < 20 {
		t.Errorf("%d cards declare a CastDiscount, want the 20 of #6659 at least", n)
	}
}

func reductionOf(mods []game.CostModifier, q game.CostQuery) int {
	n := 0
	for _, m := range mods {
		if m.Kind == game.CostReduction && (m.AppliesTo == nil || m.AppliesTo(q)) {
			n += m.Amount(q)
		}
	}
	return n
}

// saysDiscount is the declaration read as the bot reads it
// (heuristic/plan_discount.go, discountOn).
func saysDiscount(d *game.CastDiscount, typeLine, color string, power int) bool {
	if power < d.MinPower || (d.Colors != "" && (color == "" || !strings.Contains(d.Colors, color))) {
		return false
	}
	words := strings.Fields(strings.ToLower(typeLine))
	return d.Types == "" || slices.ContainsFunc(strings.Fields(d.Types), func(w string) bool { return slices.Contains(words, w) })
}
