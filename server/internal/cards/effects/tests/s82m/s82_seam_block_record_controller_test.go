package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_block_record_controller_test.go — S82 seam block-record-controller
// (#5639): Glyph of Reincarnation, played through the real attack, block, cast and
// resolution. The block record stamps who controlled each attacker as it became
// blocked (CR 509.1a, 509.1h), and the pick reads that player's graveyard even
// after control changed (CR 608.2h).

const seamGlyphOfReincarnation = "93d9a1c6-9f6f-487f-a46c-bfd80946ccdf"

func TestSeamGlyphOfReincarnationIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(seamGlyphOfReincarnation)
	if !ok {
		t.Fatal("Glyph of Reincarnation is not registered")
	}
	if spec.Name != "Glyph of Reincarnation" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func seamGlyphInHand(g *game.Game, me *game.Player) uuid.UUID {
	return effectstest.HandCardOf(g, me, "Glyph of Reincarnation", "Instant", "{G}", seamGlyphOfReincarnation)
}

func seamOnBattlefieldNamed(g *game.Game, name string) *game.Card {
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].Name == name {
			return &g.Battlefield.Cards[i]
		}
	}
	return nil
}

// TestSeamGlyphOfReincarnationReadsTheControllerAtTheBlock — a creature I
// controlled (but an opponent owns) attacks and the Wall blocks it; control goes
// back to its owner after combat. Glyph of Reincarnation destroys it (into its
// owner's graveyard) and I pick from MY graveyard, the controller's at the block:
// the card enters under its owner's control. "Only after combat" refuses a
// precombat cast, and a non-Wall target is refused.
func TestSeamGlyphOfReincarnationReadsTheControllerAtTheBlock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	stolen := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Stolen Bear", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: opp.ID, Controller: me.ID,
	})
	free := effectstest.B12Creature(g, me.ID, "Free Bear", "Creature — Bear", 2, 2)
	wall := effectstest.B12Creature(g, opp.ID, "Test Wall", "Creature — Wall", 0, 9)
	elf := effectstest.GraveCard(me, "Old Elf", "Creature — Elf")
	goblin := effectstest.GraveCard(me, "Old Goblin", "Creature — Goblin")
	effectstest.GraveCard(me, "Old Spell", "Sorcery")
	zombie := effectstest.GraveCard(opp, "Opp Zombie", "Creature — Zombie")

	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "G")
	glyph := seamGlyphInHand(g, me)
	if err := g.CastSpell(me.ID, glyph, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(wall)}); err == nil {
		t.Fatal("cast before combat")
	}

	effectstest.DeclareAttack(t, g, opp.ID, stolen, free)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, stolen); err != nil {
		t.Fatalf("block: %v", err)
	}
	effectstest.FinishBlockDeclarations(t, g)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	// Control returns to the owner after the block.
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, stolen).Controller = opp.ID })

	effectstest.FloatForTest(g, me, "G")
	if err := g.CastSpell(me.ID, glyph, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(stolen)}); err == nil {
		t.Fatal("a non-Wall target was accepted")
	}
	if err := g.CastSpell(me.ID, glyph, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(wall)}); err != nil {
		t.Fatalf("cast after combat: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)

	if effectstest.FindBattlefieldCardForTest(g, stolen) != nil {
		t.Fatal("the creature the Wall blocked survived")
	}
	if effectstest.FindBattlefieldCardForTest(g, free) == nil || effectstest.FindBattlefieldCardForTest(g, wall) == nil {
		t.Fatal("an unblocked creature or the Wall was destroyed")
	}
	if !opp.Graveyard.Contains(stolen) {
		t.Error("the destroyed creature is not in its owner's graveyard")
	}
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no pick was asked")
	}
	if pick.FromPlayer != me.ID || len(pick.ChooseCards) != 2 || !slices.Contains(pick.ChooseCards, elf) || !slices.Contains(pick.ChooseCards, goblin) {
		t.Fatalf("the pick is from %v over %v, want my two creature cards", pick.FromPlayer, pick.ChooseCards)
	}
	if slices.Contains(pick.ChooseCards, zombie) || slices.Contains(pick.ChooseCards, stolen) {
		t.Fatal("the pick offered a card from the graveyard of the creature's current controller")
	}
	effectstest.AnswerChooseCards(t, g, me.ID, goblin)
	back := seamOnBattlefieldNamed(g, "Old Goblin")
	if back == nil {
		t.Fatal("the chosen creature card did not enter")
	}
	if back.Controller != me.ID || back.Owner != me.ID {
		t.Errorf("it entered under %v (owner %v), want its owner", back.Controller, back.Owner)
	}
	if !me.Graveyard.Contains(elf) {
		t.Error("the card not chosen left the graveyard")
	}
}

// TestSeamGlyphOfReincarnationOnePickPerDeathNeverTheSameCard — two attackers the
// Wall blocked (the second by an effect) both die: two picks from my graveyard,
// whose only creature cards are the two that died. The first asks, the second has
// one card left and takes it; both enter.
func TestSeamGlyphOfReincarnationOnePickPerDeathNeverTheSameCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	first := effectstest.B12Creature(g, me.ID, "First Bear", "Creature — Bear", 2, 2)
	second := effectstest.B12Creature(g, me.ID, "Second Bear", "Creature — Bear", 2, 2)
	wall := effectstest.B12Creature(g, opp.ID, "Test Wall", "Creature — Wall", 0, 9)
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, first, second)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, first); err != nil {
		t.Fatalf("block: %v", err)
	}
	effectstest.FinishBlockDeclarations(t, g)
	var n int
	g.WithWriteLock(func() { n = g.BlockAttackersForEffect(wall, []uuid.UUID{second}) })
	if n != 1 {
		t.Fatalf("the Wall blocks %d more attackers, want 1", n)
	}
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.FloatForTest(g, me, "G")
	glyph := seamGlyphInHand(g, me)
	if err := g.CastSpell(me.ID, glyph, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(wall)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil || len(pick.ChooseCards) != 2 {
		t.Fatalf("first pick = %+v, want both dead Bears", pick)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, second)
	if p := effectstest.ChooseCardsChoiceFor(g, me.ID); p != nil {
		t.Fatalf("a second question was asked over %v; one card was left", p.ChooseCards)
	}
	if seamOnBattlefieldNamed(g, "First Bear") == nil || seamOnBattlefieldNamed(g, "Second Bear") == nil {
		t.Error("both dead Bears should be back")
	}
	if len(me.Graveyard.Cards) != 1 || me.Graveyard.Cards[0].InstanceID != glyph {
		t.Errorf("my graveyard holds %d cards, want only the Glyph", len(me.Graveyard.Cards))
	}
}

// TestSeamGlyphOfReincarnationNoDeathNoPick — an indestructible creature the Wall
// blocked is not destroyed, so it did not die and nothing is picked.
func TestSeamGlyphOfReincarnationNoDeathNoPick(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tough := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Tough Bear", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Keywords: []string{"indestructible"}, Owner: me.ID, Controller: me.ID,
	})
	wall := effectstest.B12Creature(g, opp.ID, "Test Wall", "Creature — Wall", 0, 9)
	effectstest.GraveCard(me, "Old Elf", "Creature — Elf")
	effectstest.AdvanceToMain(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, tough)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, tough); err != nil {
		t.Fatalf("block: %v", err)
	}
	effectstest.FinishBlockDeclarations(t, g)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.FloatForTest(g, me, "G")
	glyph := seamGlyphInHand(g, me)
	if err := g.CastSpell(me.ID, glyph, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(wall)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, tough) == nil {
		t.Fatal("the indestructible creature was destroyed")
	}
	if p := effectstest.ChooseCardsChoiceFor(g, me.ID); p != nil {
		t.Error("a pick was asked though nothing died")
	}
	if seamOnBattlefieldNamed(g, "Old Elf") != nil {
		t.Error("a creature card entered though nothing died")
	}
}
