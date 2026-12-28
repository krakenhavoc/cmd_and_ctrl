package testsst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Surgical Metamorph's except clause adds "artifact" in lower case, so the
// type is added beside the real one and in the wrong place.

const copyA9Metamorph = "4f328996-f9dd-4c7a-9548-bc4b9d0d943f"

func TestCopyA9MetamorphTypeLineIsWellFormed(t *testing.T) {
	for _, tc := range []struct{ name, oracle, typeLine, copied, want string }{
		{"control: Phyrexian Metamorph", effectstest.OracleMetamorph, "Artifact Creature — Phyrexian Shapeshifter", "Creature — Bear", "Artifact Creature — Bear"},
		{"Surgical Metamorph of a creature", copyA9Metamorph, "Artifact Creature — Phyrexian Shapeshifter", "Creature — Bear", "Artifact Creature — Bear"},
		{"Surgical Metamorph of an artifact creature", copyA9Metamorph, "Artifact Creature — Phyrexian Shapeshifter", "Artifact Creature — Golem", "Artifact Creature — Golem"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			orig := effectstest.SeedCopyableCreature(g, me.ID, "Copied Thing", tc.copied, 2, 2)
			id := effectstest.CastCatalogSpell(t, g, "Metamorph", tc.typeLine, tc.oracle, nil)
			effectstest.ResolveWithCopyChoice(t, g, orig)
			c := effectstest.CopyBattlefieldCard(t, g, id)
			if c.TypeLine != tc.want {
				t.Errorf("type line %q, want %q", c.TypeLine, tc.want)
			}
		})
	}
}
