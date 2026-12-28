package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "If you would lose unspent mana, that mana becomes colorless instead" has no
// "as steps and phases end" in it, so an effect that makes the player lose the
// mana (Mana Short, Drain Power) converts it too. Upwelling and Omnath, Locus of
// Mana keep mana only as steps and phases end, and stop neither card.
func TestManaThatWouldBeLostToAnEffectIsConverted(t *testing.T) {
	const manaShort, drainPower = "48207d1c-448a-4e1b-974a-642dfea75933", "0669172d-396b-4f5a-9703-129c5c849b55"
	for _, tc := range []struct {
		name, typeLine, oracle string
		left                   string
	}{
		{"Kruphix, God of Horizons", "Legendary Enchantment Creature — God", "b2cefcd6-4b81-479c-86ff-1695b836972c", "C"},
		{"Horizon Stone", "Artifact", "add46292-470e-47fa-a261-4884d02e65fe", "C"},
		{"Ozai, the Phoenix King", "Legendary Creature — Human Noble", "7472af8e-2e93-43b2-bc32-a3741f6d7502", "R"},
		{"Omnath, Locus of All", "Legendary Creature — Phyrexian Elemental", "26445dc7-8363-4205-aee8-1cafeb4ba4c0", "B"},
		{"Upwelling", "Enchantment", "420ff0f4-6056-4b40-9a28-fd4c23d6b81c", ""},
		{"Omnath, Locus of Mana", "Legendary Creature — Elemental", "9da896e1-2256-425b-b801-1ae6f0470559", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, spell := range []struct{ name, typeLine, oracle string }{
				{"Mana Short", "Instant", manaShort},
				{"Drain Power", "Sorcery", drainPower},
			} {
				g := effectstest.NewCatalogGame(t)
				me, opp := g.Seats[0], g.Seats[1]
				effectstest.SeedPermanentWithOracle(g, opp.ID, tc.name, tc.typeLine, tc.oracle)
				effectstest.CastCatalogSpell(t, g, spell.name, spell.typeLine, spell.oracle,
					[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
				// Floated after the cast: pools empty between steps. The
				// {G}'s restriction stays with it (Kruphix's ruling).
				g.WithWriteLock(func() {
					opp.ManaPool.AddMana(
						game.ManaToken{Color: "G", Source: uuid.New(), Restrictions: []string{game.ManaRestrictCast}},
						game.ManaToken{Color: "G", Source: uuid.New()})
				})
				effectstest.PassPriorityAroundTable(t, g)

				if tc.left == "" {
					if n := opp.ManaPool.Total(); n != 0 {
						t.Errorf("%s: %d mana left, want none", spell.name, n)
					}
					continue
				}
				if opp.ManaPool.Total() != 2 || opp.ManaPool.CountColor(tc.left) != 2 {
					t.Errorf("%s: pool = %+v, want two {%s}", spell.name, opp.ManaPool, tc.left)
				} else if len(opp.ManaPool[0].Restrictions) != 1 {
					t.Errorf("%s: the converted mana lost its restriction", spell.name)
				}
				if n := me.ManaPool.Total(); n != 0 {
					t.Errorf("%s: the caster has %d mana, want none: no mana was lost", spell.name, n)
				}
			}
		})
	}
}
