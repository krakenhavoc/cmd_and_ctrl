package effectstest

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// SenTripletsResolve puts the Triplets under seat 1 and walks to seat 1's
// upkeep, answering the trigger's target prompt with seat 2. It checks
// that the prompt offers opponents only.
func SenTripletsResolve(t *testing.T, g *game.Game) (me, opp, third *game.Player) {
	t.Helper()
	me, opp, third = g.Seats[1], g.Seats[2], g.Seats[3]
	B12Push(g, me.ID, "Sen Triplets", "Legendary Artifact Creature — Human Wizard", "f0c5864f-83c3-4d99-8f97-0ab92608fff3", 3, 3)
	AdvanceToUpkeepOf(t, g, 1)
	for i := 0; i < 16; i++ {
		PassPriorityAroundTable(t, g)
		if p := LatestPickTarget(g, me.ID); p != nil {
			if slices.Contains(p.PickTargetPlayers, me.ID) {
				t.Fatal("the trigger offered its controller as the target opponent")
			}
			if !slices.Contains(p.PickTargetPlayers, opp.ID) {
				t.Fatalf("the trigger did not offer the opponent: %v", p.PickTargetPlayers)
			}
			if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
				t.Fatalf("ResolvePickTarget: %v", err)
			}
			continue
		}
		if StackFullyEmpty(g) {
			break
		}
	}
	if !StackFullyEmpty(g) {
		t.Fatal("the trigger did not resolve")
	}
	if g.Turn.Step != game.StepUpkeep || g.Turn.ActiveSeat != 1 {
		t.Fatalf("left the upkeep: step %v, seat %d", g.Turn.Step, g.Turn.ActiveSeat)
	}
	return me, opp, third
}
