package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap130_fuller_row_test.go — tap130 (#10361). Chromatic Lantern
// gives Ancient Tomb a painless "{T}: Add one mana of any color" beside
// its own {C}{C} with 2 damage. Seed 1301104 t48: Horizon Stone {5} from
// Thran Dynamo, the Tomb and a Treasure, Lantern already tapped, booked
// the Tomb's one and cracked the Treasure. Without Lantern the Tomb's
// {C}{C} pays and the Treasure stays; an added row must not make the
// payment dearer.

const (
	tap130TombOracle    = "23467047-6dba-4498-b783-1ebc4f74b8c2"
	tap130DynamoOracle  = "a699c663-8131-4045-9265-a83e86609374"
	tap130LanternOracle = "539f5396-d99a-417d-a84c-dff7930b5900"
)

// tap130Board seats Ancient Tomb, a Treasure and `others` (catalog
// permanents by name and oracle), with a tapped Chromatic Lantern when
// `lantern`, and a `cost` artifact in hand.
func tap130Board(t *testing.T, lantern bool, cost string, others ...[3]string) (g *game.Game, me *game.Player, tomb, treasure, spell uuid.UUID) {
	t.Helper()
	g, me, _ = effectstest.SpendTable(t)
	tomb = effectstest.PushCatalogPermanent(g, me.ID, "Ancient Tomb", "Land", tap130TombOracle, false)
	for _, o := range others {
		effectstest.PushCatalogPermanent(g, me.ID, o[0], o[1], o[2], false)
	}
	if lantern {
		l := effectstest.PushCatalogPermanent(g, me.ID, "Chromatic Lantern", "Artifact", tap130LanternOracle, false)
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == l {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	}
	treasure = effectstest.PushToken(g, me.ID, effects.TreasureToken())
	spell = effectstest.HandSpell(me, "Test Stone", "Artifact", cost)
	return g, me, tomb, treasure, spell
}

func TestAutoTapPaysAncientTombsFullerRowBeforeATreasureUnderLantern(t *testing.T) {
	for _, lantern := range []bool{false, true} {
		g, me, tomb, treasure, spell := tap130Board(t, lantern, "{5}", [3]string{"Thran Dynamo", "Artifact", tap130DynamoOracle})
		life := me.Life
		tap41Cast(t, g, me, spell, "{5}")
		if !g.Battlefield.Contains(treasure) {
			t.Errorf("lantern %v: {5} from Thran Dynamo and Ancient Tomb cracked the Treasure", lantern)
		}
		assertTapped(t, g, tomb, true, "Ancient Tomb")
		if lost := life - me.Life; lost != 2 {
			t.Errorf("lantern %v: lost %d life, want the Tomb's 2", lantern, lost)
		}
	}
}

// Guards. {3} from the Tomb and a Treasure: the Tomb's two can't pay
// alone, so the Treasure is still cracked. And a plan that sacrifices
// nothing is left as it was: Thran Dynamo, the Tomb's painless one and
// Wastes pay {5} with no life.
func TestAutoTapFullerRowStillCracksATreasureItCantReplace(t *testing.T) {
	g, me, _, treasure, spell := tap130Board(t, true, "{3}")
	tap41Cast(t, g, me, spell, "{3}")
	if g.Battlefield.Contains(treasure) {
		t.Error("{3} from Ancient Tomb and a Treasure: the Treasure was kept and the cost unpaid")
	}
	g, me, _, treasure, spell = tap130Board(t, true, "{5}", [3]string{"Thran Dynamo", "Artifact", tap130DynamoOracle}, [3]string{"Wastes", "Basic Land — Wastes", ""})
	life := me.Life
	tap41Cast(t, g, me, spell, "{5} beside Wastes")
	if !g.Battlefield.Contains(treasure) || life != me.Life {
		t.Errorf("{5} from Dynamo, the Tomb's Lantern mana and Wastes: Treasure kept %v, life lost %d, want kept and 0",
			g.Battlefield.Contains(treasure), life-me.Life)
	}
}
