package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d055_test.go — Onslaught "Words of ..." enchantments, gap batch d055
// (#5610, S82): each test plays the real catalog entry, pays {1} for the
// one-shot replacement and then draws.

const (
	d055WordsOfWaste   = "3fe5cfcd-b25f-49d8-9f60-8b4c388a9c68"
	d055WordsOfWilding = "888582df-4fe2-4d05-9b62-10c90aaa76f2"
	d055WordsOfWind    = "523d3e3d-8fdf-44f8-868d-7b00995e4577"
	d055WordsOfWorship = "f1fad5ab-d087-4912-b1b9-42733fa34707"
)

func TestD055EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d055WordsOfWaste: "Words of Waste", d055WordsOfWilding: "Words of Wilding",
		d055WordsOfWind: "Words of Wind", d055WordsOfWorship: "Words of Worship",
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

// d055Arm puts the enchantment on the active player's side, pays {1} and lets
// the ability resolve, so the next draw is replaced.
func d055Arm(t *testing.T, g *game.Game, name, oracle string) (*game.Player, uuid.UUID) {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	src := effectstest.PushCatalogPermanent(g, me.ID, name, "Enchantment", oracle, false)
	d055Pay(t, g, me, src)
	return me, src
}

func d055Pay(t *testing.T, g *game.Game, me *game.Player, src uuid.UUID) {
	t.Helper()
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, src, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestD055WordsOfWorshipGainsFiveInsteadOfDrawing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := d055Arm(t, g, "Words of Worship", d055WordsOfWorship)
	life, hand := me.Life, me.Hand.Size()
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if me.Life != life+5 {
		t.Errorf("life %d → %d, want +5", life, me.Life)
	}
	if me.Hand.Size() != hand {
		t.Error("a card was drawn as well")
	}
	// The replacement is spent: the next draw is an ordinary draw.
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("second draw: %v", err)
	}
	if me.Hand.Size() != hand+1 || me.Life != life+5 {
		t.Errorf("second draw: hand %d→%d, life %d", hand, me.Hand.Size(), me.Life)
	}
}

func TestD055WordsOfWorshipDoesNothingUntilPaid(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Words of Worship", "Enchantment", d055WordsOfWorship, false)
	life, hand := me.Life, me.Hand.Size()
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if me.Life != life || me.Hand.Size() != hand+1 {
		t.Error("an unpaid Words changed the draw")
	}
}

func TestD055WordsOfWorshipPaidTwiceReplacesTwoDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, src := d055Arm(t, g, "Words of Worship", d055WordsOfWorship)
	d055Pay(t, g, me, src)
	life, hand := me.Life, me.Hand.Size()
	for i := 0; i < 2; i++ {
		if err := g.DrawCard(me.ID); err != nil {
			t.Fatalf("draw %d: %v", i, err)
		}
		// Two replacements for one draw: the player orders them (CR 616.1).
		if p := effectstest.B06ReplacementOrderFor(g, me.ID); p != nil {
			if err := g.ResolveReplacementOrder(p.ID, me.ID, p.ReplacementEffectIDs); err != nil {
				t.Fatalf("order: %v", err)
			}
		}
	}
	if me.Life != life+10 || me.Hand.Size() != hand {
		t.Errorf("two payments: life %d→%d, hand %d→%d, want +10 and no cards", life, me.Life, hand, me.Hand.Size())
	}
}

func TestD055WordsOfWildingMakesABearInsteadOfDrawing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := d055Arm(t, g, "Words of Wilding", d055WordsOfWilding)
	hand := me.Hand.Size()
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	bears := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.Name == "Bear" && c.Power == 2 && c.Toughness == 2 {
			bears++
		}
	}
	if bears != 1 {
		t.Errorf("%d Bear tokens, want 1", bears)
	}
	if me.Hand.Size() != hand {
		t.Error("a card was drawn as well")
	}
}

func TestD055WordsOfWasteMakesEachOpponentDiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	src := effectstest.PushCatalogPermanent(g, me.ID, "Words of Waste", "Enchantment", d055WordsOfWaste, false)
	keep := map[uuid.UUID]uuid.UUID{}
	pitch := map[uuid.UUID]uuid.UUID{}
	for _, p := range g.Seats {
		if p.ID == me.ID {
			continue
		}
		keep[p.ID] = effectstest.HandCardForTest(p, "Keeper", "Creature — Bear", "")
		pitch[p.ID] = effectstest.HandCardForTest(p, "Pitched", "Creature — Bear", "")
	}
	d055Pay(t, g, me, src)
	hand := me.Hand.Size()
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	for _, p := range g.Seats {
		if p.ID == me.ID {
			continue
		}
		effectstest.AnswerDiscard(t, g, p.ID, pitch[p.ID])
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if p.ID == me.ID {
			continue
		}
		if p.Hand.Contains(pitch[p.ID]) || !p.Hand.Contains(keep[p.ID]) {
			t.Errorf("seat %s did not discard exactly the chosen card", p.ID)
		}
	}
	if me.Hand.Size() != hand {
		t.Error("the replaced draw was not cancelled")
	}
}

func TestD055WordsOfWasteWithEmptyHandsStillCancelsTheDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := d055Arm(t, g, "Words of Waste", d055WordsOfWaste)
	for _, p := range g.Seats {
		g.WithWriteLock(func() { p.Hand.Cards = nil })
	}
	hand := me.Hand.Size()
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	if me.Hand.Size() != hand {
		t.Error("the draw was not replaced")
	}
}

func TestD055WordsOfWindEachPlayerReturnsAPermanentTheyControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	src := effectstest.PushCatalogPermanent(g, me.ID, "Words of Wind", "Enchantment", d055WordsOfWind, false)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	only := effectstest.B12Creature(g, opp.ID, "Their Only Bear", "Creature — Bear", 2, 2)
	d055Pay(t, g, me, src)
	hand := me.Hand.Size()
	if err := g.DrawCard(me.ID); err != nil {
		t.Fatalf("draw: %v", err)
	}
	// The opponent has one permanent and is not asked; the caster has the
	// Words and a Bear, and chooses.
	effectstest.AnswerOwnPermanents(t, g, me.ID, mine)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine) || g.Battlefield.Contains(only) {
		t.Error("a chosen permanent stayed on the battlefield")
	}
	if !g.Battlefield.Contains(src) {
		t.Error("the unchosen Words of Wind returned")
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d → %d: the Bear should be back and no card drawn", hand, me.Hand.Size())
	}
}
