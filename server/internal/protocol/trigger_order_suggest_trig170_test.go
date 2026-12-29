package protocol

import "testing"

// trig170: Athreos, Shroud-Veiled returns a creature with a coin counter
// that died; Mari, the Killing Quill exiles the same card with a hit
// counter (seed 170002, turn 9). Athreos goes first, or its trigger finds
// no card to return (CR 400.7).
var (
	trig170Athreos = [2]string{"Athreos, Shroud-Veiled — return that card to the battlefield under your control",
		"Whenever a creature with a coin counter on it dies or is put into exile, return that card to the battlefield under your control."}
	trig170Mari = [2]string{"Mari, the Killing Quill — exile it with a hit counter on it",
		"Whenever a creature an opponent controls dies, exile it with a hit counter on it."}
	trig170Valkyrie = [2]string{"Valkyrie's Call — return it with a +1/+1 counter, with flying and as an Angel too",
		"Whenever a nontoken, non-Angel creature you control dies, return that card to the battlefield under its owner's control with a +1/+1 counter on it. It has flying and is an Angel in addition to its other types."}
	trig170Rider = [2]string{"Murderous Rider — put it on the bottom of its owner's library",
		"When this creature dies, put it on the bottom of its owner's library."}
)

func TestSuggestTriggerOrderReturnsADyingCardBeforeAnotherExileOfIt(t *testing.T) {
	const rule = "a return of a dying card before another trigger exiles it"
	wantFirst(t, 40, trig170Athreos, trig170Mari, rule)
	wantFirst(t, 40, trig170Athreos, trig50Patron, rule)
	wantFirst(t, 40, trig170Athreos, trig170Rider, rule)
	// Mimic Vat's take is a "may": the player can decline it after the
	// return, so the order stays theirs.
	wantUnsorted(t, 40, trig170Athreos, trig50Vat)
	// Two returns, or a return beside a creature's own undying, keep
	// their place.
	wantUnsorted(t, 40, trig170Athreos, trig170Valkyrie)
	if tr := traitsOf(trig170Valkyrie); !tr.ReturnsDyingCard {
		t.Errorf("Valkyrie's Call: ReturnsDyingCard false, want true; traits %+v", tr)
	}
	if tr := traitsOf(trig170Mari); tr.ReturnsDyingCard {
		t.Errorf("Mari: ReturnsDyingCard true, want false")
	}
}

// The audit's whole batch: two Athreos returns and four Mari exiles.
// Both returns resolve before every exile.
func TestSuggestTriggerOrderAthreosBeforeEveryMariExile(t *testing.T) {
	traits := []TriggerTraits{traitsOf(trig170Athreos), traitsOf(trig170Mari), traitsOf(trig170Mari),
		traitsOf(trig170Mari), traitsOf(trig170Mari), traitsOf(trig170Athreos)}
	order, sorted := SuggestTriggerOrder(traits, 20)
	if !sorted {
		t.Fatalf("not sorted: %v", order)
	}
	for i, x := range order {
		if wantAthreos := i < 2; (x == 0 || x == 5) != wantAthreos {
			t.Fatalf("order %v: want both Athreos returns (0 and 5) first", order)
		}
	}
}
