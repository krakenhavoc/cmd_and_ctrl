package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_suggest_departed_power_8285_test.go — #8285: after a
// wipe, Juri, Master of the Revue's "it deals damage equal to its power"
// reads the power Juri last had on the battlefield (CR 608.2h), so the
// prompt's suggestion does not claim Cordial Vampire's counters raise it.

const (
	juriOracle           = "3364bad6-6d0a-4141-b410-86e3d9e1916e"
	cordialVampireOracle = "d61fb9e8-d05a-481a-a90f-5def300c9abb"
)

// useJuriAndCordialText answers oracletext with the two cards' printed
// text, as the Scryfall index does in production: the view's suggestion
// reads a trigger's printed clause.
func useJuriAndCordialText(t *testing.T) {
	t.Helper()
	texts := map[string]oracletext.Card{
		juriOracle: {Name: "Juri, Master of the Revue", Faces: []oracletext.Face{{Name: "Juri, Master of the Revue",
			Text: "Whenever you sacrifice a permanent, put a +1/+1 counter on Juri.\nWhen Juri dies, it deals damage equal to its power to any target."}}},
		cordialVampireOracle: {Name: "Cordial Vampire", Faces: []oracletext.Face{{Name: "Cordial Vampire",
			Text: "Whenever Cordial Vampire or another creature dies, put a +1/+1 counter on each Vampire you control."}}},
	}
	oracletext.SetSource(func(id uuid.UUID) (oracletext.Card, bool) {
		c, ok := texts[id.String()]
		return c, ok
	})
	t.Cleanup(func() { oracletext.SetSource(nil) })
}

func TestAWipeOverJuriSuggestsNoPowerRuleForItsLastKnownPower(t *testing.T) {
	useJuriAndCordialText(t)
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Juri, Master of the Revue", "Legendary Creature — Human Shaman", juriOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Cordial Vampire", "Creature — Vampire", cordialVampireOracle, false)
	effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.ToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Wrath of God", "Sorcery", effectstest.WrathOfGodOracle, nil)

	var order *game.PendingChoice
	for i := 0; i < 64 && order == nil; i++ {
		order = effectstest.TriggerOrderPrompt(g)
		if order != nil {
			break
		}
		picked := false
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoicePickTarget {
				if err := g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
					t.Fatalf("Juri's target: %v", err)
				}
				picked = true
				break
			}
		}
		if picked {
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	if order == nil {
		// Cordial Vampire's row declares no footprint, so the batch asks.
		// Should it ever stop asking, no suggestion is shown at all.
		return
	}
	v := protocol.ViewOfGame(g)
	for _, c := range v.PendingChoices {
		if c.ID != order.ID.String() {
			continue
		}
		if len(c.TriggerOrderSuggested) == 0 {
			t.Fatal("the prompt carries no suggestion")
		}
		if len(v.PendingTriggers) == 0 || v.PendingTriggers[0].AbilityText == "" {
			t.Fatal("the view carries no printed text for the batch: the test reads nothing")
		}
		if strings.Contains(c.TriggerOrderSuggestedWhy, "power") {
			t.Errorf("the suggestion says %q: Juri's power is last-known, and the counters can't raise it", c.TriggerOrderSuggestedWhy)
		}
		return
	}
	t.Fatal("the order prompt is not in the view")
}
