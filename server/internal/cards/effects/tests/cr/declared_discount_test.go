package testscr

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestDeclaredDiscountsAgreeWithTheModifier (#7614): a declared
// game.SpellDiscount, which a bot plans its turn by, names exactly the
// spells the modifier beside it makes cheaper, and by the same amount.
func TestDeclaredDiscountsAgreeWithTheModifier(t *testing.T) {
	me, them := uuid.New(), uuid.New()
	types := []string{
		"Artifact", "Creature — Bear", "Creature — Dinosaur", "Creature — Merfolk", "Creature — Human Wizard",
		"Legendary Creature — Elf", "Artifact Creature — Construct", "Artifact — Equipment", "Enchantment — Aura",
		"Enchantment", "Enchantment — Saga", "Instant", "Sorcery", "Planeswalker — Jace",
	}
	g := &game.Game{}
	declared := 0
	for _, s := range effects.All() {
		for _, m := range s.CostModifiers {
			d := m.Discounts
			if d == (game.SpellDiscount{}) {
				continue
			}
			declared++
			for _, tl := range types {
				for _, color := range []string{"", "W", "U", "B", "R", "G"} {
					for _, power := range []int{0, 3, 4, 7} {
						c := game.Card{InstanceID: uuid.New(), Name: "Probe", TypeLine: tl, Owner: me, Controller: me, Power: power}
						if color != "" {
							c.Colors = []string{color}
						}
						want := (d.TypeWords == "" || slices.ContainsFunc(strings.Fields(d.TypeWords), func(w string) bool {
							return slices.Contains(strings.Fields(tl), w)
						})) && (d.Color == "" || d.Color == color) && power >= d.MinPower && (!d.Colorless || color == "")
						for _, caster := range []uuid.UUID{me, them} {
							q := game.CostQuery{Game: g, Card: c, Controller: caster, Source: game.Card{InstanceID: uuid.New(), Owner: me, Controller: me}, FromZone: game.ZoneHand}
							got := m.AppliesTo == nil || m.AppliesTo(q)
							if got != (want && caster == me) {
								t.Errorf("%s: a %q with colour %q and power %d (cast by its controller: %t): the modifier applies %t, the declaration says %t",
									s.Name, tl, color, power, caster == me, got, want && caster == me)
							}
							if got && m.Amount(q) != d.Amount {
								t.Errorf("%s: takes %d off, declares %d", s.Name, m.Amount(q), d.Amount)
							}
						}
					}
				}
			}
		}
	}
	if declared == 0 {
		t.Fatal("no card declares a discount")
	}
}

// TestAffinityWordsAreDeclared (#7614): the shared affinity constructor
// names what it counts for the lines a bot reads.
func TestAffinityWordsAreDeclared(t *testing.T) {
	for label, tc := range map[string]struct {
		match effects.CardPredicate
		word  string
	}{
		"Affinity for artifacts":    {effects.Artifact(), "Artifact"},
		"Affinity for creatures":    {effects.Creature(), "Creature"},
		"Affinity for enchantments": {effects.Enchantment(), "Enchantment"},
		"Affinity for Equipment":    {effects.HasSubtype("Equipment"), "Equipment"},
		"Affinity for tokens":       {effects.IsTokenPredicate(), ""},
	} {
		if got := effects.AffinityFor(label, tc.match).AffinityFor; got != tc.word {
			t.Errorf("%s declares %q, want %q", label, got, tc.word)
		}
	}
	for _, s := range effects.All() {
		for _, m := range s.SelfCostModifiers {
			if m.AffinityFor == "" {
				continue
			}
			if want := "Affinity for " + m.AffinityFor; !strings.HasPrefix(strings.ToLower(m.Label), strings.ToLower(want)) {
				t.Errorf("%s: affinity labelled %q declares %q", s.Name, m.Label, m.AffinityFor)
			}
		}
	}
}
