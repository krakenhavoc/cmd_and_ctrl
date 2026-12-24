package testsr

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7572: Angrath's Marauders dies in the same combat damage as the
// creature its doubling applies to. The defender is asked the order of
// the doubling and Torbran's 2 first, and both still apply (CR 510.2).
func TestADyingDoublerStillDoublesItsCombatDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	seedReplacementCard(t, g, "Torbran, Thane of Red Fell", me.ID)
	marauders := seedReplacementCard(t, g, "Angrath's Marauders", me.ID)
	i := slices.IndexFunc(g.Battlefield.Cards, func(c game.Card) bool { return c.InstanceID == marauders })
	g.Battlefield.Cards[i].TypeLine = "Creature — Human Pirate"
	g.Battlefield.Cards[i].Colors = []string{"R"}
	g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness, g.Battlefield.Cards[i].PrintedPTKnown = 4, 4, true
	bear := redBear(g, me.ID)
	body := func(name string, power, toughness int) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: name, TypeLine: "Creature — Wall",
			Power: power, Toughness: toughness, PrintedPTKnown: true, Owner: opp.ID, Controller: opp.ID,
		})
	}
	wall, killer := body("Wall", 0, 20), body("Killer", 4, 20)

	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	effectstest.DeclareAttack(t, g, opp.ID, bear, marauders)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	for blocker, attacker := range map[uuid.UUID]uuid.UUID{wall: bear, killer: marauders} {
		if err := g.DeclareBlocker(blocker, attacker); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)

	for n := 0; n < 2; n++ {
		if c, ok := g.LookupCardForEffect(marauders); !ok || c.DamageMarked != 4 {
			t.Fatalf("with %d orders answered the Marauders are gone or undamaged; they die after all the damage", n)
		}
		acceptSuggestion(t, g)
		g = effectstest.RestoreRoundTrip(t, g, true)
	}
	// Doubled, then plus 2: the least damage, which the defender picks.
	for id, want := range map[uuid.UUID]int{wall: 2*2 + 2, killer: 4*2 + 2} {
		if c, _ := g.LookupCardForEffect(id); c.DamageMarked != want {
			t.Errorf("%s was dealt %d, want %d", c.Name, c.DamageMarked, want)
		}
	}
	if slices.ContainsFunc(g.Battlefield.Cards, func(c game.Card) bool { return c.InstanceID == marauders }) {
		t.Error("the Marauders survived lethal damage")
	}
}
