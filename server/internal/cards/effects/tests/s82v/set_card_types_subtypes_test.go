package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 205.1a: "If an object's card type is removed, the subtypes correlated with
// that card type will remain if they are also the subtypes of a card type the
// object currently has". Only the creature types go with the creature type.

const (
	copyA5Myrkul  = "11329dd8-b10b-4659-b747-fbdbecf16308"
	copyA5Shintai = "4cab6ea8-4a80-4b34-b758-7f2aa4d540e4"
)

func TestCopyA5MachineGodsEffigyKeepsTheArtifactSubtype(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	food := effectstest.SeedCopyableCreature(g, me.ID, "Gingerbrute", "Artifact Creature — Food Golem", 1, 1)
	id := effectstest.CastCatalogSpell(t, g, "Machine God's Effigy", "Artifact", effectstest.MachineGodsEffigyOracle, nil)
	effectstest.ResolveWithCopyChoice(t, g, food)
	c := effectstest.DcCard(t, g, id)
	// Control: an artifact, not a creature, and no creature type.
	if c.Name != "Gingerbrute" || !c.IsArtifact() || c.IsCreature() || c.HasSubtype("Golem") {
		t.Fatalf("entered as %q %q, want a noncreature artifact Gingerbrute with no creature type", c.Name, c.TypeLine)
	}
	if !c.HasSubtype("Food") {
		t.Errorf("type line %q: the copy is still an artifact, so it is still a Food", c.TypeLine)
	}
}

func copyA5MyrkulToken(t *testing.T, name, typeLine, oracle string) game.Card {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Myrkul, Lord of Bones", "Legendary Creature — God", copyA5Myrkul, 7, 5)
	id := effectstest.B12Push(g, me.ID, name, typeLine, oracle, 1, 3)
	effectstest.KillCreature(t, g, me.ID, id)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	toks := effectstest.S47Tokens(g, name)
	if len(toks) != 1 {
		t.Fatalf("%d %s tokens, want 1", len(toks), name)
	}
	return toks[0]
}

// Control: a plain creature's token is a plain enchantment.
func TestCopyA5MyrkulsBearIsAPlainEnchantment(t *testing.T) {
	tok := copyA5MyrkulToken(t, "Grizzly Bears", "Creature — Bear", effectstest.SocB7GrizzlyBearsOracle)
	if tok.IsCreature() || !tok.IsEnchantment() || tok.HasSubtype("Bear") {
		t.Errorf("the token is %q, want a plain Enchantment", tok.TypeLine)
	}
}

func TestCopyA5MyrkulsShrineIsStillAShrine(t *testing.T) {
	tok := copyA5MyrkulToken(t, "Go-Shintai of Shared Purpose", "Legendary Enchantment Creature — Shrine", copyA5Shintai)
	if tok.IsCreature() || !tok.IsEnchantment() {
		t.Fatalf("the token is %q, want a noncreature enchantment", tok.TypeLine)
	}
	if !tok.HasSubtype("Shrine") {
		t.Errorf("the token is %q: it is still an enchantment, so it is still a Shrine", tok.TypeLine)
	}
}

// Imposter Mech is "a Vehicle artifact": the copied artifact subtype goes too
// (CR 205.1a), unlike Machine God's Effigy, which says only "an artifact".
func TestCopyA5ImposterMechIsAVehicleAndNothingElse(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	food := effectstest.SeedCopyableCreature(g, opp.ID, "Gingerbrute", "Artifact Creature — Food Golem", 1, 1)
	id := effectstest.CastCatalogSpell(t, g, "Imposter Mech", "Artifact — Vehicle", "f434e266-d9d6-4058-96ff-a1bd4029d8dc", nil)
	effectstest.ResolveWithCopyChoice(t, g, food)
	c := effectstest.DcCard(t, g, id)
	if c.Name != "Gingerbrute" || !c.IsArtifact() || c.IsCreature() {
		t.Fatalf("entered as %q %q", c.Name, c.TypeLine)
	}
	if !c.HasSubtype("Vehicle") || c.HasSubtype("Food") || c.HasSubtype("Golem") {
		t.Errorf("type line %q, want Artifact — Vehicle", c.TypeLine)
	}
}
