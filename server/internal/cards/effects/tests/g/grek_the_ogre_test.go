package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// grek_the_ogre_test.go — S82 seam S8-36 (#6479): Grek's random tokens
// (three of them defined by its own text) and its bonus for differently
// named tokens, through real attacks.

const grekOracle = "7bcd54d8-8b36-4623-87fc-ff630280fa12"

func grekTokens(g *game.Game, owner uuid.UUID) map[string]int {
	out := map[string]int{}
	for _, c := range g.Battlefield.Cards {
		if c.Controller == owner && c.IsToken() {
			out[c.Name]++
		}
	}
	return out
}

// grekTable seats Grek (4/4) with the listed tokens already made, and
// returns the game, you, an opponent and Grek.
func grekTable(t *testing.T, have []game.Card) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	grek := effectstest.PushCatalogPermanent(g, me.ID, "Grek the Ogre", "Legendary Creature — Ogre", grekOracle, false)
	effectstest.EoeCDSet(g, grek, func(c *game.Card) { c.Power, c.Toughness = 4, 4 })
	g.WithWriteLock(func() {
		for _, tok := range have {
			if err := g.CreateTokenForEffect(me.ID, tok, 1); err != nil {
				t.Fatalf("token: %v", err)
			}
		}
	})
	return g, me, opp, grek
}

func TestGrekTheOgreIsFullAndItsTokensAreSelfDefined(t *testing.T) {
	spec, ok := effects.Lookup(grekOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec)
	}
	for _, k := range []string{"1/1 green Donkey", "3/3 green Ogre Noble", "colorless Swamp land"} {
		if effects.SelfDefinedTokens[k] != grekOracle {
			t.Errorf("%q is not recorded as defined by Grek", k)
		}
	}
}

func TestGrekTheOgreMakesTheOneKindYouDontControl(t *testing.T) {
	have := []game.Card{
		effects.TokenCard("1/1 green Donkey"), effects.TokenCard("2/2 white Cat"),
		effects.TokenCard("colorless Swamp land"), effects.FoodToken(), effects.GoldToken(),
	}
	g, me, opp, grek := grekTable(t, have)
	if p, tg := effectstest.EoeCDPT(t, g, grek); p != 9 || tg != 9 {
		t.Fatalf("Grek with five differently named tokens is %d/%d, want 9/9", p, tg)
	}
	effectstest.DeclareAttack(t, g, opp.ID, grek)
	effectstest.PassPriorityAroundTable(t, g)
	got := grekTokens(g, me.ID)
	if got["Ogre Noble"] != 1 || len(got) != 6 {
		t.Fatalf("tokens %v, want the missing Ogre Noble made", got)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Ogre Noble" && (c.Power != 3 || c.Toughness != 3 || !c.HasColor("G") || !c.IsCreature() || !c.HasSubtype("Noble")) {
			t.Errorf("the Ogre Noble is %+v", c)
		}
	}
	if p, _ := effectstest.EoeCDPT(t, g, grek); p != 10 {
		t.Errorf("Grek is %d power with six differently named tokens, want 10", p)
	}
}

func TestGrekTheOgreMakesNothingWhenYouControlAllSix(t *testing.T) {
	have := []game.Card{
		effects.TokenCard("1/1 green Donkey"), effects.TokenCard("2/2 white Cat"), effects.TokenCard("3/3 green Ogre Noble"),
		effects.TokenCard("colorless Swamp land"), effects.FoodToken(), effects.GoldToken(), effects.TokenCard("2/2 white Cat"),
	}
	g, me, opp, grek := grekTable(t, have)
	if p, _ := effectstest.EoeCDPT(t, g, grek); p != 10 {
		t.Fatalf("Grek is %d power with six names among seven tokens, want 10", p)
	}
	effectstest.DeclareAttack(t, g, opp.ID, grek)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, c := range grekTokens(g, me.ID) {
		n += c
	}
	if n != 7 {
		t.Errorf("%d tokens after the attack, want the seven already there", n)
	}
}
