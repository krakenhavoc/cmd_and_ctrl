package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	f272Across = "9be8dc4a-6169-45ea-a5fb-5dd18704efb9"
	f272Abyss  = "0f863bb9-d73a-485b-b620-fb23510ff6d1"
)

func TestF272AcrossTheMultiversePumpsOnlyCreaturesNotFromMOM(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.BfCardWithOracle(g, me, "Across the Multiverse", "Enchantment", f272Across)
	mk := func(owner uuid.UUID, name string, printed *game.PrintedFacts) uuid.UUID {
		id := effectstest.B12Creature(g, owner, name, "Creature — Bear", 2, 2)
		g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, id).Printed = printed })
		return id
	}
	other := mk(me.ID, "Other Set", &game.PrintedFacts{SetCode: "lea"})
	noPrinting := mk(me.ID, "Playtest", nil)
	fromMOM := mk(me.ID, "From MOM", &game.PrintedFacts{SetCode: "mom"})
	theirs := mk(opp.ID, "Theirs", &game.PrintedFacts{SetCode: "lea"})
	for id, want := range map[uuid.UUID]int{other: 3, noPrinting: 3, fromMOM: 2, theirs: 2} {
		c := effectstest.LayeredCard(t, g, id)
		if c.CurrentPower() != want {
			t.Errorf("%s has power %d, want %d", c.Name, c.CurrentPower(), want)
		}
		if hasHaste := effectstest.HasEffectiveKeyword(t, g, id, "haste"); hasHaste != (want == 3) {
			t.Errorf("%s haste = %v, want %v", c.Name, hasHaste, want == 3)
		}
	}
}

func TestF272ZzzyxasAbyssDestroysEveryNonlandPermanentWithTheFirstName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.BfCardWithOracle(g, me, "Zzzyxas's Abyss", "Enchantment", f272Abyss)
	aOne := effectstest.B12Creature(g, opp.ID, "Aardvark", "Creature — Bear", 1, 1)
	aTwo := effectstest.B12Creature(g, me.ID, "Aardvark", "Creature — Bear", 1, 1)
	other := effectstest.B12Creature(g, opp.ID, "Zebra", "Creature — Bear", 1, 1)
	land := effectstest.PushCatalogPermanent(g, opp.ID, "Aaa Plains", "Basic Land — Plains", "", false)
	effectstest.BeginUpkeep(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{aOne, aTwo} {
		if g.Battlefield.Contains(id) {
			t.Errorf("an Aardvark survived")
		}
	}
	if !g.Battlefield.Contains(other) || !g.Battlefield.Contains(land) {
		t.Error("Zebra and the land (not a nonland permanent) must survive")
	}
}
