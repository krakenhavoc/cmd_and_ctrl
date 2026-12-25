package protocol

import (
	"strings"
	"testing"
)

// #8285 (trig58): a trigger whose source has left the battlefield reads
// its own power as the source last existed (CR 608.2h), so a counter
// that lands afterwards can't raise it, and a counter on that source
// lands on nothing. Labels are the engine's, ability texts the printed
// lines.

var (
	trig58Juri = [2]string{"Juri, Master of the Revue — damage equal to its power to any target",
		"When Juri dies, it deals damage equal to its power to any target."}
	trig58Cordial = [2]string{"Cordial Vampire — a +1/+1 counter on each Vampire you control",
		"Whenever Cordial Vampire or another creature dies, put a +1/+1 counter on each Vampire you control."}
	trig58Elenda = [2]string{"Elenda, the Dusk Rose — put a +1/+1 counter on it",
		"Whenever another creature dies, put a +1/+1 counter on Elenda."}
	trig58Bill = [2]string{"Bristly Bill, Spine Sower — a +1/+1 counter on target creature",
		"Landfall — Whenever a land you control enters, put a +1/+1 counter on target creature. If you control six or more lands, put two +1/+1 counters on that creature instead."}
)

// trig58View is a trigger_order prompt over Juri's dies trigger and one
// other, with Juri on the battlefield or not. The base order (the last
// option resolves first) puts Juri's trigger first.
func trig58View(juriOnBattlefield bool, other [2]string) *GameView {
	v := &GameView{
		Seats: []PlayerView{{ID: "me", Life: 40}},
		PendingTriggers: []StackItemView{
			{ID: "juri-trigger", Label: trig58Juri[0], AbilityText: trig58Juri[1], SourceCardID: "juri"},
			{ID: "other-trigger", Label: other[0], AbilityText: other[1], SourceCardID: "other"},
		},
		PendingChoices: []PendingChoiceView{{Kind: "trigger_order", Chooser: "me", TriggerOptions: []ReplacementOptionView{
			{ID: "other-trigger", Label: other[0]},
			{ID: "juri-trigger", Label: trig58Juri[0]},
		}}},
	}
	v.Battlefield.Cards = []CardView{{InstanceID: "other"}}
	if juriOnBattlefield {
		v.Battlefield.Cards = append(v.Battlefield.Cards, CardView{InstanceID: "juri"})
	}
	return v
}

func TestSuggestTriggerOrderReadsADepartedSourcesPowerAsLastKnown(t *testing.T) {
	// Juri is in the graveyard: Cordial Vampire's counters can't raise the
	// damage, so the batch keeps its order and claims no power rule.
	v := trig58View(false, trig58Cordial)
	stampTriggerOrderSuggestions(v)
	c := v.PendingChoices[0]
	if strings.Contains(c.TriggerOrderSuggestedWhy, "power") {
		t.Errorf("Juri's last-known power was read as raised by the counters: %q", c.TriggerOrderSuggestedWhy)
	}
	if len(c.TriggerOrderSuggested) != 2 || c.TriggerOrderSuggested[0] != "juri-trigger" {
		t.Errorf("the suggestion moved the counters first: %v", c.TriggerOrderSuggested)
	}

	// The same pair with Juri still on the battlefield keeps the rule.
	v = trig58View(true, trig58Cordial)
	stampTriggerOrderSuggestions(v)
	c = v.PendingChoices[0]
	if c.TriggerOrderSuggestedWhy != "counters before what reads power" || c.TriggerOrderSuggested[0] != "other-trigger" {
		t.Errorf("with Juri on the battlefield: order %v, why %q", c.TriggerOrderSuggested, c.TriggerOrderSuggestedWhy)
	}
}

// A counter a departed source would put on itself lands on nothing, so
// it is no counter maker; a counter on another creature is still one.
func TestWithoutDepartedSourcePower(t *testing.T) {
	elenda := traitsOf(trig58Elenda)
	if !elenda.MakesCounters || !elenda.BoostsSelf {
		t.Fatalf("Elenda's counter on herself: %+v", elenda)
	}
	withoutDepartedSourcePower(&elenda)
	if elenda.MakesCounters || elenda.BoostsSelf {
		t.Errorf("a departed Elenda's counter on herself still makes counters: %+v", elenda)
	}
	bill := traitsOf(trig58Bill)
	withoutDepartedSourcePower(&bill)
	if !bill.MakesCounters {
		t.Errorf("a counter on a target creature is not its source's: %+v", bill)
	}
	juri := traitsOf(trig58Juri)
	if !juri.ReadsOwnPower {
		t.Fatalf("Juri's dies trigger is not read as reading its own power: %+v", juri)
	}
	withoutDepartedSourcePower(&juri)
	if juri.ReadsPower || juri.ReadsOwnPower {
		t.Errorf("a departed Juri still reads power: %+v", juri)
	}
}
