package protocol

import (
	"reflect"
	"testing"
)

// trig105: a count of your graveyard before a creature that died beside it
// returns itself. Labels are the engine's; the pending triggers of a
// sweeper carry no ability text.

var (
	trig105Spider = [2]string{"Skyfisher Spider — you may gain 1 life for each creature card in your graveyard; if you do, exile this card", ""}
	trig105Rider  = [2]string{"Murderous Rider — put it on the bottom of its owner's library", ""}
	trig105Vat    = [2]string{"Mimic Vat — exile that card; if you do, exile any cards imprinted on Mimic Vat and imprint the card", ""}
	trig105Spirit = [2]string{"Hallowed Spiritkeeper — create X 1/1 white Spirit creature tokens with flying, where X is the number of creature cards in your graveyard", ""}
)

func TestSuggestTriggerOrderAGraveyardCountBeforeADyingCreatureReturnsItself(t *testing.T) {
	const rule = "a count of your graveyard before a dying creature returns itself"
	for _, back := range [][2]string{
		{"Persist — return Persistent Constrictor", ""},
		{"Undying — return Gleeful Arsonist", ""},
		{"Enduring Curiosity — return it to the battlefield; it's an enchantment, not a creature", ""},
		{"Otherworldly Escort — return it to the battlefield with four charge counters; it's a Spirit Detective", ""},
		{"Ashcloud Phoenix — return it to the battlefield face down under your control", ""},
		{"Ashcloud Phoenix — return it", "When this creature dies, return it to the battlefield face down under your control."},
	} {
		if !traitsOf(back).ReturnsDyingSelf {
			t.Errorf("%q: not read as a dying card's own return", back[0])
		}
		wantFirst(t, 40, trig105Spider, back, rule)
		wantFirst(t, 40, trig105Spirit, back, rule)
	}
	// The Spider's exile of its own card spares Murderous Rider's move of
	// its own card, so the count goes first there too.
	wantFirst(t, 40, trig105Spider, trig105Rider, rule)
	// Hallowed Spiritkeeper before the Rider is the trig50 rule's.
	wantFirst(t, 40, trig105Spirit, trig105Rider, "a count of your graveyard before a dying card leaves it")
	// Mimic Vat could take the Spider's own card: kept as it was.
	wantUnsorted(t, 40, trig105Spider, trig105Vat)
	// Two returns, or a return beside a trigger that counts nothing, keep
	// their place.
	wantUnsorted(t, 40, [2]string{"Persist — return Persistent Constrictor", ""}, [2]string{"Undying — return Gleeful Arsonist", ""})
	wantUnsorted(t, 40, [2]string{"Blood Artist — target player loses 1 life and you gain 1 life", ""}, [2]string{"Undying — return Gleeful Arsonist", ""})
}

// The Spider's own return (an undying it was given) is its own card: its
// exile first would lose the return, so the pair keeps its place.
func TestSuggestTriggerOrderAGraveyardCountKeepsItsPlaceBesideItsOwnReturn(t *testing.T) {
	spider := TriggerTraitsOf(&StackItemView{Label: trig105Spider[0], SourceCardID: "spider"}, nil)
	undying := TriggerTraitsOf(&StackItemView{Label: "Undying — return Skyfisher Spider", SourceCardID: "spider"}, nil)
	for _, traits := range [][]TriggerTraits{{spider, undying}, {undying, spider}} {
		if got, sorted := SuggestTriggerOrder(traits, 40); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
			t.Errorf("reordered to %v", got)
		}
	}
}

// trig105: Chimil's end-step discover before Murmuration's count of the
// spells cast this turn: the spell it casts is one more Bird.
func TestSuggestTriggerOrderADiscoverBeforeACountOfYourSpells(t *testing.T) {
	const rule = "a spell cast from what a trigger finds before a count of your spells"
	murmuration := [2]string{"Murmuration — for each spell you've cast this turn, create a 1/2 blue Bird creature token with flying named Storm Crow", ""}
	for _, finder := range [][2]string{
		{"Chimil, the Inner Sun — discover 5", ""},
		{"Bloodbraid Challenger — cascade", ""},
	} {
		wantFirst(t, 40, finder, murmuration, rule)
	}
	// A draw beside the count keeps its place.
	wantUnsorted(t, 40, [2]string{"Phyrexian Arena — you draw a card and you lose 1 life", ""}, murmuration)
}
