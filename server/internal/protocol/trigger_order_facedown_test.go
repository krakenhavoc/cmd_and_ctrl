package protocol

import (
	"strings"
	"testing"
)

func TestSuggestTriggerOrderManifestsBeforeATurnFaceUp(t *testing.T) {
	// #7067, seed 90202 turns 9 and 10 (3 seats): Curator Beastie's
	// manifest dread before Ugin's Mastery, whose "may" picks the
	// face-down creature as it resolves.
	mastery := [2]string{"Ugin's Mastery — you may turn a face-down creature you control face up",
		"Whenever you attack with creatures with total power 6 or greater, you may turn a face-down creature you control face up."}
	beastie := [2]string{"Curator Beastie — manifest dread",
		"Whenever this creature enters or attacks, manifest dread. (Look at the top two cards of your library. Put one onto the battlefield face down as a 2/2 creature and the other into your graveyard. Turn it face up any time for its mana cost if it's a creature card.)"}
	whisperwood := [2]string{"Whisperwood Elemental — manifest the top card of your library",
		"At the beginning of your end step, manifest the top card of your library."}
	cloak := [2]string{"Veiled Ascension — you may cloak the top card of your library",
		"At the beginning of your upkeep, you may cloak the top card of your library."}
	nelly := [2]string{"Nelly Borca — suspect target creature, then goad all suspected creatures",
		"Whenever Nelly Borca attacks, suspect target creature. Then goad all suspected creatures."}
	for _, tc := range []struct {
		name  string
		maker [2]string
		batch [][2]string // in the order they would resolve unasked
	}{
		{"Beastie after the Mastery", beastie, [][2]string{mastery, beastie}},
		{"Beastie already first", beastie, [][2]string{beastie, mastery}},
		{"with Nelly Borca, as seed 90202 turn 9", beastie, [][2]string{nelly, mastery, beastie}},
		{"a manifest", whisperwood, [][2]string{mastery, whisperwood}},
		{"a cloak", cloak, [][2]string{mastery, cloak}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := suggestFor(30, tc.batch...)
			at := map[string]int{}
			for i, x := range got {
				at[tc.batch[x][0]] = i
			}
			if at[tc.maker[0]] > at[mastery[0]] {
				t.Fatalf("order %v: the face-down maker must resolve before Ugin's Mastery", got)
			}
		})
	}
	ts := []TriggerTraits{
		TriggerTraitsOf(&StackItemView{Label: beastie[0], AbilityText: beastie[1]}, nil),
		TriggerTraitsOf(&StackItemView{Label: mastery[0], AbilityText: mastery[1]}, nil),
	}
	if why := TriggerOrderSuggestedWhy(ts, 30); !strings.Contains(why, "a face-down creature before what turns one face up") {
		t.Errorf("why = %q", why)
	}
	// The labels alone, as a view without printed text carries them.
	if got := TriggerTraitsOf(&StackItemView{Label: mastery[0]}, nil); !got.TurnsFaceUp || got.MakesFaceDown {
		t.Errorf("Ugin's Mastery: traits = %+v, want a turn-face-up reader", got)
	}
	if got := TriggerTraitsOf(&StackItemView{Label: beastie[0]}, nil); !got.MakesFaceDown || got.TurnsFaceUp {
		t.Errorf("Curator Beastie: traits = %+v, want a face-down maker", got)
	}
	// Not readers: a targeted turn-face-up picks as it goes on the
	// stack (CR 603.3d), Trail of Mystery's "is turned face up" is its
	// condition, and Gonti's "exile it face down" puts nothing onto
	// the battlefield.
	for _, x := range [][2]string{
		{"Turn face up — turn target face-down creature you control face up", "When this enters, turn target face-down creature you control face up."},
		{"Trail of Mystery — it gets +2/+2 until end of turn", "Whenever a permanent you control is turned face up, if it's a creature, it gets +2/+2 until end of turn."},
	} {
		if got := TriggerTraitsOf(&StackItemView{Label: x[0], AbilityText: x[1]}, nil); got.TurnsFaceUp {
			t.Errorf("%q: read as a turn-face-up reader", x[0])
		}
	}
	gonti := TriggerTraitsOf(&StackItemView{Label: "Gonti, Canny Acquisitor — look at the top card of that player's library, then exile it face down",
		AbilityText: "Whenever one or more creatures you control deal combat damage to a player, look at the top card of that player's library, then exile it face down. You may play that card for as long as it remains exiled."}, nil)
	if gonti.MakesFaceDown {
		t.Errorf("Gonti read as a face-down maker")
	}
}
