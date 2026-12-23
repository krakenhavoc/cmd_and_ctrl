package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_removal_row_test.go is Config.RemovalRowsHarmOwn (#3615 judged27):
// an undeclared destroy row's pick of the bot's own permanent is harm.

const sealLabel = "Sacrifice this enchantment: Destroy target artifact or enchantment."

// sealOfCleansing is self_target_sacrifice_test.go's.

func noOwnRemovalHarm() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.RemovalRowsHarmOwn = false
	return heuristic.NewWithConfig(c)
}

func sealMove(t *testing.T, seal, target, label string) legal.Move {
	return activateMove(t, 0, seal, "Seal of Cleansing: "+sealLabel+" targeting "+label,
		nil, map[string]string{"kind": "card", "id": target})
}

// judged27's judged-224d5b5e-877-s1 (#7274, seed 286011, round 6): in its own main phase 2 the
// bot's only picks were its own Arcane Signet and the Seal itself, and it
// sacrificed the Seal to destroy the Signet. It passes now. Off, it
// destroys the Signet again.
func TestASealDoesNotDestroyTheBotsOwnSignet(t *testing.T) {
	seal := sealOfCleansing(cardID(1))
	signet := artifact(cardID(2), 0, "Arcane Signet")
	in := input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(seal, signet, land(cardID(3), 0)),
		withTurn(6, 0, "postcombat_main")),
		passMove(0),
		sealMove(t, seal.InstanceID, signet.InstanceID, "Arcane Signet"),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want to keep its own Signet", got)
	}
	if got := chose(t, in, decide(t, noOwnRemovalHarm(), in)); got == "Pass priority" {
		t.Errorf("with RemovalRowsHarmOwn off the heuristic passed too; the test shows nothing")
	}
}

// An opponent's artifact is still the Seal's pick, over the bot's own.
func TestASealStillDestroysAnOpponentsArtifact(t *testing.T) {
	seal := sealOfCleansing(cardID(1))
	signet := artifact(cardID(2), 0, "Arcane Signet")
	ring := artifact(cardID(3), 1, "Sol Ring")
	in := input(0, newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(seal, signet, ring, land(cardID(4), 0)),
		withTurn(6, 0, "postcombat_main")),
		passMove(0),
		sealMove(t, seal.InstanceID, signet.InstanceID, "Arcane Signet"),
		sealMove(t, seal.InstanceID, ring.InstanceID, "Sol Ring"),
	)
	got := chose(t, in, decide(t, heuristic.New(), in))
	if got == "Seal of Cleansing: "+sealLabel+" targeting Arcane Signet" {
		t.Errorf("the heuristic destroyed its own Signet with the opponent's Sol Ring on offer")
	}
}
