package protocol

import (
	"reflect"
	"testing"
)

// #8704: Benthic Anomaly's cast trigger makes one token whose power and
// toughness are the totals of the creatures it chooses, one for each
// opponent. Its controller's own damage to each creature resolving first
// kills those creatures before they are chosen. In seed 12600102 (data126,
// round 8) Kozilek's Return went first: it killed Gonti (5/5) and
// Psychosis Crawler (4/4), and the token was a 5/6 copy of Junk Winder
// alone instead of about 14/15, which the 5 damage could not have killed.
func TestSuggestTriggerOrderBenthicAnomalyBeforeYourDamageSweep(t *testing.T) {
	benthic := [2]string{"Benthic Anomaly — for each opponent, choose a creature; create a token copy of one of them",
		"When you cast this spell, for each opponent, choose a creature that player controls. Create a token that's a copy of one of those creatures, except its power is equal to the total power of those creatures, its toughness is equal to the total toughness of those creatures, and it's a colorless Eldrazi creature."}
	kozilek := [2]string{"Kozilek's Return — exile it from your graveyard; if you do, it deals 5 damage to each creature",
		"Whenever you cast an Eldrazi creature spell with mana value 7 or greater, you may exile Kozilek's Return from your graveyard. If you do, Kozilek's Return deals 5 damage to each creature."}
	for _, pair := range [][2][2]string{{kozilek, benthic}, {benthic, kozilek}} {
		got, sorted := suggestFor(30, pair[0], pair[1])
		want := []int{1, 0}
		if pair[0] == benthic {
			want = []int{0, 1}
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("harvest %q first: order %v (sorted %v), want Benthic Anomaly's copy to resolve before the damage", pair[0][0], got, sorted)
		}
	}
	// The labels alone, as the bot's view usually carries a pending
	// trigger, read the same way.
	if got, _ := suggestFor(30, [2]string{kozilek[0], ""}, [2]string{benthic[0], ""}); !reflect.DeepEqual(got, []int{1, 0}) {
		t.Errorf("labels only: order %v, want Benthic Anomaly first", got)
	}
	// A destroy-all destroys the token as well, so it keeps its place.
	avatar := [2]string{"Wakening Sun's Avatar — destroy all non-Dinosaur creatures",
		"When this creature enters, if you cast it from your hand, destroy all non-Dinosaur creatures."}
	if got, sorted := suggestFor(30, avatar, benthic); sorted || !reflect.DeepEqual(got, []int{0, 1}) {
		t.Errorf("order %v (sorted %v): beside a destroy-all the batch is kept", got, sorted)
	}
}
