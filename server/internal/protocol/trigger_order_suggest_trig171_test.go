package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// trig171: two orders the trig170 audit found (R200, develop 6a22a272c).
// A pending trigger's view usually carries only its label (the
// heuristic's reading), so each row is checked label-only and with its
// printed text.
var (
	trig171Hydra = [2]string{"Whiptongue Hydra — destroy all creatures with flying; put a +1/+1 counter on this creature for each creature destroyed this way",
		"When this creature enters, destroy all creatures with flying. Put a +1/+1 counter on this creature for each creature destroyed this way."}
	trig171EvolveHydra = [2]string{"Evolve — Whiptongue Hydra entered", ""}
	trig171EvolveOther = [2]string{"Evolve — Grizzly Bears entered", ""}
	trig171Graft       = [2]string{"Llanowar Reborn — graft: you may move a +1/+1 counter from this permanent onto that creature",
		"Graft 1 (This land enters with a +1/+1 counter on it. Whenever a creature enters, you may move a +1/+1 counter from this land onto it.)"}
	trig171Fabricate = [2]string{"Cayth, Famed Mechanist — fabricate 1",
		"Fabricate 1 (When this creature enters, put a +1/+1 counter on it or create a 1/1 colorless Servo artifact creature token.)"}
	trig171Aberration = [2]string{"Angelic Aberration — sacrifice any number of creatures each with base power or toughness 1 or less, then create that many 4/4 Eldrazi Angels",
		"When this creature enters, sacrifice any number of creatures each with base power or toughness 1 or less. Create that many 4/4 colorless Eldrazi Angel creature tokens with flying and vigilance."}
	trig171Angels = [2]string{"Resplendent Angel — create a 4/4 white Angel creature token with flying and vigilance",
		"At the beginning of each end step, if you gained 5 or more life this turn, create a 4/4 white Angel creature token with flying and vigilance."}
	trig171Treasure = [2]string{"Pitiless Plunderer — create a Treasure token",
		"Whenever another creature you control dies, create a Treasure token."}
)

func labelOnly(tr [2]string) [2]string { return [2]string{tr[0], ""} }

// #10175: the Hydra's counters on itself before the evolve that compares
// with it, label-only and printed; the graft keeps its place before the
// evolve, and an evolve for another creature keeps its place.
func TestSuggestTriggerOrderEnteringCreaturesOwnCountersBeforeItsEvolve10175(t *testing.T) {
	const rule = "the entering creature's own counters before evolve compares with it"
	wantFirst(t, 40, trig171Hydra, trig171EvolveHydra, rule)
	wantFirst(t, 40, labelOnly(trig171Hydra), trig171EvolveHydra, rule)
	wantUnsorted(t, 40, trig171Hydra, trig171EvolveOther)
	// The audit's batch, in the heuristic's resolution order (graft,
	// evolve, Hydra): the evolve now goes after both.
	for _, hydra := range [][2]string{trig171Hydra, labelOnly(trig171Hydra)} {
		got, sorted := suggestFor(40, trig171Graft, trig171EvolveHydra, hydra)
		if !sorted || got[2] != 1 {
			t.Errorf("graft, evolve, Hydra (%q): order %v (sorted %v), want the evolve last", hydra[1], got, sorted)
		}
	}
	traits := []TriggerTraits{traitsOf(trig171Graft), traitsOf(trig171EvolveHydra), traitsOf(trig171Hydra)}
	if s := TriggerOrderScore([]TriggerTraits{traits[0], traits[2], traits[1]}, 40); s <= TriggerOrderScore(traits, 40) {
		t.Errorf("score of graft, Hydra, evolve %v is not above graft, evolve, Hydra %v", s, TriggerOrderScore(traits, 40))
	}
}

// #10174: Cayth's granted fabricate, label-only or printed, before Angelic
// Aberration's sacrifice of small creatures; a 4/4 maker, a Treasure maker
// keep their place.
func TestSuggestTriggerOrderFabricateBeforeAngelicAberration10174(t *testing.T) {
	const rule = "tokens before a sacrifice of your choice"
	for _, fab := range [][2]string{trig171Fabricate, labelOnly(trig171Fabricate)} {
		for _, ab := range [][2]string{trig171Aberration, labelOnly(trig171Aberration)} {
			wantFirst(t, 40, fab, ab, rule)
		}
	}
	for _, maker := range [][2]string{trig171Angels, trig171Treasure} {
		for _, ab := range [][2]string{trig171Aberration, labelOnly(trig171Aberration)} {
			if got, sorted := suggestFor(40, ab, maker); sorted {
				t.Errorf("%q beside %q: reordered to %v", maker[0], ab[1], got)
			}
		}
	}
	tr := traitsOf(labelOnly(trig171Fabricate))
	if !tr.MakesCreatures || !tr.TokenSized || tr.TokenPower != 1 || tr.TokenToughness != 1 || !tr.MakesCounters {
		t.Errorf("fabricate label read as %+v, want a 1/1 creature maker and a counter maker", tr)
	}
	if ab := traitsOf(labelOnly(trig171Aberration)); !ab.SacrificesBaseSmall || ab.SacrificeBaseMax != 1 {
		t.Errorf("Aberration label: SacrificesBaseSmall %v max %d, want true 1", ab.SacrificesBaseSmall, ab.SacrificeBaseMax)
	}
	// Fabricate 2's label reads as two Servos; a label that is no
	// fabricate gets no reminder.
	if got := fabricateReminder(&StackItemView{Label: "Angel of Invention — fabricate 2"}); !strings.Contains(got, "create 2 1/1 colorless servo") {
		t.Errorf("fabricate 2 reminder %q", got)
	}
	if got := fabricateReminder(&StackItemView{Label: "Weaver — fabricate the thing"}); got != "" {
		t.Errorf("non-numeric fabricate reminder %q, want none", got)
	}
	// The heuristic's batch at seed 170401 T7, the Aberration first as
	// declared: the fabricate is moved before it.
	if got, sorted := suggestFor(40, labelOnly(trig171Aberration), labelOnly(trig171Fabricate)); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("Aberration, fabricate: order %v (sorted %v), want the fabricate first", got, sorted)
	}
}
