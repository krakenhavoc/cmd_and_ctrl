package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// #7580: "each player sacrifices a creature of their choice" includes the
// trigger's controller, who chooses as it resolves, so their own token
// maker goes first, as #7337 does for "you may sacrifice a token". A
// board wipe gives the pair: Living Death's sacrifice gives Doomed
// Dissenter's and Requiem Angel's tokens, and its return gives Fleshbag
// Marauder's and Plaguecrafter's enter triggers, in one batch (trig28's
// targeted test; harvest order first in each pair).
func TestSuggestTriggerOrderTokensBeforeEachPlayersSacrifice(t *testing.T) {
	fleshbag := [2]string{"Fleshbag Marauder — each player sacrifices a creature",
		"When this creature enters, each player sacrifices a creature of their choice."}
	plaguecrafter := [2]string{"Plaguecrafter — each player sacrifices a creature or planeswalker",
		"When this creature enters, each player sacrifices a creature or planeswalker of their choice. Each player who can't discards a card."}
	dissenter := [2]string{"Doomed Dissenter — create a 2/2 Zombie",
		"When this creature dies, create a 2/2 black Zombie creature token."}
	requiem := [2]string{"Requiem Angel — create a 1/1 white Spirit creature token with flying",
		"Whenever another non-Spirit creature you control dies, create a 1/1 white Spirit creature token with flying."}

	for _, c := range []struct {
		name       string
		sac, maker [2]string
	}{
		{"Fleshbag and Doomed Dissenter", fleshbag, dissenter},
		{"Plaguecrafter and Requiem Angel", plaguecrafter, requiem},
		{"Fleshbag and Requiem Angel", fleshbag, requiem},
	} {
		if !traitsOf(c.sac).SacrificesChosen {
			t.Errorf("%s: the sacrifice is not read as its controller's choice", c.name)
		}
		got, sorted := suggestFor(30, c.sac, c.maker)
		if !sorted || !reflect.DeepEqual(got, []int{1, 0}) {
			t.Errorf("%s: order %v (sorted %v), want the token first", c.name, got, sorted)
		}
		if got, sorted := suggestFor(30, c.maker, c.sac); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: order %v (sorted %v), the token was first and must stay first", c.name, got, sorted)
		}
	}
	if why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(dissenter), traitsOf(fleshbag)}, 30); !strings.Contains(why, "tokens before a sacrifice of your choice") {
		t.Errorf("why %q does not name the rule", why)
	}
}

// A sacrifice no token of the controller's can answer keeps its place.
func TestSuggestTriggerOrderEachPlayersSacrificeLeavesTheseAlone(t *testing.T) {
	dissenter := [2]string{"Doomed Dissenter — create a 2/2 Zombie",
		"When this creature dies, create a 2/2 black Zombie creature token."}
	for _, c := range []struct {
		name string
		sac  [2]string
	}{
		{"a nontoken creature", [2]string{"Accursed Marauder — each player sacrifices a nontoken creature",
			"When this creature enters, each player sacrifices a nontoken creature of their choice."}},
		{"each opponent", [2]string{"Dictate of Erebos — each opponent sacrifices a creature",
			"Whenever a creature you control dies, each opponent sacrifices a creature of their choice."}},
	} {
		if traitsOf(c.sac).SacrificesChosen {
			t.Errorf("%s: read as its controller's chosen sacrifice", c.name)
		}
		if got, sorted := suggestFor(30, c.sac, dissenter); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("%s: order %v (sorted %v), want it kept", c.name, got, sorted)
		}
	}
}
