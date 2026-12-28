package testsg

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// granted_copy_costs_test.go — replicate and casualty a permanent gives the
// spells its controller casts (CR 702.56, CR 702.153): Djinn Illuminatus,
// Threefold Signal, Anhelo and Silverquill, cast through the engine.

const (
	gccDjinnOracle = "d7dcf1be-2779-419d-8c90-03800f9e7ea2"
)

func gccDjinn(g *game.Game, me *game.Player) uuid.UUID {
	return effectstest.PushCatalogPermanent(g, me.ID, "Djinn Illuminatus", "Creature — Djinn", gccDjinnOracle, false)
}

// gccCast casts `id` at the first opponent.
func gccCast(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID, params game.CastSpellParams) error {
	t.Helper()
	params.Strict = true
	params.Targets = []game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[1].ID}}
	return g.CastSpell(me.ID, id, params)
}

// gccOffered is the keys of the optional costs `card` offers `me` now.
func gccOffered(g *game.Game, me *game.Player, card uuid.UUID) []string {
	var keys []string
	g.WithWriteLock(func() {
		c, _ := g.LookupCardForEffect(card)
		for _, oc := range g.OptionalCostsForCastLocked(me.ID, c) {
			keys = append(keys, oc.Key)
		}
	})
	return keys
}

// CR 118.6: a cost based on the mana cost of an object with no mana cost is
// unpayable, so a suspend card cast without paying its mana cost has Djinn
// Illuminatus's replicate and cannot pay it. It used to be free.
func TestDjinnReplicateCannotBePaidForASpellWithNoManaCost(t *testing.T) {
	for _, tc := range []struct {
		name, cost string
		want       []string
	}{
		{"no mana cost", "", nil},
		{"a mana cost of {0}", "{0}", []string{game.ReplicateKey}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			effectstest.AdvanceToMain(t, g)
			gccDjinn(g, me)
			c := game.NewCard("Suspended Bolt", me.ID)
			c.TypeLine, c.OracleID, c.ManaCost, c.Layout = "Instant", effectstest.LightningBoltOracle, tc.cost, "normal"
			g.WithWriteLock(func() {
				g.Exile.PushTop(c)
				g.GrantCastPermissionOverCardForEffect(c.InstanceID, game.CastPermission{Player: me.ID, Cost: "{0}"})
			})
			if keys := gccOffered(g, me, c.InstanceID); !slices.Equal(keys, tc.want) {
				t.Errorf("offered %v, want %v", keys, tc.want)
			}
			before := opp.Life
			err := gccCast(t, g, me, c.InstanceID, game.CastSpellParams{OptionalCosts: []int{0, 0, 0}, FromZone: string(game.ZoneExile)})
			if (err == nil) != (len(tc.want) > 0) {
				effectstest.SqResolveAll(t, g, me)
				t.Fatalf("cast paying replicate three times: err %v; the opponent lost %d", err, before-opp.Life)
			}
		})
	}
}
