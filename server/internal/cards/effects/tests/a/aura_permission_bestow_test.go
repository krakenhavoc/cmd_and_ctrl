package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestAuraPermissionOpensABestowCast: a card with bestow cast for its bestow
// cost is an Aura spell, and only that spell's characteristics decide whether
// it can be cast (CR 702.103b, 702.103d). So "cast an Aura spell from your
// graveyard" and "cast Aura spells from the top of your library" open it, and
// they still don't open the same card as a creature spell.
func TestAuraPermissionOpensABestowCast(t *testing.T) {
	const satyrOracle = "aedcd2fb-813a-4915-b7b9-ac7479863462"
	for _, tc := range []struct{ name, typeLine, oracle, zone string }{
		{"Danitha, New Benalia's Light", "Legendary Creature — Human Knight", "971b30a8-4ab4-4e96-9d50-597da4d52994", "graveyard"},
		{"Galea, Kindler of Hope", "Legendary Creature — Elf Knight", "30c0df75-9822-4016-a52b-d2e69dd58124", "library"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			effectstest.ToMain(t, g)
			effectstest.PushTopSource(t, g, me.ID, tc.name, tc.typeLine, tc.oracle)
			bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
			satyr := game.Card{
				InstanceID: uuid.New(), Name: "Boon Satyr", TypeLine: "Enchantment Creature — Satyr",
				OracleID: satyrOracle, ManaCost: "{1}{G}{G}", Colors: []string{"G"}, Power: 4, Toughness: 2,
				Owner: me.ID, Controller: me.ID,
			}
			if tc.zone == "graveyard" {
				me.Graveyard.PushTop(satyr)
			} else {
				me.Library.PushTop(satyr)
			}
			effectstest.B06AddMana(me, "G", "G", "G", "G", "G")

			if err := g.CastSpell(me.ID, satyr.InstanceID, game.CastSpellParams{FromZone: tc.zone, Strict: true}); err == nil {
				t.Fatal("cast as a creature spell under a permission for Aura spells")
			}
			// One offer, the bestowed one: the enumerator never lists a cast the
			// engine refuses, and the creature cast was refused above.
			if !effectstest.EnumeratedFor(g, me.ID, satyr.InstanceID) {
				t.Error("the bestowed cast is not offered")
			}
			if err := g.CastSpell(me.ID, satyr.InstanceID, game.CastSpellParams{
				FromZone: tc.zone, Strict: true, AlternativeCost: game.BestowKey,
				Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
			}); err != nil {
				t.Fatalf("cast bestowed from the %s: %v", tc.zone, err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if s := effectstest.ReadBestowState(g, satyr.InstanceID); !s.OnBattlefield || !s.Aura || s.AttachedTo != bear {
				t.Errorf("after resolving: %+v, want an Aura on the Bear", s)
			}
		})
	}
}
