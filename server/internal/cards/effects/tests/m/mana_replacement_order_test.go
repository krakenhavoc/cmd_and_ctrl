package testsm

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// When a doubler and a replacement that recolours or cuts mana both apply,
// the tapping player gets the order that makes the most (CR 616.1's choice,
// made for them; ADR 0040, 2026-12-28), whichever card entered first and
// whoever controls it.
func TestManaReplacementsApplyInTheOrderThatMakesTheMost(t *testing.T) {
	type card struct{ name, typeLine, oracle string }
	reflection := card{"Mana Reflection", "Enchantment", "a3a8a044-283d-443e-bc40-c2f826d70c22"}
	nyxbloom := card{"Nyxbloom Ancient", "Enchantment Creature — Elemental", "8b610f8f-c8dd-4eeb-bc6e-3bc706d5f63e"}
	contamination := card{"Contamination", "Enchantment", "4013b4c2-c9ed-4d14-90f0-97214ec1fded"}
	sphere := card{"Damping Sphere", "Artifact", "fd50d76c-7654-47b9-a5b6-d075874e4357"}
	darkness := card{"Infernal Darkness", "Enchantment", "dd821fca-79a0-48a9-b1cf-5a496bc04f65"}
	pulse := card{"Pulse of Llanowar", "Enchantment", "dd1ef824-4e61-4dee-a8f0-9cf459008f2c"}
	forest := card{"Forest", "Basic Land — Forest", ""}
	tomb := card{"Ancient Tomb", "Land", "23467047-6dba-4498-b783-1ebc4f74b8c2"}
	for _, tc := range []struct {
		name       string
		land, a, b card
		color      string
		n          int
	}{
		{"doubled after Contamination", forest, contamination, reflection, "B", 2},
		{"tripled after Contamination", forest, contamination, nyxbloom, "B", 3},
		{"doubled after Damping Sphere", tomb, sphere, reflection, "C", 2},
		// One mana isn't "two or more" until it is doubled: no choice.
		{"one mana doubled under Damping Sphere", forest, sphere, reflection, "C", 1},
		{"tripled after Damping Sphere", tomb, sphere, nyxbloom, "C", 3},
		// Equal amounts: the colour the land was tapped for.
		{"a colour of your choice after Infernal Darkness", forest, darkness, pulse, "G", 1},
	} {
		for _, swap := range []bool{false, true} {
			for _, theirs := range []bool{false, true} {
				g := effectstest.NewCatalogGame(t)
				me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
				effectstest.AdvanceToMain(t, g)
				push := func(c card, owner uuid.UUID) uuid.UUID {
					return effectstest.PushCatalogPermanent(g, owner, c.name, c.typeLine, c.oracle, false)
				}
				aOwner := me.ID
				if theirs {
					aOwner = opp.ID
				}
				if swap {
					push(tc.b, me.ID)
					push(tc.a, aOwner)
				} else {
					push(tc.a, aOwner)
					push(tc.b, me.ID)
				}
				land := push(tc.land, me.ID)

				// The planner counts the same mana, so what is offered is
				// what can be paid.
				cost := "{" + string(rune('0'+tc.n)) + "}"
				spell := effectstest.HandCardOf(g, me, "Thing", "Sorcery", cost, "")
				dearer := effectstest.HandCardOf(g, me, "Dearer Thing", "Sorcery", "{"+string(rune('1'+tc.n))+"}", "")
				offered := map[uuid.UUID]bool{}
				for _, m := range legal.EnumerateFor(g, me.ID) {
					if strings.Contains(string(m.Kind), "cast") {
						offered[m.Source] = true
					}
				}
				if !offered[spell] || offered[dearer] {
					t.Errorf("%s (swap %v, theirs %v): offered %v and %v, want only the spell that costs %s", tc.name, swap, theirs, offered[spell], offered[dearer], cost)
				}

				effectstest.ActivateManaFor(t, g, me.ID, land, 0, game.ManaAbilityParams{})
				if len(g.PendingChoices) > 0 {
					effectstest.RiderAnswerManaPicks(t, g, me.ID, "G")
				}
				if me.ManaPool.Total() != tc.n || me.ManaPool.CountColor(tc.color) != tc.n {
					t.Errorf("%s (swap %v, theirs %v): made %+v, want %d {%s}", tc.name, swap, theirs, me.ManaPool, tc.n, tc.color)
				}
				if err := g.CastSpell(me.ID, spell, effectstest.AutoPay); err != nil {
					t.Errorf("%s (swap %v, theirs %v): cast for %s: %v", tc.name, swap, theirs, cost, err)
				}
			}
		}
	}
}

// One mana isn't "two or more", so the Sphere joins in only after a
// multiplier. Doubling, then the Sphere, then tripling makes three; tripling
// first would leave the doubler last and make two.
func TestManaReplacementOrderCountsOneThatJoinsInLater(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "Nyxbloom Ancient", "Enchantment Creature — Elemental", "8b610f8f-c8dd-4eeb-bc6e-3bc706d5f63e", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Mana Reflection", "Enchantment", "a3a8a044-283d-443e-bc40-c2f826d70c22", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Damping Sphere", "Artifact", "fd50d76c-7654-47b9-a5b6-d075874e4357", false)
	forest := effectstest.PushCatalogPermanent(g, me.ID, "Forest", "Basic Land — Forest", "", false)
	effectstest.ActivateManaFor(t, g, me.ID, forest, 0, game.ManaAbilityParams{})
	if me.ManaPool.Total() != 3 || me.ManaPool.CountColor("C") != 3 {
		t.Errorf("made %+v, want {C}{C}{C}", me.ManaPool)
	}
}
