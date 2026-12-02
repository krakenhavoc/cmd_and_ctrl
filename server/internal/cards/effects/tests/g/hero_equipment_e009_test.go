package testsg

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	e009Axe   = "daf52760-f6e8-4706-bc24-c350a26c48cb"
	e009Bow   = "3bd81f98-a93e-4b35-bdc5-4cc30649130c"
	e009Cloak = "509eb51f-7813-465f-bb73-110861a2c141"
	e009Lash  = "0e4054d7-6e28-4936-8e4a-3761d74d6b15"
	e009Spear = "8069ed10-2ee0-46df-9a69-4f4da65ba8d4"
)

func TestE009EveryEquipmentIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		e009Axe: "Axe of the Warmonger", e009Bow: "Bow of the Hunter", e009Cloak: "Cloak of the Philosopher",
		e009Lash: "Lash of the Tyrant", e009Spear: "Spear of the General",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestE009PumpingEquipmentGivesItsStatsAndKeyword(t *testing.T) {
	for _, c := range []struct {
		oracle, name, kw string
		p, tough         int
	}{
		{e009Axe, "Axe of the Warmonger", "haste", 4, 3},
		{e009Lash, "Lash of the Tyrant", "deathtouch", 3, 4},
		{e009Spear, "Spear of the General", "first strike", 4, 2},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 2, 2)
		eq := effectstest.B12Push(g, me.ID, c.name, "Hero Artifact — Equipment", c.oracle, 0, 0)
		if effectstest.HasKeywordOnBattlefield(t, g, host, c.kw) {
			t.Errorf("%s: %s before equipping", c.name, c.kw)
		}
		effectstest.EquipTo(t, g, me.ID, eq, host)
		if p, tough := effectstest.EffectivePTOf(t, g, host); p != c.p || tough != c.tough {
			t.Errorf("%s: equipped creature is %d/%d, want %d/%d", c.name, p, tough, c.p, c.tough)
		}
		if !effectstest.HasKeywordOnBattlefield(t, g, host, c.kw) {
			t.Errorf("%s: the equipped creature has no %s", c.name, c.kw)
		}
	}
}

func TestE009CloakPumpsAndUntapsOnlyTheEquippedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, me.ID, "Other", "Creature — Bear", 2, 2)
	eq := effectstest.B12Push(g, me.ID, "Cloak of the Philosopher", "Hero Artifact — Equipment", e009Cloak, 0, 0)
	effectstest.EquipTo(t, g, me.ID, eq, host)
	if p, tough := effectstest.EffectivePTOf(t, g, host); p != 3 || tough != 3 {
		t.Errorf("equipped creature is %d/%d, want 3/3", p, tough)
	}
	effectstest.TapForTest(t, g, host, other)
	effectstest.FloatMana(t, g, me, "{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, eq, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.IsTapped(g, host) {
		t.Error("the equipped creature stayed tapped")
	}
	if !effectstest.IsTapped(g, other) {
		t.Error("an unequipped creature was untapped")
	}
	if err := g.ActivateCatalogAbility(me.ID, eq, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("activated without {2} to pay")
	}
}

func TestE009BowGivesTheEquippedCreatureAPingForTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	eq := effectstest.B12Push(g, me.ID, "Bow of the Hunter", "Hero Artifact — Equipment", e009Bow, 0, 0)
	host := effectstest.B16Creature(g, me.ID, "Host", "Creature — Bear", 2, 5, "G")
	effectstest.AdvanceToMain(t, g)
	if idx, _ := effectstest.GrantedActivatedIndex(t, g, host); idx >= 0 {
		t.Fatal("the creature has the ability before it is equipped")
	}
	effectstest.FloatMana(t, g, me, "{C}{C}")
	effectstest.EquipTo(t, g, me.ID, eq, host)
	idx, ref := effectstest.GrantedActivatedIndex(t, g, host)
	if idx < 0 {
		t.Fatal("the equipped creature has no granted ability")
	}
	before := opp.Life
	effectstest.B16Activate(t, g, me.ID, host, idx, game.ActivateAbilityParams{
		Ref: ref, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != before-2 {
		t.Errorf("life %d → %d, want 2 damage", before, opp.Life)
	}
	if err := g.ActivateCatalogAbility(me.ID, host, idx, game.ActivateAbilityParams{
		Ref: ref, Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err == nil {
		t.Error("a tapped creature activated the ability again")
	}
}
