package testsg

import (
	"testing"

	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards" // every card: tests look cards up by name
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fault 4: "That token gains haste" is not part of the copy, so a copy of
// the token does not have haste (CR 707.2; #8878 fixed this for other cards).

const (
	ghcFlashPhotoOracle = "a92ae7b0-cbbb-44a8-bfd8-2a68f4c1ce1a"
	ghcCogworkOracle    = "01cebebb-050c-4b69-8a13-c569183a3cc3"
)

// ghcCopyTheToken checks the one Golem token has haste, copies it with Flash
// Photography and reports whether the second token has haste.
func ghcCopyTheToken(t *testing.T, g *game.Game) bool {
	t.Helper()
	first := effectstest.TokensNamed(g, "Test Golem")
	if len(first) != 1 {
		t.Fatalf("%d Test Golem tokens, want 1", len(first))
	}
	if !effectstest.EffectiveAbilitiesContain(t, g, first[0].InstanceID, "haste") {
		t.Fatal("the first token did not gain haste")
	}
	effectstest.CastCatalogSpell(t, g, "Flash Photography", "Sorcery", ghcFlashPhotoOracle,
		effectstest.CardTargets(first[0].InstanceID))
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range effectstest.TokensNamed(g, "Test Golem") {
		if c.InstanceID != first[0].InstanceID {
			return effectstest.EffectiveAbilitiesContain(t, g, c.InstanceID, "haste")
		}
	}
	t.Fatal("Flash Photography made no token")
	return false
}

// CONTROL: Cogwork Assembler, the same sentence.
func TestControlCogworkAssemblersHasteIsNotCopied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	golem := effectstest.PlainGolem(g, me.ID)
	cogwork := effectstest.B12Push(g, me.ID, "Cogwork Assembler", "Artifact Creature — Assembly-Worker", ghcCogworkOracle, 2, 3)
	effectstest.FloatForTest(g, me, "CCCCCCC")
	if err := effectstest.HobB4Activate(t, g, me.ID, cogwork, 0, "", effectstest.CardRefs(golem)); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if ghcCopyTheToken(t, g) {
		t.Error("a copy of Cogwork Assembler's token has haste")
	}
}

func TestSaheeliRaisHasteIsNotCopied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	golem := effectstest.PlainGolem(g, me.ID)
	saheeli := effectstest.PushWalkerForTest(g, me.ID, "Saheeli Rai", effectstest.SaheeliRaiOracle, 3)
	if err := g.ActivateCatalogAbility(me.ID, saheeli, 1, game.ActivateAbilityParams{Targets: effectstest.CardTargets(golem)}); err != nil {
		t.Fatalf("-2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if ghcCopyTheToken(t, g) {
		t.Error("CR 707.2: a copy of Saheeli Rai's token has haste, which the first token only gained")
	}
}

func TestInallasHasteIsNotCopied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.InallaCopiesWizard(t, g, me, game.Card{Name: "Test Golem", TypeLine: "Artifact Creature — Golem Wizard", Power: 3, Toughness: 3})
	if ghcCopyTheToken(t, g) {
		t.Error("CR 707.2: a copy of Inalla's token has haste, which the first token only gained")
	}
}
