package testst

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_whiteboarder_test.go — The Whiteboarder (S82 GAP12, #6479): the
// cast trigger notes a creature spell's power, toughness or one of its
// printed abilities, and the activated ability makes a white-bordered
// Elemental with what was noted, erasing it.

const (
	wbOracle       = "ad0f1851-695e-44b0-ad91-9ed6489713f6"
	wbText         = "White-bordered creatures you control get +1/+1.\nWhenever you cast a creature spell, note its power, toughness, or one of its abilities. (Perhaps write on something you can reuse infinitely.)\n{6}, {T}: Create a white-bordered blue Elemental creature token. It has noted power and toughness and up to two noted abilities. Erase whatever text you use this way."
	wbCaptain      = "70de24d9-c585-4bf6-ac2c-c5b4b7aa298c"
	wbCaptainText  = "Deathtouch\nOther Zombie creatures you control get +1/+1.\nWhenever another Zombie you control dies, target opponent loses 1 life."
	wbCaptainPower = 2
)

func wbTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	effectstest.InstallRulesTexts(t, map[string]string{wbOracle: wbText, wbCaptain: wbCaptainText})
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	wb := effectstest.PushCatalogPermanent(g, me.ID, "The Whiteboarder", "Legendary Creature — Human Wizard", wbOracle, false)
	return g, me, wb
}

// wbCastCaptain casts a Diregraf Captain and answers the note with the
// option at `index` (0 power, 1 toughness, 2 deathtouch, 3 the anthem,
// 4 the trigger), then lets the Captain resolve.
func wbCastCaptain(t *testing.T, g *game.Game, me *game.Player, index int) {
	t.Helper()
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Diregraf Captain", TypeLine: "Creature — Zombie Soldier", OracleID: wbCaptain,
		Owner: me.ID, Controller: me.ID, Power: wbCaptainPower, Toughness: 2})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the Captain: %v", err)
	}
	effectstest.PassPriorityUntilChoice(t, g)
	c := effectstest.LatestOptionPickFor(g, me.ID)
	if c == nil {
		t.Fatalf("no note was asked for: %+v", g.PendingChoices)
	}
	if len(c.PickOptions) != 5 || !strings.Contains(c.PickOptions[3].Label, "Other Zombie creatures you control get +1/+1.") {
		t.Fatalf("the note offers %+v, want power, toughness and the Captain's three abilities", c.PickOptions)
	}
	effectstest.AnswerOptionPick(t, g, me.ID, index)
	effectstest.PassPriorityAroundTable(t, g)
}

func wbNotes(g *game.Game, wb uuid.UUID) []string {
	var out []string
	g.ReadSnapshot(func() { out = g.NotesForEffect(wb) })
	return out
}

// wbActivate pays {6}, taps The Whiteboarder and lets the ability begin
// resolving.
func wbActivate(t *testing.T, g *game.Game, me *game.Player, wb uuid.UUID) {
	t.Helper()
	effectstest.FillPool(me, 6)
	if err := g.ActivateCatalogAbility(me.ID, wb, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func wbElemental(t *testing.T, g *game.Game) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Elemental" {
				id = c.InstanceID
			}
		}
	})
	if id == uuid.Nil {
		t.Fatal("no Elemental token was created")
	}
	return id
}

func TestTheWhiteboarderNotesAndMakesATokenWithTheNotedAbility(t *testing.T) {
	g, me, wb := wbTable(t)
	wbCastCaptain(t, g, me, 0) // power 2
	wbCastCaptain(t, g, me, 1) // toughness 2
	wbCastCaptain(t, g, me, 3) // the anthem
	if notes := wbNotes(g, wb); len(notes) != 3 {
		t.Fatalf("notes = %q, want a power, a toughness and an ability", notes)
	}
	zombie := effectstest.B16Creature(g, me.ID, "Zombie", "Creature — Zombie", 1, 1, "B")
	before, _ := effectstest.EffectivePTOf(t, g, zombie)

	wbActivate(t, g, me, wb)
	// One noted power and one noted toughness are used as they are; the
	// abilities are "up to two": the anthem, then no more.
	effectstest.AnswerOptionPick(t, g, me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)

	token := wbElemental(t, g)
	// 2/2 as noted, +1/+1: it is white-bordered and The Whiteboarder
	// pumps white-bordered creatures you control.
	if p, tough := effectstest.EffectivePTOf(t, g, token); p != 3 || tough != 3 {
		t.Errorf("the Elemental is %d/%d, want 3/3", p, tough)
	}
	if after, _ := effectstest.EffectivePTOf(t, g, zombie); after != before+1 {
		t.Errorf("your Zombie went from power %d to %d, want one more under the lent anthem", before, after)
	}
	if effectstest.HasKeywordOf(g, token, "deathtouch") {
		t.Error("the Elemental has deathtouch, which was not noted")
	}
	if notes := wbNotes(g, wb); len(notes) != 0 {
		t.Errorf("notes after the token = %q, want everything used erased", notes)
	}
	// The Whiteboarder is not white-bordered.
	if p, _ := effectstest.EffectivePTOf(t, g, wb); p != 0 {
		var printed int
		g.ReadSnapshot(func() { printed = effectstest.FindBattlefieldCardForTest(g, wb).Power })
		if p != printed {
			t.Errorf("The Whiteboarder has power %d, want its printed %d", p, printed)
		}
	}
}

func TestTheWhiteboarderLendsANotedKeywordAndErasesOnlyWhatItUses(t *testing.T) {
	g, me, wb := wbTable(t)
	wbCastCaptain(t, g, me, 0) // power 2
	wbCastCaptain(t, g, me, 0) // power 2 again: a second note
	wbCastCaptain(t, g, me, 1) // toughness 2
	wbCastCaptain(t, g, me, 2) // deathtouch
	if notes := wbNotes(g, wb); len(notes) != 4 {
		t.Fatalf("notes = %q, want two powers, a toughness and deathtouch", notes)
	}
	wbActivate(t, g, me, wb)
	effectstest.AnswerOptionPick(t, g, me.ID, 0) // the first noted power
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, 1) // deathtouch (toughness was the only one)
	effectstest.PassPriorityAroundTable(t, g)

	token := wbElemental(t, g)
	if !effectstest.HasKeywordOf(g, token, "deathtouch") {
		t.Error("the Elemental has no deathtouch, which was noted and chosen")
	}
	notes := wbNotes(g, wb)
	if len(notes) != 1 || !strings.Contains(notes[0], "power 2") {
		t.Errorf("notes after the token = %q, want the second power 2 only", notes)
	}
}

func TestTheWhiteboarderWithNothingNotedMakesAZeroZeroToken(t *testing.T) {
	g, me, wb := wbTable(t)
	wbActivate(t, g, me, wb)
	// Nothing noted: no question, and a token with no power or toughness
	// (CR 208.5: 0), which The Whiteboarder's +1/+1 keeps alive as a 1/1.
	if c := effectstest.LatestOptionPickFor(g, me.ID); c != nil {
		t.Fatalf("asked %+v with nothing noted", c.PickOptions)
	}
	token := wbElemental(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, token); p != 1 || tough != 1 {
		t.Errorf("the Elemental is %d/%d, want 0/0 plus The Whiteboarder's +1/+1", p, tough)
	}
	var base game.Card
	g.ReadSnapshot(func() { base = *effectstest.FindBattlefieldCardForTest(g, token) })
	if base.Power != 0 || base.Toughness != 0 || base.Facts() == nil || base.Facts().BorderColor != "white" || len(base.Colors) != 1 || base.Colors[0] != "U" {
		t.Errorf("the Elemental is %+v, want a white-bordered blue 0/0", base)
	}
}
