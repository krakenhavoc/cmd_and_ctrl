package testss82m

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f181_cards_test.go — gap7 batch f181 (#6479). Each test plays the real
// catalog entry and asserts what its text says.

const (
	f181Wheel = "fe65db84-4a19-42e0-8ef8-993c240ae504"
	f181UUD   = "1924bedc-4885-4800-a0fe-d5d98acf63cb"
)

func f181Full(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Errorf("%s is not registered", name)
		return
	}
	if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
	}
}

func TestF181CardsAreRegisteredAndWhole(t *testing.T) {
	f181Full(t, f181Wheel, "Wheel of Not Ideal")
	f181Full(t, f181UUD, "Untap, Upkeep, Draw")
	spec, _ := effects.Lookup(f181Wheel)
	if len(spec.AlternativeCosts) != 1 {
		t.Errorf("Wheel of Not Ideal has %d alternative costs, want its flashback", len(spec.AlternativeCosts))
	}
}

func TestF181WheelDiscardsHandsPassesLibrariesLeftAndDrawsSeven(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	n := len(g.Seats)
	for i, p := range g.Seats {
		p.Hand.Cards = nil
		p.Library.Cards = nil
		p.Graveyard.Cards = nil
		for k := 0; k < 9; k++ {
			p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: libName(i, k), TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
		}
		p.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Old hand " + string(rune('A'+i)), TypeLine: "Sorcery", Owner: p.ID, Controller: p.ID})
	}
	active := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "Wheel of Not Ideal", "Sorcery", f181Wheel, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for i, p := range g.Seats {
		if len(p.Hand.Cards) != 7 {
			t.Errorf("seat %d holds %d cards, want 7", i, len(p.Hand.Cards))
		}
		from := (i + n - 1) % n // the player to this one's right passed this library to their left
		for _, c := range p.Hand.Cards {
			if !strings.HasPrefix(c.Name, "Lib "+string(rune('A'+from))+" ") {
				t.Errorf("seat %d drew %q, want a card from seat %d's library", i, c.Name, from)
			}
			if c.Owner != g.Seats[from].ID {
				t.Errorf("seat %d's %q is owned by someone other than its original owner", i, c.Name)
			}
		}
		if len(p.Library.Cards) != 2 {
			t.Errorf("seat %d's new library has %d cards, want 2 left after drawing 7 of 9", i, len(p.Library.Cards))
		}
		old := false
		for _, c := range p.Graveyard.Cards {
			old = old || strings.HasPrefix(c.Name, "Old hand")
		}
		if !old && p != active {
			t.Errorf("seat %d did not discard its hand", i)
		}
	}
}

func libName(seat, k int) string {
	return "Lib " + string(rune('A'+seat)) + " " + string(rune('0'+k))
}

// f181StepsAfterCast casts Untap, Upkeep, Draw in the precombat main phase with the
// given modes, settles the spell and walks to the beginning of combat, answering
// the steps the added phases ran.
func f181StepsAfterCast(t *testing.T, g *game.Game, modes []int, entwined bool) []game.Step {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	pool := "{U}{C}"
	if entwined {
		pool = "{U}{C}{C}{C}{C}"
	}
	if _, err := effectstest.CastEntwineSpell(g, me, "Untap, Upkeep, Draw", "Sorcery", "{1}{U}", f181UUD, []string{"U"}, pool, modes, entwined, nil); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassUntilSpellResolves(t, g)
	var seen []game.Step
	for i := 0; i < 20 && g.Turn.Step != game.StepBeginCombat; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
		seen = append(seen, g.Turn.Step)
	}
	return seen
}

// f181BeganSince is the untap, upkeep and draw steps that began after event
// sequence number `seq`, in order. An untap step grants no priority, so a walk of
// the cursor never lands on it; the step-began event is its mark.
func f181BeganSince(g *game.Game, seq uint64) []game.Step {
	var out []game.Step
	for _, e := range g.Events {
		if e.Seq > seq && e.Kind == game.EventStepBegan && (e.Step == game.StepUntap || e.Step == game.StepUpkeep || e.Step == game.StepDraw) {
			out = append(out, e.Step)
		}
	}
	return out
}

func countStep(steps []game.Step, s game.Step) int {
	n := 0
	for _, x := range steps {
		if x == s {
			n++
		}
	}
	return n
}

func TestF181AnAdditionalDrawStepDrawsACard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Filler", TypeLine: "Sorcery"})
	before := len(me.Hand.Cards) // before casting: the spell itself is added then spent
	steps := f181StepsAfterCast(t, g, []int{2}, false)
	if countStep(steps, game.StepDraw) != 1 || countStep(steps, game.StepUpkeep) != 0 || countStep(steps, game.StepUntap) != 0 {
		t.Errorf("steps after the main phase %v, want exactly one added draw step before combat", steps)
	}
	if got := len(me.Hand.Cards); got != before+1 {
		t.Errorf("hand %d, want %d (the added draw step drew a card)", got, before+1)
	}
}

func TestF181AnAdditionalUpkeepStepGivesAnUpkeepAndNoDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Filler", TypeLine: "Sorcery"})
	before := len(me.Hand.Cards)
	steps := f181StepsAfterCast(t, g, []int{1}, false)
	if countStep(steps, game.StepUpkeep) != 1 || countStep(steps, game.StepDraw) != 0 || countStep(steps, game.StepUntap) != 0 {
		t.Errorf("steps after the main phase %v, want exactly one added upkeep step", steps)
	}
	if got := len(me.Hand.Cards); got != before {
		t.Errorf("hand %d, want %d (an upkeep draws nothing)", got, before)
	}
}

func TestF181AnAdditionalUntapStepUntapsYourPermanents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	rock := effectstest.B12Permanent(g, me.ID, "Tapped Rock", "Artifact")
	effectstest.TapCard(g, rock)
	if !effectstest.IsTapped(g, rock) {
		t.Fatal("the rock did not tap")
	}
	startSeq := g.Events[len(g.Events)-1].Seq
	f181StepsAfterCast(t, g, []int{0}, false)
	if got := f181BeganSince(g, startSeq); len(got) != 1 || got[0] != game.StepUntap {
		t.Errorf("beginning-phase steps begun after the cast %v, want one added untap step", got)
	}
	if effectstest.IsTapped(g, rock) {
		t.Error("the additional untap step did not untap the rock")
	}
}

func TestF181EntwinedAddsAllThreeNewestFirst(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Filler", TypeLine: "Sorcery"})
	startSeq := g.Events[len(g.Events)-1].Seq
	f181StepsAfterCast(t, g, []int{0, 1, 2}, true)
	order := f181BeganSince(g, startSeq)
	want := []game.Step{game.StepDraw, game.StepUpkeep, game.StepUntap} // CR 500.8: the newest phase first
	if len(order) != 3 || order[0] != want[0] || order[1] != want[1] || order[2] != want[2] {
		t.Errorf("added steps ran %v, want %v", order, want)
	}
}
