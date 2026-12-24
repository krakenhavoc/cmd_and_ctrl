package protocol

import (
	"reflect"
	"strings"
	"testing"
)

// #7826: a trigger whose own loss takes its controller to 0 is lethal
// wherever it resolves, so it goes after the controller's triggers that
// lose no life: Midnight Reaper at 1 life after Grim Haruspex's draw and
// Pitiless Plunderer's Treasure.
var (
	trig35Reaper = [2]string{"Midnight Reaper — 1 damage to you, draw a card",
		"Whenever a nontoken creature you control dies, Midnight Reaper deals 1 damage to you and you draw a card."}
	trig35Haruspex = [2]string{"Grim Haruspex — draw a card",
		"Whenever another nontoken creature you control dies, draw a card."}
	trig35Plunderer = [2]string{"Pitiless Plunderer — create a Treasure",
		`Whenever another creature you control dies, create a Treasure token. (It's an artifact with "{T}, Sacrifice this token: Add one mana of any color.")`}
	trig35Bitterblossom = [2]string{"Bitterblossom — lose 1 life, create a Faerie",
		"At the beginning of your upkeep, you lose 1 life and create a 1/1 black Faerie Rogue creature token with flying."}
	trig35Warden = [2]string{"Soul Warden — gain 1 life",
		"Whenever another creature enters, you gain 1 life."}
)

func TestSuggestTriggerOrderPutsYourLethalLossLast(t *testing.T) {
	for _, c := range []struct {
		name  string
		trigs [][2]string
		want  []int
	}{
		{"Reaper first", [][2]string{trig35Reaper, trig35Haruspex, trig35Plunderer}, []int{1, 2, 0}},
		{"Reaper in the middle", [][2]string{trig35Haruspex, trig35Reaper, trig35Plunderer}, []int{0, 2, 1}},
	} {
		got, sorted := suggestFor(1, c.trigs...)
		if !sorted || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s at 1 life: order %v (sorted %v), want %v", c.name, got, sorted, c.want)
		}
	}
	traits := []TriggerTraits{traitsOf(trig35Haruspex), traitsOf(trig35Plunderer), traitsOf(trig35Reaper)}
	if why := TriggerOrderSuggestedWhy(traits, 1); !strings.Contains(why, "your lethal life loss last") {
		t.Errorf("why %q does not name the rule", why)
	}
}

func TestSuggestTriggerOrderLethalLossLeavesTheseAlone(t *testing.T) {
	// Not lethal: the batch keeps its order.
	if got, sorted := suggestFor(20, trig35Reaper, trig35Haruspex, trig35Plunderer); sorted {
		t.Errorf("at 20 life: order %v, want the harvest order", got)
	}
	// Two lethal losses: neither is moved for the other.
	if got, sorted := suggestFor(1, trig35Reaper, trig35Bitterblossom); sorted {
		t.Errorf("two lethal losses: order %v, want the harvest order", got)
	}
	// A gain still goes first, by "life gain before life loss".
	got, _ := suggestFor(1, trig35Reaper, trig35Warden)
	if !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("a gain beside a lethal loss: order %v, want the gain first", got)
	}
	why := TriggerOrderSuggestedWhy([]TriggerTraits{traitsOf(trig35Warden), traitsOf(trig35Reaper)}, 1)
	if !strings.Contains(why, "life gain before life loss") {
		t.Errorf("why %q does not name life gain before life loss", why)
	}
}
