package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 205.1b: "Some effects state that an object becomes an 'artifact
// creature'; these effects also allow the object to retain all of its prior
// card types and subtypes", and "becomes a '[creature type or types] artifact
// creature'" keeps them all but the creature types, which it replaces.

// artifactCreatureTypes is what the permanent is afterwards.
func artifactCreatureTypes(t *testing.T, g *game.Game, id uuid.UUID, has, hasNot []string) {
	t.Helper()
	c := effectstest.LayeredCard(t, g, id)
	eff := c.Effective()
	is := map[string]bool{}
	for _, s := range append(append([]string(nil), eff.Types...), eff.Subtypes...) {
		is[s] = true
	}
	for _, s := range append([]string{"Artifact", "Creature"}, has...) {
		if !is[s] {
			t.Errorf("it is not %s: %v — %v", s, eff.Types, eff.Subtypes)
		}
	}
	for _, s := range hasNot {
		if is[s] {
			t.Errorf("it is still %s: %v — %v", s, eff.Types, eff.Subtypes)
		}
	}
}

func artifactCreatureOn(g *game.Game, me *game.Player, typeLine string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Test Permanent", TypeLine: typeLine,
		Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
}

func TestSpellsThatMakeAnArtifactCreatureKeepItsOtherTypes(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, on string
		has, hasNot      []string
	}{
		{"Suit Up", "29bbbbfe-77cb-411f-9c1b-f7e4724685c6", "Enchantment Creature — Spirit", []string{"Enchantment", "Spirit"}, nil},
		{"I Am Iron Man", "deb16a9a-2fa9-4ad3-bb20-7c16066e3d14", "Enchantment Creature — Spirit", []string{"Enchantment", "Spirit"}, nil},
		{"I Am Iron Man", "deb16a9a-2fa9-4ad3-bb20-7c16066e3d14", "Artifact Land", []string{"Land"}, nil},
		{"Majestic Metamorphosis", "5779d9b2-4de1-4aa4-a56d-0da05146743a", "Enchantment Creature — Spirit", []string{"Enchantment", "Angel"}, []string{"Spirit"}},
		{"Majestic Metamorphosis", "5779d9b2-4de1-4aa4-a56d-0da05146743a", "Artifact Creature — Equipment Golem", []string{"Equipment", "Angel"}, []string{"Golem"}},
	} {
		t.Run(tc.name+" on "+tc.on, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			effectstest.SeedLibrary(me, "Drawn")
			id := artifactCreatureOn(g, me, tc.on)
			effectstest.CastCatalogSpell(t, g, tc.name, "Instant", tc.oracle, effectstest.CardRefs(id))
			effectstest.PassPriorityAroundTable(t, g)
			artifactCreatureTypes(t, g, id, tc.has, tc.hasNot)
		})
	}
}

func TestKatsumasaLeavesAnArtifactLandALand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	kat := effectstest.PushCatalogPermanent(g, me.ID, "Katsumasa, the Animator", "Legendary Creature — Moonfolk Artificer", "80ba76a6-cc48-4820-bc0b-c9ec18088a3b", false)
	land := artifactCreatureOn(g, me, "Artifact Land")
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{U}{U}{U}")
	effectstest.B16Activate(t, g, me.ID, kat, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(land)})
	effectstest.PassPriorityAroundTable(t, g)
	artifactCreatureTypes(t, g, land, []string{"Land"}, nil)
}

func TestVronosReplacesTheCreatureTypesOfAnArtifactCreature(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	vronos := effectstest.GuffcWalker(t, g, me.ID, "Vronos, Masked Inquisitor", "Legendary Planeswalker — Vronos", effectstest.GuffcVronosOracle, 8)
	golem := artifactCreatureOn(g, me, "Artifact Creature — Equipment Golem")
	effectstest.B16Activate(t, g, me.ID, vronos, 2, game.ActivateAbilityParams{Targets: effectstest.CardRefs(golem)})
	effectstest.PassPriorityAroundTable(t, g)
	artifactCreatureTypes(t, g, golem, []string{"Equipment", "Construct"}, []string{"Golem"})
}

func TestMonumentToPerfectionAndIronManArmorKeepTheirOtherTypes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	// Each one is also an enchantment, as under Enchanted Evening.
	mon := effectstest.PushCatalogPermanent(g, me.ID, "Monument to Perfection", "Enchantment Artifact", "df4bb104-d939-434f-8a1c-e89beda27c90", false)
	armor := effectstest.PushCatalogPermanent(g, me.ID, "Iron Man Armor", "Enchantment Artifact — Equipment", "958d81c2-ca09-4275-890e-3bb595317325", false)
	for _, l := range [][2]string{{"Plains", "Basic Land — Plains"}, {"Island", "Basic Land — Island"}, {"Swamp", "Basic Land — Swamp"},
		{"Mountain", "Basic Land — Mountain"}, {"Forest", "Basic Land — Forest"}, {"Wastes", "Basic Land"},
		{"Snow-Covered Plains", "Basic Snow Land — Plains"}, {"Snow-Covered Island", "Basic Snow Land — Island"}, {"Snow-Covered Swamp", "Basic Snow Land — Swamp"}} {
		effectstest.B12Permanent(g, me.ID, l[0], l[1])
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{C}")
	effectstest.B16Activate(t, g, me.ID, mon, 1, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.FloatMana(t, g, me, "{C}{C}")
	effectstest.B16Activate(t, g, me.ID, armor, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	artifactCreatureTypes(t, g, mon, []string{"Enchantment", "Phyrexian", "Construct"}, nil)
	artifactCreatureTypes(t, g, armor, []string{"Enchantment", "Equipment", "Construct", "Hero"}, nil)
}
