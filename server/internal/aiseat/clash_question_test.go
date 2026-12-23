package aiseat_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// clash_question_test.go — #7481. Config.PriceClashBottom reads a clash's
// option_pick by its question and answers, because the heuristic cannot
// import game. This test resolves the real Pulling Teeth's clash and fails
// if that wording drifts.
func TestClashQuestionCarriesTheWordsThePricerReads(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, p := range []*game.Player{me, opp} {
		c := game.NewCard("Revealed "+p.Name, p.ID)
		c.TypeLine = "Sorcery"
		c.ManaCost = "{2}"
		p.Library.PushTop(c)
	}
	effectstest.CastCatalogSpell(t, g, "Pulling Teeth", "Sorcery", "9c966ba3-3408-4bdd-a4cf-97c9183e1115",
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.PassPriorityAroundTable(t, g)
	for range 8 {
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceOptionPick {
				open = c
				break
			}
		}
		if open == nil {
			break
		}
		if open.Chooser == me.ID && strings.HasPrefix(open.Reason, heuristic.ClashReasonPrefix) {
			want := heuristic.ClashReasonPrefix + "Revealed " + me.Name + heuristic.ClashReasonInfix
			if !strings.HasPrefix(open.Reason, want) {
				t.Errorf("the clash asks %q, want it to start %q", open.Reason, want)
			}
			if len(open.PickOptions) != 2 || open.PickOptions[0].Label != heuristic.ClashTopAnswer || open.PickOptions[1].Label != heuristic.ClashBottomAnswer {
				t.Errorf("the clash offers %+v, want %q then %q", open.PickOptions, heuristic.ClashTopAnswer, heuristic.ClashBottomAnswer)
			}
			return
		}
		pick := 0
		for j, o := range open.PickOptions {
			if o.Player == opp.ID {
				pick = j
			}
		}
		if err := g.ResolveOptionPick(open.ID, open.Chooser, pick); err != nil {
			t.Fatalf("answer %q: %v", open.Reason, err)
		}
	}
	t.Fatal("Pulling Teeth never asked its caster the clash question; the test no longer reaches it")
}
