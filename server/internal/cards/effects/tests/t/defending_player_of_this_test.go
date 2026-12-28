package testst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// A creature that is no longer attacking still has the defending player it had
// (CR 508.5): one that died after its trigger went on the stack asks, or hits,
// the player it was attacking.
func TestDefendingPlayerIsStillTheOneACreatureThatDiedWasAttacking(t *testing.T) {
	for _, comesBack := range []bool{false, true} {
		for _, name := range []string{"Sibilant Spirit", "Robber Fly"} {
			g := effectstest.NewCatalogGame(t)
			me, opp := effectstest.SeatsForCombat(g)
			effectstest.AdvanceToMain(t, g)
			oracle := map[string]string{"Sibilant Spirit": "9798d307-a44a-4f44-94c7-03e499b94962", "Robber Fly": "0d44d4f3-9713-4d18-a985-9e7ff0df85d3"}[name]
			id := effectstest.B12Push(g, me.ID, name, "Creature — Insect Spirit", oracle, 1, 9)
			effectstest.UntapForTest(g, id)
			blocker := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Flier", TypeLine: "Creature — Bird", Toughness: 9, Keywords: []string{"flying"}})
			if name == "Robber Fly" {
				block(t, g, opp, id, blocker)
			} else {
				effectstest.DeclareAttack(t, g, opp.ID, id)
			}
			if effectstest.StackFullyEmpty(g) {
				t.Fatalf("%s: setup: no trigger on the stack", name)
			}
			if comesBack {
				diesAndIsReanimated(t, g, me.ID, id)
			} else {
				g.WithWriteLock(func() {
					if err := g.SacrificePermanentForEffect(id); err != nil {
						t.Fatal(err)
					}
				})
			}
			hand := effectstest.HandCardForTest(opp, "Old Card", "Sorcery", "")
			effectstest.PassPriorityAroundTable(t, g)
			switch name {
			case "Sibilant Spirit":
				if effectstest.ConfirmChoiceFor(g, opp.ID) == nil {
					t.Errorf("%s, came back %v: the defending player was not offered the card", name, comesBack)
				}
			case "Robber Fly":
				if opp.Hand.Contains(hand) {
					t.Errorf("%s, came back %v: the defending player did not discard", name, comesBack)
				}
			}
		}
	}
}
