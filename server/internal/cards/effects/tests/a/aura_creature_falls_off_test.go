package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestAuraThatIsACreatureEnchantsNothing: Mycosynth Lattice makes every
// permanent an artifact and March of the Machines makes every noncreature
// artifact a creature, so an Aura on the battlefield is a creature too and
// can't enchant anything. A true Aura is put into its owner's graveyard
// (CR 303.4d). A bestowed one becomes unattached, which ends its being an
// Aura (CR 702.103f), so it stays as the creature it is.
func TestAuraThatIsACreatureEnchantsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	pacifism := game.Card{
		InstanceID: uuid.New(), Name: "Pacifism", TypeLine: "Enchantment — Aura", ManaCost: "{1}{W}",
		OracleID: "5f5e0b10-c8cf-450c-bfd3-bcb0528ec330", Colors: []string{"W"}, Owner: me.ID, Controller: me.ID,
	}
	effectstest.ToMain(t, g)
	me.Hand.PushTop(pacifism)
	if err := g.CastSpell(me.ID, pacifism.InstanceID, game.CastSpellParams{Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("cast Pacifism: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	satyr := game.Card{
		InstanceID: uuid.New(), Name: "Boon Satyr", TypeLine: "Enchantment Creature — Satyr", ManaCost: "{1}{G}{G}",
		OracleID: "aedcd2fb-813a-4915-b7b9-ac7479863462", Colors: []string{"G"}, Power: 4, Toughness: 2, Owner: me.ID, Controller: me.ID,
	}
	me.Hand.PushTop(satyr)
	effectstest.CastBestowed(t, g, satyr.InstanceID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.EffectivePower(t, g, bear); p != 6 {
		t.Fatalf("the enchanted Bear's power is %d, want 2+4", p)
	}

	for _, c := range []struct{ name, typeLine, cost, oracle string }{
		{"Mycosynth Lattice", "Artifact", "{6}", "ae1f2ab5-c6a5-4d49-a746-3cb4668bf805"},
		{"March of the Machines", "Enchantment", "{3}{U}", "51092634-308e-4779-aa51-182715dbc734"},
	} {
		card := game.Card{InstanceID: uuid.New(), Name: c.name, TypeLine: c.typeLine, ManaCost: c.cost, OracleID: c.oracle, Owner: me.ID, Controller: me.ID}
		me.Hand.PushTop(card)
		if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast %s: %v", c.name, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}

	if !me.Graveyard.Contains(pacifism.InstanceID) {
		t.Error("the Aura that became a creature is not in its owner's graveyard")
	}
	if s := effectstest.ReadBestowState(g, satyr.InstanceID); !s.OnBattlefield || !s.Creature || s.Aura || s.Bestowed || s.AttachedTo != uuid.Nil {
		t.Errorf("the bestowed Aura: %+v, want an unattached creature on the battlefield", s)
	}
	if p := effectstest.EffectivePower(t, g, bear); p != 2 {
		t.Errorf("the Bear's power is %d, want its own 2", p)
	}
}
