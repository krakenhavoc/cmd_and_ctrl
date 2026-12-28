package teststo

import (
	"testing"

	"github.com/google/uuid"

	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards" // every card: tests look cards up by name
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fault 1: effects.TokenCopyTemplateFromCard builds a token copy from a
// hand-kept list of fields, so copiable values that are not on the list are
// lost: the prepare spell, the flipped half and a starting loyalty a copy
// exception set (CR 707.2, 707.3, 707.9b, 722.2b).

const (
	tcvCroakingOracle = "142b2f24-49f6-4ef8-9731-9ae2e513f796"
	tcvFlashPhotoOID  = "a92ae7b0-cbbb-44a8-bfd8-2a68f4c1ce1a"
	tcvAviatorOracle  = "d6accaed-ff35-4324-b31b-35e6837bc079"
	tcvJaceMirrorOID  = "7ca99e2f-faf2-4301-a0ae-7cb880ba965b"
)

func tcvAviator(owner uuid.UUID) game.Card {
	return effectstest.PreparationCard(owner, tcvAviatorOracle, []string{"flying"},
		game.Face{Name: "Encouraging Aviator", TypeLine: "Creature — Bird Wizard", ManaCost: "{2}{U}", Colors: []string{"U"}, Power: 2, Toughness: 3},
		game.Face{Name: "Jump", TypeLine: "Instant", ManaCost: "{U}", Colors: []string{"U"}})
}

func tcvOneToken(t *testing.T, g *game.Game, name string) uuid.UUID {
	t.Helper()
	toks := effectstest.TokensNamed(g, name)
	if len(toks) != 1 {
		t.Fatalf("%d %s tokens, want 1", len(toks), name)
	}
	return toks[0].InstanceID
}

// CONTROL: the Aviator card itself becomes prepared.
func TestControlTheAviatorCardBecomesPrepared(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	aviator := tcvAviator(me.ID)
	g.Battlefield.PushTop(aviator)
	effectstest.DeclareAttack(t, g, opp.ID, aviator.InstanceID)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.PrepareCopyOf(g, "Jump"); !ok || !g.IsPreparedForEffect(aviator.InstanceID) {
		t.Fatal("the Aviator card did not become prepared")
	}
}

// The example printed under CR 722.3c, word for word: Croaking Counterpart
// on an Encouraging Aviator, then the token attacks.
func TestCroakingCounterpartsAviatorBecomesPrepared(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	aviator := tcvAviator(me.ID)
	g.Battlefield.PushTop(aviator)
	effectstest.CastCatalogSpell(t, g, "Croaking Counterpart", "Sorcery", tcvCroakingOracle,
		effectstest.CardTargets(aviator.InstanceID))
	effectstest.PassPriorityAroundTable(t, g)

	tok := tcvOneToken(t, g, "Encouraging Aviator")
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, tok).SummonedThisTurn = false })
	effectstest.DeclareAttack(t, g, opp.ID, tok)
	effectstest.PassPriorityAroundTable(t, g)

	if !g.IsPreparedForEffect(tok) {
		t.Error("CR 722.3c: the token copy attacked and did not become prepared")
	}
	jump, ok := effectstest.PrepareCopyOf(g, "Jump")
	if !ok {
		t.Fatal("CR 722.3c: no copy of Jump was created in exile")
	}
	if len(jump.Colors) != 1 || jump.Colors[0] != "U" || jump.IsCreature() {
		t.Errorf("the copy is %v %q, want a blue instant, not a green Frog", jump.Colors, jump.TypeLine)
	}
}

// tcvFlip flips one permanent and returns it. The card and its token are
// flipped in separate tests: Stabwhisker is legendary, so both at once would
// meet the legend rule.
func tcvFlip(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.FlipPermanentForEffect(id); err != nil {
			t.Errorf("flip: %v", err)
		}
	})
	c := effectstest.FindBattlefieldCardForTest(g, id)
	if c == nil {
		t.Fatal("the flipped permanent is not on the battlefield")
	}
	return *c
}

// CONTROL: the flip card itself flips.
func TestControlTheFlipCardFlips(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	rat := effectstest.ImportToBattlefield(t, g, effectstest.NezumiShortfangRow(), g.Seats[0])
	if c := tcvFlip(t, g, rat); c.Name != "Stabwhisker the Odious" {
		t.Errorf("the card flipped into %q", c.Name)
	}
}

// A token copy of a flip card is a flip card: "flip this creature" flips it.
func TestATokenCopyOfAFlipCardCanFlip(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	rat := effectstest.ImportToBattlefield(t, g, effectstest.NezumiShortfangRow(), g.Seats[0])
	effectstest.CastCatalogSpell(t, g, "Flash Photography", "Sorcery", tcvFlashPhotoOID, effectstest.CardTargets(rat))
	effectstest.PassPriorityAroundTable(t, g)
	tok := tcvOneToken(t, g, "Nezumi Shortfang")
	if c := tcvFlip(t, g, tok); c.Name != "Stabwhisker the Odious" || c.Power != 3 {
		t.Errorf("CR 707.2, 710.2: the token copy is still %q %d/%d, want the 3/3 Stabwhisker", c.Name, c.Power, c.Toughness)
	}
}

// "Except the token is a 1/1 green Frog" holds after it flips too: the
// exception is part of the token's copiable values, whichever half is up
// (CR 710.1c).
func TestAFrogCopyOfAFlipCardIsAFrogWhenItFlips(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	rat := effectstest.ImportToBattlefield(t, g, effectstest.NezumiShortfangRow(), g.Seats[0])
	effectstest.CastCatalogSpell(t, g, "Croaking Counterpart", "Sorcery", tcvCroakingOracle, effectstest.CardTargets(rat))
	effectstest.PassPriorityAroundTable(t, g)
	c := tcvFlip(t, g, tcvOneToken(t, g, "Nezumi Shortfang"))
	if c.Name != "Stabwhisker the Odious" || c.Power != 1 || c.Toughness != 1 || !c.HasSubtype("Frog") {
		t.Errorf("the flipped token is %q %d/%d %q, want Stabwhisker as a 1/1 Frog", c.Name, c.Power, c.Toughness, c.TypeLine)
	}
}

// Jace, Mirror Mage's token has "its starting loyalty is 1", and a copy of
// that token has it too (CR 707.9b, 707.3).
func TestACopyOfJacesTokenHasStartingLoyaltyOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	jace := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: jace, Name: "Jace, Mirror Mage", TypeLine: "Legendary Planeswalker — Jace",
		ManaCost: "{1}{U}{U}", OracleID: tcvJaceMirrorOID, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, jace, game.CastSpellParams{OptionalCosts: []int{0}}); err != nil {
		t.Fatalf("cast Jace kicked: %v", err)
	}
	for i := 0; i < 2; i++ {
		g.RunStateChecksForTest()
		effectstest.PassPriorityAroundTable(t, g)
	}
	first := tcvOneToken(t, g, "Jace, Mirror Mage")
	// Control: Jace's own token enters with one.
	if got := effectstest.LoyaltyOf(g, first); got != 1 {
		t.Fatalf("Jace's token has %d loyalty, want 1", got)
	}

	effectstest.CastCatalogSpell(t, g, "Flash Photography", "Sorcery", tcvFlashPhotoOID, effectstest.CardTargets(first))
	effectstest.PassPriorityAroundTable(t, g)
	toks := effectstest.TokensNamed(g, "Jace, Mirror Mage")
	if len(toks) != 2 {
		t.Fatalf("%d Jace tokens, want 2", len(toks))
	}
	for _, c := range toks {
		if c.InstanceID != first && c.Counters[game.CounterLoyalty] != 1 {
			t.Errorf("CR 707.9b: the copy of the token entered with %d loyalty, want 1", c.Counters[game.CounterLoyalty])
		}
	}
}
