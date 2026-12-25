package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_leaver_loses_life_8295_test.go — #8295, ADR
// 0018's thirty-seventh amendment: "whenever a creature an opponent
// controls dies, that player loses 2 life" reads its loser off the
// triggering exit, so it declares a footprint and a wipe beside Blood
// Artist asks only when the order can change something.

const (
	massacreWurmOracle        = "93cf50cf-0ecc-4d3e-abea-778c1ebacec4"
	archfiendOfTheDrossOracle = "9188031e-1c24-4981-a3d2-461a2bf917b6"
	bloodArtistOracle8295     = "310f141c-7f37-4729-aed6-dd9c09db448d"
)

// wipe8295 casts Wrath of God and passes until an order prompt opens or
// the stack is empty, aiming every Blood Artist drain at opp.
func wipe8295(t *testing.T, g *game.Game, opp *game.Player) *game.PendingChoice {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, "Wrath of God", "Sorcery", effectstest.WrathOfGodOracle, nil)
	for i := 0; i < 64; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			return ch
		}
		picked := false
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoicePickTarget {
				if err := g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
					t.Fatalf("Blood Artist's target: %v", err)
				}
				picked = true
				break
			}
		}
		if picked {
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return nil
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the wipe did not settle")
	return nil
}

func TestTheLeaverControllerLosesLifeDeclaresItsStep(t *testing.T) {
	for _, c := range []struct{ name, oracle string }{
		{"Massacre Wurm", massacreWurmOracle},
		{"Archfiend of the Dross", archfiendOfTheDrossOracle},
	} {
		found := false
		for _, row := range game.CatalogTriggers(c.oracle) {
			if len(row.Footprint) == 1 && row.Footprint[0].Kind == game.FootprintLeaverControllerLosesLife && row.Footprint[0].N == 2 {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no row declares FootprintLeaverControllerLosesLife 2", c.name)
		}
	}
}

// The issue's board: a wipe over Massacre Wurm and Blood Artist and an
// opponent's two Bears. Every item only moves life and nobody can reach
// 0, so there is no prompt, and the opponent loses 2 for each Bear and
// 1 for each of the four drains.
func TestAWipeOverMassacreWurmAndBloodArtistDoesNotAsk(t *testing.T) {
	for _, c := range []struct{ name, typeLine, oracle string }{
		{"Massacre Wurm", "Creature — Phyrexian Wurm", massacreWurmOracle},
		{"Archfiend of the Dross", "Creature — Phyrexian Demon", archfiendOfTheDrossOracle},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.PushCatalogPermanent(g, me.ID, c.name, c.typeLine, c.oracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle8295, false)
			effectstest.PushVanillaCreature(g, opp.ID, "Bear A", 2, 2)
			effectstest.PushVanillaCreature(g, opp.ID, "Bear B", 2, 2)
			effectstest.ToMain(t, g)
			life, oppLife := me.Life, opp.Life
			if ch := wipe8295(t, g, opp); ch != nil {
				t.Fatalf("the wipe asked: %q", ch.TriggerOrderWhy)
			}
			if opp.Life != oppLife-8 || me.Life != life+4 {
				t.Errorf("opponent %d → %d, me %d → %d; want -8 and +4", oppLife, opp.Life, life, me.Life)
			}
		})
	}
}

// An opponent who could reach 0 partway through still makes it ask: a
// Blood Artist drain aimed at them after the loss that ends them does
// nothing, and the gain that comes with it is still made.
func TestAWipeOverMassacreWurmStillAsksWhenTheLoserCanLeave(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Massacre Wurm", "Creature — Phyrexian Wurm", massacreWurmOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle8295, false)
	effectstest.PushVanillaCreature(g, opp.ID, "Bear A", 2, 2)
	effectstest.PushVanillaCreature(g, opp.ID, "Bear B", 2, 2)
	effectstest.ToMain(t, g)
	opp.Life = 3
	ch := wipe8295(t, g, opp)
	if ch == nil {
		t.Fatal("an opponent at 3 can leave the game partway through: the batch must ask")
	}
	if want := opp.Name + " could leave the game partway through these triggers, which changes what the rest do."; ch.TriggerOrderWhy != want {
		t.Errorf("the prompt says %q, want %q", ch.TriggerOrderWhy, want)
	}
}
