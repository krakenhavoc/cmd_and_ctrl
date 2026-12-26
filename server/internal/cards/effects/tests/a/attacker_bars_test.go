package testsa

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attacker_bars_test.go — #8392, ADR 0045's amendment of 2026-12-26: a
// blocker-side "can't block creatures with power 2 or less" rule on the
// wire, on each creature it binds, and still the rule the block check
// enforces.

const (
	barsSidarKondo   = "331b6834-6bb4-40fa-b80b-22d67b34734f"
	barsIronclawOrcs = "c645a616-0d7d-416c-b5f3-057b3a1666a0"
)

// attackerBarsOf is the battlefield card's cant_block_attackers rows, in
// words.
func attackerBarsOf(t *testing.T, g *game.Game, id uuid.UUID) string {
	t.Helper()
	for _, c := range protocol.ViewOfGame(g).Battlefield.Cards {
		if c.InstanceID != id.String() {
			continue
		}
		out := ""
		for _, r := range c.CantBlockAttackers {
			out += fmt.Sprintf("[%s %d]", r.Kind, r.Amount)
		}
		return out
	}
	t.Fatalf("%s is not on the battlefield in the view", id)
	return ""
}

func wantAttackerBars(t *testing.T, g *game.Game, what string, id uuid.UUID, want string) {
	t.Helper()
	if got := attackerBarsOf(t, g, id); got != want {
		t.Errorf("%s: cant_block_attackers = %q, want %q", what, got, want)
	}
}

// refusal is the block check's answer for the pair.
func refusal(g *game.Game, attacker, blocker uuid.UUID) game.BlockReason {
	var out game.BlockReason
	g.ReadSnapshot(func() {
		var a, b *game.Card
		for i := range g.Battlefield.Cards {
			switch c := &g.Battlefield.Cards[i]; c.InstanceID {
			case attacker:
				a = c
			case blocker:
				b = c
			}
		}
		out = g.BlockPairRefusalLocked(a, b).Reason
	})
	return out
}

func TestSidarKondoListsItsRuleOnTheOpponentsGroundCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Sidar Kondo of Jamuraa", "Legendary Creature — Human Knight", barsSidarKondo, 2, 5)
	token := effectstest.B12Creature(g, me.ID, "Vampire", "Token Creature — Vampire", 1, 1)
	big := effectstest.B12Creature(g, me.ID, "Ogre", "Creature — Ogre", 3, 3)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	flier := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Their Bird", TypeLine: "Creature — Bird", Power: 1, Toughness: 1,
		Keywords: []string{"flying"}, Owner: opp.ID, Controller: opp.ID,
	})
	wantAttackerBars(t, g, "an opponent's ground creature", theirs, "[power_at_most 2]")
	wantAttackerBars(t, g, "an opponent's flier", flier, "")
	wantAttackerBars(t, g, "the controller's own creature", mine, "")

	if got := refusal(g, token, theirs); got != game.BlockReasonCantBlockAttacker {
		t.Errorf("their Bear blocking the 1/1: %q, want %q", got, game.BlockReasonCantBlockAttacker)
	}
	if got := refusal(g, big, theirs); got != "" {
		t.Errorf("their Bear blocking the 3/3: %q, want no refusal", got)
	}
	if got := refusal(g, token, flier); got != "" {
		t.Errorf("their flier blocking the 1/1: %q, want no refusal", got)
	}
}

func TestIronclawOrcsListsItsOwnRule(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	orcs := effectstest.B12Push(g, opp.ID, "Ironclaw Orcs", "Creature — Orc", barsIronclawOrcs, 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	elf := effectstest.B12Creature(g, me.ID, "Elf", "Creature — Elf", 1, 1)
	wantAttackerBars(t, g, "Ironclaw Orcs", orcs, "[power_at_least 2]")
	wantAttackerBars(t, g, "another creature", bear, "")
	if got := refusal(g, bear, orcs); got != game.BlockReasonCantBlockAttacker {
		t.Errorf("the Orcs blocking a 2/2: %q, want %q", got, game.BlockReasonCantBlockAttacker)
	}
	if got := refusal(g, elf, orcs); got != "" {
		t.Errorf("the Orcs blocking a 1/1: %q, want no refusal", got)
	}
}
