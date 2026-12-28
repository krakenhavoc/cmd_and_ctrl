package testscr

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// damage_source_in_no_zone_test.go — #9707, CR 609.7a: "a source of your
// choice" may be an emblem, or a token that has ceased to exist while its
// ability is on the stack. Each choice is made, saved and restored, and the
// shield stops the damage.

const (
	noZoneCircleOfProtectionRed = "df2738fe-9cd1-4347-8808-105fcfde1190"
	noZoneMoggFanatic           = "7efd5d62-6da2-428a-98e3-5b842f668656"
	noZoneChandra               = "12cc800c-c7be-4811-8207-fd01a99cc892"
	noZoneDeflectingPalm        = "dc5dffc8-fac5-4956-bac4-1ad2cc16f6be"
	noZoneDanceWithDevils       = "caeb508a-c1fd-45b5-a14e-e0ac7321c9a9"
)

// passToChoice passes priority until a choice of `kind` is open.
func passToChoice(t *testing.T, g *game.Game, kind game.PendingChoiceKind) *game.PendingChoice {
	t.Helper()
	for range 16 {
		if c := effectstest.LatestChoiceOfKind(g, kind); c != nil {
			return c
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatalf("no %s prompt", kind)
	return nil
}

// chooseThroughARestore names `source` in the open choose_source prompt
// with a restore before the answer and another after it, then finishes the
// stack.
func chooseThroughARestore(t *testing.T, g *game.Game, source uuid.UUID) *game.Game {
	t.Helper()
	c := passToChoice(t, g, game.PendingChoiceChooseSource)
	if !slices.Contains(c.ChooseCards, source) {
		t.Fatalf("the source is not among the %d offered", len(c.ChooseCards))
	}
	g = effectstest.RestoreRoundTrip(t, g, true)
	if err := g.ResolveChooseSource(c.ID, c.Chooser, []uuid.UUID{source}); err != nil {
		t.Fatal(err)
	}
	g = effectstest.RestoreRoundTrip(t, g, true)
	effectstest.PassPriorityAroundTable(t, g)
	return g
}

// "{1}: The next time a red source of your choice would deal damage to you
// this turn, prevent that damage."
func TestCircleOfProtectionNamesASacrificedToken(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[1], g.Seats[0]
	circle := effectstest.PushCatalogPermanent(g, me.ID, "Circle of Protection: Red", "Enchantment", noZoneCircleOfProtectionRed, false)
	mogg := effectstest.B21Push(g, opp.ID, "Mogg Fanatic", "Token Creature — Goblin", noZoneMoggFanatic, 1, 1, "R")
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(opp.ID, mogg, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err != nil {
		t.Fatal(err)
	}
	g.RunStateChecksForTest()
	if err := effectstest.HobActivateStrict(t, g, me.ID, circle, "{C}"); err != nil {
		t.Fatal(err)
	}
	life := me.Life
	g = chooseThroughARestore(t, g, mogg)
	if got := g.Seats[1].Life; got != life {
		t.Errorf("life %d, want %d", got, life)
	}
}

// The Devil's "When this token dies, it deals 1 damage to any target."
func TestCircleOfProtectionNamesADeadDevilToken(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[1], g.Seats[0]
	circle := effectstest.PushCatalogPermanent(g, me.ID, "Circle of Protection: Red", "Enchantment", noZoneCircleOfProtectionRed, false)
	effectstest.CastCatalogSpell(t, g, "Dance with Devils", "Instant", noZoneDanceWithDevils, nil)
	effectstest.PassPriorityAroundTable(t, g)
	devil := effectstest.BattlefieldIDNamed(g, opp.ID, "Devil")
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(devil); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	p := effectstest.LatestPickTarget(g, opp.ID)
	if p == nil {
		t.Fatal("setup: the Devil's trigger did not ask for a target")
	}
	if err := g.ResolvePickTarget(p.ID, opp.ID, game.TargetRef{Kind: game.TargetPlayer, ID: me.ID}); err != nil {
		t.Fatal(err)
	}
	if err := effectstest.HobActivateStrict(t, g, me.ID, circle, "{C}"); err != nil {
		t.Fatal(err)
	}
	life := me.Life
	g = chooseThroughARestore(t, g, devil)
	if got := g.Seats[1].Life; got != life {
		t.Errorf("life %d, want %d", got, life)
	}
}

// Chandra, Torch of Defiance's emblem: "Whenever you cast a spell, this
// emblem deals 5 damage to any target." Deflecting Palm names it, prevents
// the 5 and deals 5 to the emblem's controller.
func TestDeflectingPalmNamesAnEmblem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[1], g.Seats[0]
	chandra := effectstest.PushCatalogPermanent(g, opp.ID, "Chandra, Torch of Defiance", "Legendary Planeswalker — Chandra", noZoneChandra, false)
	effectstest.FindBattlefieldCardForTest(g, chandra).Counters = map[string]int{game.CounterLoyalty: 9}
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(opp.ID, chandra, 3, game.ActivateAbilityParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	emblem := opp.Emblems.Cards[0].InstanceID
	effectstest.CastCatalogSpell(t, g, "Trinket", "Artifact", "", nil)
	p := passToChoice(t, g, game.PendingChoicePickTarget)
	if err := g.ResolvePickTarget(p.ID, opp.ID, game.TargetRef{Kind: game.TargetPlayer, ID: me.ID}); err != nil {
		t.Fatal(err)
	}
	palm := game.NewCard("Deflecting Palm", me.ID)
	palm.TypeLine, palm.OracleID = "Instant", noZoneDeflectingPalm
	me.Hand.PushTop(palm)
	if err := g.CastSpell(me.ID, palm.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	mine, theirs := me.Life, opp.Life
	g = chooseThroughARestore(t, g, emblem)
	if a, b := g.Seats[1].Life, g.Seats[0].Life; a != mine || b != theirs-5 {
		t.Errorf("life %d (want %d), opponent %d (want %d)", a, mine, b, theirs-5)
	}
}
