package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func attchkRole(t *testing.T, g *game.Game, kind effects.RoleKind, host, who uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		ctx := effects.NewContext(g, &game.StackItem{Controller: who})
		if err := (effects.CreateRoleToken{Role: kind, Host: host}).Apply(ctx); err != nil {
			t.Fatalf("CreateRoleToken: %v", err)
		}
	})
}

// CR 303.4i: a Role token that would enter attached to a creature it can't
// enchant isn't created, so a Wicked Role drains nobody.
func TestNoRoleForACreatureItCannotEnchant(t *testing.T) {
	for _, tc := range []struct {
		name string
		bar  func(t *testing.T, g *game.Game, me, bear uuid.UUID)
	}{
		{"protection from black", func(t *testing.T, g *game.Game, me, bear uuid.UUID) {
			attchkEquip(t, g, me, "Sword of Feast and Famine", attchkFeastAndFamine, bear)
		}},
		{"can't be enchanted by other Auras", func(t *testing.T, g *game.Game, me, bear uuid.UUID) {
			attchkAttach(t, g, attchkAura(g, me, "Anti-Magic Aura", "6f78c1e2-e38f-431b-8864-8aad982e9912", "U"), bear)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			bear := effectstest.SeedBear(g, me.ID)
			tc.bar(t, g, me.ID, bear)
			attchkSettle(t, g)

			life, before := opp.Life, len(g.Events)
			attchkRole(t, g, effects.RoleWicked, bear, me.ID)
			attchkSettle(t, g)
			if opp.Life != life {
				t.Errorf("life %d -> %d from a Role that was never created", life, opp.Life)
			}
			if n := effectstest.CountCatalogEvents(g, game.EventETB, before); n != 0 {
				t.Errorf("%d permanents entered, want none", n)
			}
		})
	}
}
