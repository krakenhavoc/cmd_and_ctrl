package effectstest

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// HexproofInReply has `p` cast Ranger's Guile on their own creature in reply
// to the top of the stack (+1/+1 and hexproof until end of turn) and resolves
// just that, so the spell or ability under it finds the target illegal.
func HexproofInReply(t *testing.T, g *game.Game, p *game.Player, creature uuid.UUID) {
	t.Helper()
	for i := 0; g.Seats[g.Turn.PriorityHolder].ID != p.ID; i++ {
		if i == len(g.Seats) {
			t.Fatal("the player never got priority")
		}
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	guile := CastFromHandForTest(t, g, p, "Ranger's Guile", "Instant", "{0}", "694cb93a-bcc5-44b0-a76c-19ae4a4e5e0f",
		game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: creature}}})
	for i := 0; g.Stack.Contains(guile); i++ {
		if i == 8 {
			t.Fatal("Ranger's Guile did not resolve")
		}
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
}
