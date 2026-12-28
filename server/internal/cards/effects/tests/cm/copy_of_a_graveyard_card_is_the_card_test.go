package testscm

import (
	"testing"

	"github.com/google/uuid"

	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards" // every card: tests look cards up by name
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fault 2: "a copy of target creature card in your graveyard" copies the
// permanent the card was, when it died this turn, not the card (CR 707.2,
// 400.7, 712.8a).

const cgcFeldonOracle = "be094704-5232-4b10-beeb-aa9bbfae063d"

// cgcFeldonOn has Feldon copy the graveyard card id.
func cgcFeldonOn(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID) {
	t.Helper()
	if !me.Graveyard.Contains(id) {
		t.Fatal("setup: the card is not in the graveyard")
	}
	feldon := effectstest.B12Push(g, me.ID, "Feldon of the Third Path", "Legendary Creature — Human Artificer", cgcFeldonOracle, 2, 3)
	effectstest.FloatForTest(g, me, "RRR")
	if err := effectstest.HobB4Activate(t, g, me.ID, feldon, 0, "", effectstest.CardRefs(id)); err != nil {
		t.Fatalf("activate Feldon: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

// CONTROL: an ordinary creature that died this turn.
func TestControlFeldonCopiesAPlainCreatureThatDiedThisTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Test Bear", "Creature — Bear", 2, 2)
	effectstest.B25Destroy(g, bear)
	cgcFeldonOn(t, g, me, bear)
	if n := len(effectstest.TokensNamed(g, "Test Bear")); n != 1 {
		t.Errorf("%d Test Bear tokens, want 1", n)
	}
}

// A Clone that was a Dragon dies. The card in the graveyard is Clone, so the
// token is a Clone, which asks what to copy as it enters (CR 707.5).
func TestFeldonCopiesTheCloneCardNotTheDragonItWas(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	dragon := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Test Dragon", TypeLine: "Creature — Dragon", OracleID: "oracle-test-dragon",
		ManaCost: "{4}{R}{R}", Colors: []string{"R"}, Keywords: []string{"flying"},
		Power: 5, Toughness: 5, Owner: me.ID, Controller: me.ID,
	})
	clone := effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
	effectstest.ResolveWithCopyChoice(t, g, dragon)
	if got := effectstest.CopyBattlefieldCard(t, g, clone); got.Name != "Test Dragon" {
		t.Fatalf("setup: the Clone is %q", got.Name)
	}
	effectstest.B25Destroy(g, clone)
	cgcFeldonOn(t, g, me, clone)

	if n := len(effectstest.TokensNamed(g, "Test Dragon")); n != 0 {
		t.Errorf("Feldon made %d Test Dragon token(s) from a Clone card in the graveyard", n)
	}
	if effectstest.CopyPrompt(g) == nil {
		t.Error("the token is not a Clone: it never asked what to enter as a copy of")
	}
}

// A double-faced creature dies on its back face. In the graveyard it has
// only its front face's characteristics (CR 712.8a), so the token does too.
func TestFeldonCopiesTheFrontFaceOfACreatureThatDiedTransformed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	wolf := effectstest.PreparationCard(me.ID, "", nil,
		game.Face{Name: "Test Villager", TypeLine: "Creature — Human", ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 1, Toughness: 1},
		game.Face{Name: "Test Howler", TypeLine: "Creature — Werewolf", Colors: []string{"G"}, Power: 6, Toughness: 6})
	wolf.Layout = game.LayoutTransform
	wolf.SetFace(1)
	effectstest.PushBattlefieldCardWithTimestamp(g, wolf)
	effectstest.B25Destroy(g, wolf.InstanceID)
	cgcFeldonOn(t, g, me, wolf.InstanceID)

	if n := len(effectstest.TokensNamed(g, "Test Howler")); n != 0 {
		t.Error("Feldon's token is the 6/6 back face")
	}
	if n := len(effectstest.TokensNamed(g, "Test Villager")); n != 1 {
		t.Errorf("%d Test Villager tokens, want 1", n)
	}
}

// cgcDeadHowler is a double-faced artifact creature that died on its back face.
func cgcDeadHowler(g *game.Game, me *game.Player) uuid.UUID {
	c := effectstest.PreparationCard(me.ID, "", nil,
		game.Face{Name: "Test Villager", TypeLine: "Artifact Creature — Human", ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 1, Toughness: 1},
		game.Face{Name: "Test Howler", TypeLine: "Artifact Creature — Werewolf", Colors: []string{"G"}, Power: 6, Toughness: 6})
	c.Layout = game.LayoutTransform
	c.SetFace(1)
	effectstest.PushBattlefieldCardWithTimestamp(g, c)
	effectstest.B25Destroy(g, c.InstanceID)
	return c.InstanceID
}

func cgcWantVillagers(t *testing.T, g *game.Game, want int) {
	t.Helper()
	if n := len(effectstest.TokensNamed(g, "Test Howler")); n != 0 {
		t.Errorf("%d tokens are the 6/6 back face", n)
	}
	if n := len(effectstest.TokensNamed(g, "Test Villager")); n != want {
		t.Errorf("%d Test Villager tokens, want %d", n, want)
	}
}

func TestNorinAndFeldonCopiesTheFrontFaceOfACreatureThatDiedTransformed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	card := cgcDeadHowler(g, me)
	norin := effectstest.B12Push(g, me.ID, "Norin and Feldon", "Legendary Creature — Human Warrior Artificer", "9f47b337-ef45-4936-9dfa-b64289e5f422", 2, 2)
	effectstest.FloatForTest(g, me, "RRR")
	if err := g.ActivateCatalogAbility(me.ID, norin, 0, game.ActivateAbilityParams{Targets: effectstest.CardTargets(card)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	cgcWantVillagers(t, g, 1)
}

func TestDarettiCopiesTheFrontFaceOfAnArtifactThatDiedTransformed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	daretti := effectstest.S82Walker(g, me.ID, "Daretti, Ingenious Iconoclast", "add0f7e7-8990-4fd1-8ac7-8115f7802912", 6)
	effectstest.AdvanceToMain(t, g)
	card := cgcDeadHowler(g, me)
	effectstest.S82Activate(t, g, me.ID, daretti, 2, game.ActivateAbilityParams{Targets: effectstest.S82TargetCard(card)})
	effectstest.PassPriorityAroundTable(t, g)
	cgcWantVillagers(t, g, 3)
}

// The top card of a library was a permanent a moment ago.
func TestHauntingImitationCopiesTheFrontFaceOfACardPutOnTopTransformed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	card := cgcDeadHowler(g, me)
	g.WithWriteLock(func() {
		c, err := me.Graveyard.Remove(card)
		if err != nil {
			t.Errorf("setup: %v", err)
			return
		}
		me.Library.PushTop(c)
	})
	effectstest.CastCatalogSpell(t, g, "Haunting Imitation", "Sorcery", "c96ed5b2-6286-4f54-becb-c07f54335e63", nil)
	effectstest.PassPriorityAroundTable(t, g)
	cgcWantVillagers(t, g, 1)
}
