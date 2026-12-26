package heuristic

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7717: Howling Mine draws for the bot too, so it is no target for a held
// answer, and a counterspell in hand is no spare removal spell.

// chosenLabel is the move decided on: Rank also lists the casts a hold
// keeps back.
func chosenLabel(t *testing.T, cfg Config, in aiseat.Input) string {
	t.Helper()
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label
}

func sharedDrawOff() Config {
	c := DefaultConfig()
	c.PriceSharedDrawEngines = false
	return c
}

// TestRemovalIsNotSpentOnAMineThatDrawsForTheBot pins
// judged-ef3c7b62-447-s2: each switch alone leaves Anguished Unmaking a
// target, and with both it stays in hand.
func TestRemovalIsNotSpentOnAMineThatDrawsForTheBot(t *testing.T) {
	in := loadStrengthPosition(t, "judged-ef3c7b62-447-s2")
	if got := chosenLabel(t, DefaultConfig(), in); got != "Pass priority" {
		t.Errorf("on: chose %q, want a pass", got)
	}
	// #8399's KeepAnswersForCommanders also keeps these answers in round 3
	// (no commander has been cast), so each old exile is read without it.
	before := sharedDrawOff()
	before.KeepAnswersForCommanders = false
	if got := chosenLabel(t, before, in); !strings.HasSuffix(got, "targeting Howling Mine") {
		t.Errorf("without PriceSharedDrawEngines: chose %q, want the old exile of Howling Mine", got)
	}
	off := DefaultConfig()
	off.KeepAnswersSkipsCounters = false
	off.KeepAnswersForCommanders = false
	if got := chosenLabel(t, off, in); !strings.HasSuffix(got, "targeting Everflowing Chalice") {
		t.Errorf("without KeepAnswersSkipsCounters: chose %q, want the old exile of Everflowing Chalice", got)
	}
}

func TestSharedDrawEnginePrice(t *testing.T) {
	in := loadStrengthPosition(t, "judged-ef3c7b62-447-s2")
	price := func(cfg Config, edit func(*protocol.CardView, *protocol.PlayerView)) float64 {
		st := NewWithConfig(cfg).newState(in)
		id := ""
		for k, c := range st.bf {
			if c.Name == "Howling Mine" {
				id = k
			}
		}
		if id == "" {
			t.Fatal("no Howling Mine on the battlefield")
		}
		mine, seat := *st.bf[id], *st.seat
		if edit != nil {
			edit(&mine, &seat)
		}
		st.bf[id], st.seat = &mine, &seat
		return st.cardTargetValue(cfg, id)
	}
	on, off := DefaultConfig(), sharedDrawOff()
	row := func(p protocol.PurposeView) func(*protocol.CardView, *protocol.PlayerView) {
		return func(c *protocol.CardView, _ *protocol.PlayerView) {
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "row", Purpose: &p}}
		}
	}
	untapped, before := price(on, nil), price(off, nil)
	if untapped >= before {
		t.Errorf("Howling Mine is priced %.3f, want less than %.3f with the switch off", untapped, before)
	}
	tapped := func(c *protocol.CardView, _ *protocol.PlayerView) { c.Tapped = true }
	if got := price(on, tapped); got <= untapped || got >= before {
		t.Errorf("a tapped Howling Mine is priced %.3f, want between %.3f and %.3f: it gives one draw fewer", got, untapped, before)
	}
	// Only the Mine's own text stops while it's tapped: an attacking
	// Nekusar still draws.
	st := New().newState(in)
	loss := func(typeLine string, tapped bool) float64 {
		return st.sharedDrawLoss(on, &protocol.CardView{Controller: "someone else", TypeLine: typeLine, Tapped: tapped,
			AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{DrawStepDraws: 1}}}})
	}
	if up, down := loss("Creature", false), loss("Creature", true); up <= 0 || up != down {
		t.Errorf("a creature with the row costs the bot %.3f untapped and %.3f tapped, want the same", up, down)
	}
	if up, down := loss("Artifact", false), loss("Artifact", true); down <= 0 || down >= up {
		t.Errorf("an artifact with the row costs the bot %.3f untapped and %.3f tapped, want less tapped", up, down)
	}
	// With a library this short the bot wants no more cards.
	short := func(_ *protocol.CardView, s *protocol.PlayerView) { s.Library.Count = 6 }
	if got := price(on, short); math.Abs(got-before) > 1e-9 {
		t.Errorf("with six cards left Howling Mine is priced %.3f, want %.3f", got, before)
	}
	// The opposite case: an engine that draws only for its controller is
	// as good a target as before, and a better one than the Mine.
	oneSided := row(protocol.PurposeView{Fires: "your_upkeep", Draws: 1})
	got, was := price(on, oneSided), price(off, oneSided)
	if math.Abs(got-was) > 1e-9 {
		t.Errorf("a one-sided draw engine is priced %.3f, want %.3f as with the switch off", got, was)
	}
	if got <= before {
		t.Errorf("a one-sided draw engine is priced %.3f, want more than the Mine's old %.3f", got, before)
	}
	// Two cards each never take the price below nothing.
	if got := price(on, row(protocol.PurposeView{DrawStepDraws: 2})); got != 0 {
		t.Errorf("a permanent that gives the bot two cards a turn is priced %.3f, want 0", got)
	}
}

// TestRemovalStillGoesAtAOneSidedDrawEngine is the same window with the
// Mine drawing for its controller alone: the bot exiles it.
func TestRemovalStillGoesAtAOneSidedDrawEngine(t *testing.T) {
	in := loadStrengthPosition(t, "judged-ef3c7b62-447-s2")
	found := false
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.Name == "Howling Mine" {
			found = true
			c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "At the beginning of your upkeep, draw a card.",
				Purpose: &protocol.PurposeView{Fires: "your_upkeep", Draws: 1}}}
		}
	}
	if !found {
		t.Fatal("no Howling Mine on the battlefield")
	}
	if got := chosenLabel(t, DefaultConfig(), in); !strings.HasSuffix(got, "targeting Howling Mine") {
		t.Errorf("chose %q, want the one-sided engine exiled", got)
	}
}

func TestCountersAreNotCountedAsSpareRemoval(t *testing.T) {
	in := loadStrengthPosition(t, "judged-ef3c7b62-447-s2")
	st := New().newState(in)
	off := DefaultConfig()
	off.KeepAnswersSkipsCounters = false
	if got := st.instantAnswers(DefaultConfig()); got != 3 {
		t.Errorf("counted %d instant answers, want 3: Anguished Unmaking, Void Rend and Path to Exile", got)
	}
	if got := st.instantAnswers(off); got != 5 {
		t.Errorf("counted %d instant answers with the switch off, want 5 with the two counterspells", got)
	}
}

func TestSharedDrawSwitchesAreOffInTheBaseline(t *testing.T) {
	d, b := DefaultConfig(), BaselineConfig()
	if !d.PriceSharedDrawEngines || !d.KeepAnswersSkipsCounters || b.PriceSharedDrawEngines || b.KeepAnswersSkipsCounters {
		t.Error("want both #7717 switches on by default and off in the baseline")
	}
}
