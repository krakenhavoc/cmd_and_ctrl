package testsms

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// naming_screen_test.go — S82 GAP11 batch k018 (seam S11-14, owner answer
// Q29 (a)): Naming Screen names each creature token you control as it
// enters with a closed choice, and pumps each creature you control that
// shares a name with no other creature you control.

const namingScreenOracle = "7f7cae48-b811-4e23-b273-6b7626bce40d"

func withNoCardNames(t *testing.T) {
	t.Helper()
	prev := game.CardNameInReference
	t.Cleanup(func() { game.CardNameInReference = prev })
	game.CardNameInReference = func(name string) bool { return name == "Grizzly Bears" }
}

func nsCard(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	var c game.Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
	})
	if !ok {
		t.Fatalf("card %s not found", id)
	}
	return c
}

// nsTokens is the tokens `player` controls named `base` before naming, or
// all of them when base is "".
func nsTokens(g *game.Game, player uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	g.WithWriteLock(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == player && effects.IsToken(c) {
				out = append(out, c.InstanceID)
			}
		}
	})
	return out
}

func TestNamingScreenNamesEachCreatureTokenAndPumpsTheUniquelyNamed(t *testing.T) {
	withNoCardNames(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, them := g.Seats[0], g.Seats[1]

	hand := effectstest.PushCatalogHandCard(me, "Naming Screen", "Enchantment", namingScreenOracle)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, hand); err != nil {
		t.Fatalf("enter: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	heroes := nsTokens(g, me.ID)
	if len(heroes) != 4 {
		t.Fatalf("Naming Screen made %d tokens, want four Heroes", len(heroes))
	}
	// Four prompts, one per Hero: the first offers a new name, then the
	// names of the creatures you control.
	first := effectstest.LatestOptionPickFor(g, me.ID)
	if first == nil || !strings.HasPrefix(first.PickOptions[0].Label, "A new name (") {
		t.Fatalf("no naming prompt with a new name first: %+v", first)
	}
	offersHero := false
	for _, o := range first.PickOptions[1:] {
		offersHero = offersHero || o.Label == "Name it Hero"
	}
	if !offersHero {
		t.Error("the prompt does not offer the name of a creature you control (Hero)")
	}
	// Each takes a new name. The four were asked together; each new name
	// is unique when it is given.
	for i := 0; i < 4; i++ {
		effectstest.AnswerOptionPick(t, g, me.ID, 0)
	}
	counts := map[string]int{}
	for _, id := range heroes {
		c := nsCard(t, g, id)
		n := c.Effective().Name
		if len(n) > 4 || n == "Hero" {
			t.Errorf("a Hero is named %q, not a new name of up to four letters", n)
		}
		counts[n]++
		if c.CurrentPower() != 2 || c.CurrentToughness() != 2 {
			t.Errorf("uniquely named %s is %d/%d, want 2/2", n, c.CurrentPower(), c.CurrentToughness())
		}
	}
	if len(counts) != 4 {
		t.Fatalf("names %v, want four different new names", counts)
	}
	// A fifth Hero named like the first: those two share a name and lose
	// the bonus; the other three keep it.
	shared := nsCard(t, g, heroes[0]).Effective().Name
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(me.ID, effects.TokenCard("1/1 colorless Hero"), 1); err != nil {
			t.Fatal(err)
		}
	})
	fifth := effectstest.LatestOptionPickFor(g, me.ID)
	if fifth == nil {
		t.Fatal("the fifth Hero was not asked")
	}
	pick := -1
	for i, o := range fifth.PickOptions {
		if o.Label == "Name it "+shared {
			pick = i
		}
	}
	if pick < 0 {
		t.Fatalf("the prompt does not offer %q: %+v", shared, fifth.PickOptions)
	}
	effectstest.AnswerOptionPick(t, g, me.ID, pick)
	for _, id := range nsTokens(g, me.ID) {
		c := nsCard(t, g, id)
		want := 2
		if c.Effective().Name == shared {
			want = 1
		}
		if c.CurrentPower() != want || c.CurrentToughness() != want {
			t.Errorf("%s is %d/%d, want %d/%d", c.Effective().Name, c.CurrentPower(), c.CurrentToughness(), want, want)
		}
	}
	// An opponent's token, and a nontoken creature of yours, are not
	// named.
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(them.ID, effects.TokenCard("1/1 colorless Hero"), 1); err != nil {
			t.Fatal(err)
		}
	})
	if effectstest.LatestOptionPickFor(g, them.ID) != nil || effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Error("an opponent's creature token was named")
	}
	bears := effectstest.PushCatalogHandCard(me, "Grizzly Bears", "Creature — Bear", "14c8cca0-4ec1-4a2e-a2c3-3c2d1bea2e8f")
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, bears); err != nil {
		t.Fatal(err)
	}
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Error("a nontoken creature was named")
	}
}
