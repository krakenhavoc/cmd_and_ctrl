package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// #7394, from the trigaudit13 audit (lockstep heuristic games on develop
// e9c640130, cube table C5, seed 720500, turn 8): Silumgar Scavenger
// entered beside its controller's untapped Genesis Chamber.

var (
	trig23bExploit = [2]string{"Silumgar Scavenger — exploit",
		"Exploit (When this creature enters, you may sacrifice a creature.)"}
	trig23bChamber = [2]string{"Genesis Chamber — that creature's controller creates a Myr",
		"Whenever a nontoken creature enters, if this artifact is untapped, that creature's controller creates a 1/1 colorless Myr artifact creature token."}
	trig23bChitter = [2]string{"Chitterspitter — you may sacrifice a token",
		"At the beginning of your upkeep, you may sacrifice a token. If you do, put an acorn counter on this artifact."}
	trig23bRat = [2]string{"Ogre Chitterlord — two Rats",
		"When this creature enters, create two 1/1 black Rat creature tokens."}
)

// stampedOrder runs the view's pre-sort over one trigger_order prompt
// whose options are listed top of the stack first (the engine's order),
// and returns the suggested resolution order as option indexes.
func stampedOrder(t *testing.T, trigs ...[2]string) ([]int, string) {
	t.Helper()
	v := &GameView{Seats: []PlayerView{{ID: "p1", Life: 30}}}
	c := PendingChoiceView{ID: "c", Kind: "trigger_order", Chooser: "p1"}
	for i, tr := range trigs {
		id := string(rune('a' + i))
		c.TriggerOptions = append(c.TriggerOptions, ReplacementOptionView{ID: id, Label: tr[0]})
		v.PendingTriggers = append(v.PendingTriggers, StackItemView{ID: id, Label: tr[0], AbilityText: tr[1]})
	}
	v.PendingChoices = []PendingChoiceView{c}
	stampTriggerOrderSuggestions(v)
	got := []int{}
	for _, id := range v.PendingChoices[0].TriggerOrderSuggested {
		got = append(got, int(id[0]-'a'))
	}
	return got, v.PendingChoices[0].TriggerOrderSuggestedWhy
}

// Exploit's sacrifice is chosen as it resolves, and the Chamber's Myr is
// its controller's own when the creature that entered was theirs: the
// Myr first is one more thing to sacrifice ("tokens before a sacrifice
// of your choice", #7337).
func TestSuggestTriggerOrderEnteringCreaturesTokenBeforeItsExploit(t *testing.T) {
	if tr := traitsOf(trig23bExploit); !tr.SacrificesChosen || !tr.EntersSelf {
		t.Errorf("exploit: SacrificesChosen %v EntersSelf %v, want both true", tr.SacrificesChosen, tr.EntersSelf)
	}
	if tr := traitsOf(trig23bChamber); !tr.TokensForEntering || !tr.TokensForOthers {
		t.Errorf("Chamber alone: TokensForEntering %v TokensForOthers %v, want both true", tr.TokensForEntering, tr.TokensForOthers)
	}
	// Options are listed top of the stack first, so the batch as
	// collected resolves the last option first.
	for _, batch := range [][2][2]string{{trig23bChamber, trig23bExploit}, {trig23bExploit, trig23bChamber}} {
		got, why := stampedOrder(t, batch[0], batch[1])
		chamber := 0
		if batch[1] == trig23bChamber {
			chamber = 1
		}
		if len(got) != 2 || got[0] != chamber {
			t.Errorf("batch %q: order %v, want the Chamber (%d) first", []string{batch[0][0], batch[1][0]}, got, chamber)
			continue
		}
		if !strings.Contains(why, "tokens before a sacrifice of your choice") && why != "" {
			t.Errorf("why %q", why)
		}
	}
	// With no enters trigger of its own creature in the batch, the
	// Chamber's Myr may be another player's: Chitterspitter's sacrifice
	// keeps its place.
	for _, batch := range [][2][2]string{{trig23bChamber, trig23bChitter}, {trig23bChitter, trig23bChamber}} {
		got, why := stampedOrder(t, batch[0], batch[1])
		if !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("batch %q: order %v (%s), want it kept", []string{batch[0][0], batch[1][0]}, got, why)
		}
	}
	// A plain token maker still goes before the exploit.
	if got, sorted := suggestFor(30, trig23bExploit, trig23bRat); !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("Rats and exploit: order %v (sorted %v), want the Rats first", got, sorted)
	}
}
