package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// sacrifice_it_if_you_control_it_test.go: a player can't sacrifice a
// permanent they don't control (CR 701.21a), so a source stolen while its own
// "sacrifice it" waits stays with the player who took it.

func TestAnEntersSacrificeLeavesAStolenCreatureAlone(t *testing.T) {
	for _, tc := range []struct{ name, typeLine, oracle string }{
		{"Jokulmorder", "Creature — Leviathan", "fbf074b2-d650-43b2-b8b8-d7a778dfd27e"},
		{"Tresserhorn's Lord, Returned", "Legendary Creature — Zombie Noble", "11cc638c-b1c5-4b73-8eac-00cac6ae32b6"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			opp := g.Seats[1]
			id := effectstest.CastAndResolveCreature(t, g, tc.name, tc.typeLine, tc.oracle)
			if effectstest.LatestPickTarget(g, g.Seats[0].ID) != nil {
				effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
			}
			if effectstest.StackFullyEmpty(g) {
				t.Fatal("setup: the enters trigger is not waiting")
			}
			effectstest.StealForTest(t, g, id, opp.ID)
			effectstest.PassPriorityAroundTable(t, g)
			if !effects.OnBattlefield(g, id) {
				t.Fatal("it was sacrificed by a player who no longer controlled it")
			}
			if got := effectstest.ControllerOf(t, g, id); got != opp.ID {
				t.Error("the player who took it no longer controls it")
			}
		})
	}
}

func TestSearchTheCityIsNotSacrificedByAPlayerWhoLostIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ids := effectstest.SeedLibrary(me, "Card A", "Card B", "Card C", "Card D", "Card E", "Card F")
	city := effectstest.CastCatalogSpell(t, g, "Search the City", "Enchantment", "fe1b0b19-0994-4bc7-ab6c-d1419d274f40", nil)
	effectstest.PassPriorityAroundTable(t, g)
	for i, name := range []string{"Card A", "Card B", "Card C", "Card D", "Card E"} {
		effectstest.CastCatalogSpell(t, g, name, "Sorcery", "", nil)
		if i == 4 {
			effectstest.StealForTest(t, g, city, opp.ID)
		}
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.LatestChooseCardsFor(g, me.ID)
		if c == nil {
			t.Fatalf("no prompt for %s", name)
		}
		if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{ids[i]}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !me.Hand.Contains(ids[4]) {
		t.Error("the last exiled card did not go to its owner's hand")
	}
	if !effects.OnBattlefield(g, city) {
		t.Error("the enchantment was sacrificed by a player who no longer controlled it")
	}
	if got := len(g.ExtraTurnsQueued()); got != 0 {
		t.Errorf("%d extra turns queued, want none: nothing was sacrificed", got)
	}
}
