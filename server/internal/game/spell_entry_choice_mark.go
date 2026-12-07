package game

import (
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// spell_entry_choice_mark.go — S82 GAP9 seam S9-15 (#6479): a spell mark
// whose counter KIND is chosen as the permanent enters. Champions of Tyr's
// boon: "When you cast a creature spell, that creature enters the
// battlefield with your choice of a +1/+1 counter, a flying counter, or a
// lifelink counter on it."
//
// The mark is the same StackItem.PromisedCounters entry a fixed-kind mark
// is (spell_entry_counters_mark.go), with PromisedCounter.Choose naming the
// kinds and Kind left empty, so the pre-entry seeding
// (promisedEntryCountersLocked) passes over it. The choice is made as the
// permanent enters, through the same option prompt the catalog's own "enters
// with your choice of counters" clauses use (Wingfold Pteron's AsEnters):
// queued with the entry's other hooks, before anything else can act, and
// the chosen counters are put on through AddCounterForEffect, so a counter
// doubler applies. The mark lives on the spell object, so a copy (which has
// none) and a spell that left the stack get nothing (CR 400.7).
//
// Plain data: the answer's continuation is an option-pick key registered
// here, and the prompt carries the permanent and the kinds as Carry and
// Words.

// chosenEntryCounterPicked is the controller's answer: Carry[0] is the
// permanent, Nums[i] the count for Words[i]. An on-disk key: never renamed,
// never reused.
var chosenEntryCounterPicked OptionPickThen

func init() {
	chosenEntryCounterPicked = RegisterOptionPickThen("spell-mark/enters-with-chosen-counter", chosenEntryCounterAnswered)
}

func chosenEntryCounterAnswered(g *Game, r OptionPicked) error {
	if r.Option == nil || len(r.Carry) == 0 || r.Index < 0 || r.Index >= len(r.Words) || r.Index >= len(r.Nums) {
		return nil
	}
	id := r.Carry[0]
	if findBattlefieldCard(g, id) == nil {
		return nil
	}
	return g.AddCounterForEffect(id, r.Words[r.Index], r.Nums[r.Index])
}

// queueChosenEntryCountersLocked asks, for each choice mark on the spell
// that became `entered`, which kind it enters with. Nothing for a spell with
// no such mark.
//
// Caller must hold g.mu (write).
func (g *Game) queueChosenEntryCountersLocked(entered uuid.UUID, item *StackItem) {
	if item == nil || entered == uuid.Nil {
		return
	}
	for _, m := range item.PromisedCounters {
		if m.Choose == "" || m.Count <= 0 {
			continue
		}
		kinds := strings.Split(m.Choose, "|")
		options := make([]ChoiceOption, len(kinds))
		nums := make([]int, len(kinds))
		for i, k := range kinds {
			options[i] = ChoiceOption{Label: chosenCounterLabel(k, m.Count)}
			nums[i] = m.Count
		}
		source := m.Source
		if source == uuid.Nil {
			source = entered
		}
		question := "Choose the counter it enters with"
		if m.SourceName != "" {
			question = m.SourceName + " — choose the counter it enters with"
		}
		g.QueueOptionPickForEffect(OptionPickPrompt{
			Chooser:  item.Controller,
			Source:   source,
			Question: question,
			Options:  options,
			ThenKey:  chosenEntryCounterPicked,
			Carry:    []uuid.UUID{entered},
			Words:    kinds,
			Nums:     nums,
		})
	}
}

// chosenCounterLabel is an option's text: "A flying counter", "2 +1/+1
// counters".
func chosenCounterLabel(kind string, n int) string {
	if n == 1 {
		return "A " + kind + " counter"
	}
	return strconv.Itoa(n) + " " + kind + " counters"
}
