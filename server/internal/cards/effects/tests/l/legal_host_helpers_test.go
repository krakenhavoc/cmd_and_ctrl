package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// legal_host_helpers_test.go: boards for the CR 704.5m, 704.5n and
// 704.5z tests in this package's legal_host_*_test.go files.

const (
	attchkFeastAndFamine = "d0901053-6de0-46d0-9ee3-8d40510236c1" // protection from black and from green
	attchkFireAndIce     = "2ccdc60a-49a9-44b9-a7af-0ebf18b26785" // protection from red and from blue
	attchkLightAndShadow = "01c8a554-45a6-46ca-b40a-af0fd4529e40" // protection from white and from black
	attchkPacifism       = "5f5e0b10-c8cf-450c-bfd3-bcb0528ec330"
	attchkWargear        = "c48cf069-eb20-4a61-b58c-b031ec22a5f0"
	attchkPenumbra       = "5cce6146-94a6-442e-9890-6f2914cbcebb"
	attchkMarch          = "51092634-308e-4779-aa51-182715dbc734"
)

// attchkPush puts a permanent on the battlefield under `who`.
func attchkPush(g *game.Game, who uuid.UUID, c game.Card) uuid.UUID {
	c.InstanceID, c.Owner, c.Controller = uuid.New(), who, who
	return effectstest.PushBattlefieldCardWithTimestamp(g, c)
}

func attchkAura(g *game.Game, who uuid.UUID, name, oracle, color string) uuid.UUID {
	return attchkPush(g, who, game.Card{Name: name, TypeLine: "Enchantment — Aura", OracleID: oracle, Colors: []string{color}})
}

func attchkAttach(t *testing.T, g *game.Game, what, host uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(what, game.TargetRef{Kind: game.TargetCard, ID: host}); err != nil {
			t.Fatalf("attach: %v", err)
		}
	})
}

// attchkEquip puts an Equipment on the battlefield attached to `host`.
func attchkEquip(t *testing.T, g *game.Game, who uuid.UUID, name, oracle string, host uuid.UUID) uuid.UUID {
	t.Helper()
	id := effectstest.SeedEquipment(g, who, name, oracle)
	attchkAttach(t, g, id, host)
	return id
}

// attchkSettle runs the state-based check and resolves what it triggered.
func attchkSettle(t *testing.T, g *game.Game) {
	t.Helper()
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
}

func attchkCountNamed(g *game.Game, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			n++
		}
	}
	return n
}

// attchkFinishTurn plays the active player's turn out, with a hand too small
// to owe a cleanup discard.
func attchkFinishTurn(t *testing.T, g *game.Game) {
	t.Helper()
	seat := g.Turn.ActiveSeat
	g.Seats[seat].Hand.Cards = g.Seats[seat].Hand.Cards[:3]
	for i := 0; i < 400 && g.Turn.ActiveSeat == seat; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass priority in %s: %v", g.Turn.Step, err)
		}
	}
	if g.Turn.ActiveSeat == seat {
		t.Fatal("the turn never ended")
	}
}
