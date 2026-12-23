package protocol

import (
	"reflect"
	"testing"
)

// #7394 (trigaudit13, cube table C5, seed 720500, turn 8): Silumgar
// Scavenger entered beside its controller's untapped Genesis Chamber, and
// the pre-sort kept the exploit first. With the Chamber first, the
// exploit can sacrifice the new Myr: the Scavenger still gets its counter
// and haste, and no real creature is given up ("tokens before a
// sacrifice of your choice", #7337). Exploit's only text is its reminder
// (CR 702.110a), and the Chamber's "that creature's controller creates"
// is the Scavenger's controller's here.

const (
	exploitLabel7394 = "Silumgar Scavenger — exploit"
	exploitText7394  = "Exploit (When this creature enters, you may sacrifice a creature.)"
	chamberLabel7394 = "Genesis Chamber — that creature's controller creates a Myr"
	chamberText7394  = "Whenever a nontoken creature enters, if this artifact is untapped, that creature's controller creates a 1/1 colorless Myr artifact creature token."
)

func TestExploitReadsAsASacrificeOfYourChoice(t *testing.T) {
	if !traitsOf([2]string{exploitLabel7394, exploitText7394}).SacrificesChosen {
		t.Error("exploit is not read as a sacrifice of its controller's choice")
	}
	// Exploit's payoff, and a trigger that only names the keyword
	// elsewhere, sacrifice nothing.
	for _, tc := range [][2]string{
		{"Silumgar Scavenger — put a +1/+1 counter on it; it gains haste until end of turn if it exploited that creature", ""},
		{"Skull Skaab — create a 2/2 black Zombie creature token with decayed", "Whenever a creature you control exploits a nontoken creature, create a 2/2 black Zombie creature token with decayed."},
	} {
		if traitsOf(tc).SacrificesChosen {
			t.Errorf("%s: read as a sacrifice of its controller's choice", tc[0])
		}
	}
}

// batchView7394 is a view with one trigger_order prompt for `me`: the
// exploit of a creature `scavengerController` controls (a token when
// `token`), and Genesis Chamber's Myr, in the collected order.
func batchView7394(me, scavengerController string, token bool) *GameView {
	v := &GameView{}
	v.Seats = []PlayerView{{ID: me, Life: 20}, {ID: "opp", Life: 20}}
	v.Battlefield.Cards = []CardView{
		{InstanceID: "scavenger", Name: "Silumgar Scavenger", Controller: scavengerController, TypeLine: "Creature — Zombie Bird", IsToken: token},
		{InstanceID: "chamber", Name: "Genesis Chamber", Controller: me, TypeLine: "Artifact"},
	}
	v.PendingTriggers = []StackItemView{
		{ID: "exploit", Kind: "triggered", Controller: me, SourceCardID: "scavenger", Label: exploitLabel7394, AbilityText: exploitText7394},
		{ID: "myr", Kind: "triggered", Controller: me, SourceCardID: "chamber", Label: chamberLabel7394, AbilityText: chamberText7394},
	}
	// TriggerOptions is stack order, top last: the exploit resolves first.
	v.PendingChoices = []PendingChoiceView{{
		ID: "c", Kind: "trigger_order", Chooser: me,
		TriggerOptions: []ReplacementOptionView{
			{ID: "myr", Label: chamberLabel7394, SourceCardID: "chamber"},
			{ID: "exploit", Label: exploitLabel7394, SourceCardID: "scavenger"},
		},
	}}
	return v
}

func TestSuggestTriggerOrderGenesisChamberMyrBeforeYourOwnExploit(t *testing.T) {
	v := batchView7394("me", "me", false)
	stampTriggerOrderSuggestions(v)
	c := v.PendingChoices[0]
	if want := []string{"myr", "exploit"}; !reflect.DeepEqual(c.TriggerOrderSuggested, want) {
		t.Fatalf("suggested %v, want %v (the Myr first, so the exploit can sacrifice it)", c.TriggerOrderSuggested, want)
	}
	if c.TriggerOrderSuggestedWhy != "tokens before a sacrifice of your choice" {
		t.Errorf("why %q", c.TriggerOrderSuggestedWhy)
	}
}

// When the batch shows no creature of the chooser's entering, "that
// creature's controller" may be another player, and the order is kept.
func TestSuggestTriggerOrderGenesisChamberMyrForAnotherPlayerKeepsTheExploitFirst(t *testing.T) {
	for _, tc := range []struct {
		name       string
		controller string
		token      bool
	}{
		{"an opponent's creature", "opp", false},
		{"a token, which the Chamber skips", "me", true},
	} {
		v := batchView7394("me", tc.controller, tc.token)
		stampTriggerOrderSuggestions(v)
		if got, want := v.PendingChoices[0].TriggerOrderSuggested, []string{"exploit", "myr"}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: suggested %v, want %v", tc.name, got, want)
		}
	}
}

// Amphin Mutineer's "that creature's controller" is the controller of
// the creature it exiles, and Bramble Sovereign's token is a copy, so
// neither is read as the entering creature's controller's token.
func TestEntererTokensReadOnlyAnEnteringCreaturesController(t *testing.T) {
	if !traitsOf([2]string{chamberLabel7394, chamberText7394}).TokensForEnterer {
		t.Error("Genesis Chamber's Myr is not read as the entering creature's controller's")
	}
	for _, tc := range [][2]string{
		{"Amphin Mutineer — exile up to one target non-Salamander creature; that creature's controller creates a Salamander",
			"When this creature enters, exile up to one target non-Salamander creature. That creature's controller creates a 4/3 blue Salamander Warrior creature token."},
		{"Bramble Sovereign — that creature's controller creates a token that's a copy of it",
			"Whenever another nontoken creature enters, you may pay {1}{G}. If you do, that creature's controller creates a token that's a copy of that creature."},
	} {
		if traitsOf(tc).TokensForEnterer {
			t.Errorf("%s: read as the entering creature's controller's token", tc[0])
		}
	}
}
