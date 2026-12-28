package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// token_added_made_like_the_others_test.go — "those tokens plus ..."
// (Chatterfang, Peregrin Took and the cards built like them). The ruling on
// Chatterfang: "The additional Squirrel tokens won't have any abilities the
// other tokens were created with. Anything else specified in the effect
// creating the token (such as tapped, attacking, "That token gains haste," or
// "Exile that token at end of combat") applies to both the original tokens and
// the Squirrels." Peregrin Took, Worldwalker Helm, Stridehangar Automaton,
// Queen Allenal and Donatello, the Brains have the same ruling.

const (
	tamlChatterfang = "f15b3b76-d38a-48db-bb44-3296183c8641"
	tamlPeregrin    = "188da0ad-8524-4fb2-915e-1876dc9df89f"
	tamlDonatello   = "1ba2f763-5895-4663-b38f-95591ebb2ef4"
	tamlGarrison    = "7cb29569-48e1-4782-9906-fad155ebfafe"
	tamlBrimaz      = "49471b65-be9d-4ded-b2e5-dfc81b306b54"
	tamlVisitation  = "5917216f-5b42-41fa-8976-401bdbeb782e"
	tamlSeedshark   = "837c5d0e-0a33-4f9d-ae25-68a687bdf640"
)

func tamlPut(g *game.Game, controller uuid.UUID, oracle, name string, power, toughness int) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, OracleID: oracle, TypeLine: "Legendary Creature — Test",
		Power: power, Toughness: toughness, Owner: controller, Controller: controller,
	})
}

func tamlNamed(g *game.Game, controller uuid.UUID, name string) []game.Card {
	var out []game.Card
	for _, c := range effectstest.TctTokens(g, controller) {
		if c.Name == name {
			out = append(out, c)
		}
	}
	return out
}

// tamlSettle settles the stack, sending every token a card asks about at the
// first thing it could attack.
func tamlSettle(t *testing.T, g *game.Game, chooser uuid.UUID) {
	t.Helper()
	for i := 0; i < 16; i++ {
		effectstest.TctSettle(t, g, chooser)
		var ask *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoicePayAmount {
				ask = c
			}
		}
		if ask == nil {
			return
		}
		if err := g.ResolvePayAmount(ask.ID, ask.Chooser, ask.PayAmount.Max); err != nil {
			t.Fatalf("ResolvePayAmount: %v", err)
		}
	}
	t.Fatal("the attack questions never ended")
}

func TestAddedTokensAreTappedAndAttackingWithTheOthers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, foe := g.Seats[0], g.Seats[1]
	tamlPut(g, me.ID, tamlChatterfang, "Chatterfang, Squirrel General", 3, 3)
	garrison := tamlPut(g, me.ID, tamlGarrison, "Hanweir Garrison", 2, 3)
	effectstest.Pr7bAttack(t, g, foe.ID, garrison)
	tamlSettle(t, g, me.ID)

	if n := len(tamlNamed(g, me.ID, "Human")); n != 2 {
		t.Fatalf("%d Humans, want 2", n)
	}
	squirrels := tamlNamed(g, me.ID, "Squirrel")
	if len(squirrels) != 2 {
		t.Fatalf("%d Squirrels, want 2", len(squirrels))
	}
	for _, c := range squirrels {
		if !c.Tapped || c.AttackingTarget != foe.ID {
			t.Errorf("Squirrel tapped=%v attacking=%v, want tapped and attacking the player the Humans attack", c.Tapped, c.AttackingTarget)
		}
	}
}

func TestAddedArtifactTokenIsTappedButNotAttacking(t *testing.T) {
	for _, c := range []struct{ oracle, name, token string }{
		{tamlPeregrin, "Peregrin Took", "Food"},
		{tamlDonatello, "Donatello, the Brains", "Mutagen"},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, foe := g.Seats[0], g.Seats[1]
			tamlPut(g, me.ID, c.oracle, c.name, 2, 3)
			garrison := tamlPut(g, me.ID, tamlGarrison, "Hanweir Garrison", 2, 3)
			effectstest.Pr7bAttack(t, g, foe.ID, garrison)
			tamlSettle(t, g, me.ID)

			added := tamlNamed(g, me.ID, c.token)
			if len(added) != 1 {
				t.Fatalf("%d %s tokens, want 1", len(added), c.token)
			}
			if !added[0].Tapped {
				t.Errorf("the %s entered untapped, want tapped like the Humans", c.token)
			}
			if added[0].AttackingTarget != uuid.Nil {
				t.Errorf("the %s is attacking, and it is not a creature", c.token)
			}
		})
	}
}

func TestAddedTokensBlockWithTheOthers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, foe := g.Seats[0], g.Seats[1]
	tamlPut(g, foe.ID, tamlChatterfang, "Chatterfang, Squirrel General", 3, 3)
	brimaz := tamlPut(g, foe.ID, tamlBrimaz, "Brimaz, King of Oreskos", 3, 4)
	attacker := effectstest.SeedCreature(g, "Bear", me.ID)
	effectstest.Pr7bAttack(t, g, foe.ID, attacker)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{brimaz: attacker})
	effectstest.TctSettle(t, g, foe.ID)

	squirrels := tamlNamed(g, foe.ID, "Squirrel")
	if len(squirrels) != 1 {
		t.Fatalf("%d Squirrels, want 1", len(squirrels))
	}
	if squirrels[0].BlockingTarget != attacker {
		t.Error("the Squirrel is not blocking the creature the Cat Soldier blocks")
	}
}

func TestAddedTokensEnterWithTheOthersCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	tamlPut(g, me.ID, tamlChatterfang, "Chatterfang, Squirrel General", 3, 3)
	tamlPut(g, me.ID, tamlSeedshark, "Chrome Host Seedshark", 2, 4)
	if _, err := effectstest.RprB19Cast(t, g, me, "Plain Sorcery", "Sorcery", "{1}{G}", "", "{G}{G}", game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.TctSettle(t, g, me.ID)
	for _, name := range []string{"Incubator", "Squirrel"} {
		toks := tamlNamed(g, me.ID, name)
		if len(toks) != 1 {
			t.Fatalf("%d %s tokens, want 1", len(toks), name)
		}
		if n := toks[0].Counters[game.CounterPlusOne]; n != 2 {
			t.Errorf("the %s has %d +1/+1 counters, want 2", name, n)
		}
	}
}

// Divine Visitation's Angel is still a token created with Saproling Burst:
// "When Saproling Burst leaves the battlefield, destroy all tokens created
// with Saproling Burst." What the token was turned into doesn't matter, as the
// ruling on Tombstone Stairwell says of a changed name.
func TestAngelMadeBySaprolingBurstDiesWithIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	burst := effectstest.B38CastCreature(t, g, "Saproling Burst", "Enchantment", "7b31ecf8-5266-4376-ace0-8b873706c4ea", 0, 0)
	effectstest.PushTokenReplacementCard(g, tamlVisitation, "Divine Visitation", "Enchantment", me.ID)
	if err := g.ActivateCatalogAbility(me.ID, burst, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.TctSettle(t, g, me.ID)
	if n := len(tamlNamed(g, me.ID, "Angel")); n != 1 {
		t.Fatalf("%d Angels, want 1", n)
	}
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(burst) })
	effectstest.TctSettle(t, g, me.ID)
	if n := len(tamlNamed(g, me.ID, "Angel")); n != 0 {
		t.Errorf("%d Angels outlived the Burst that made them, want 0", n)
	}
}
