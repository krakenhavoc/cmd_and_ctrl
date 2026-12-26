package game

import "testing"

// dies_return_footprint_test.go — #8284: keyedBodyFootprints names the
// dies-return bodies by their on-disk keys, since the body values reach
// the table through the engine (an initialization cycle). The keys must
// be the bodies' own.
func TestDiesReturnFootprintKeysNameTheirBodies(t *testing.T) {
	for _, b := range []BodyRef{undyingReturnBody, persistReturnBody, oildyingReturnBody} {
		steps, ok := keyedBodyFootprints[b.key]
		if !ok || len(steps) != 1 || steps[0].Kind != FootprintReturnSourceFromGraveyard {
			t.Errorf("%q: declared %+v, want one FootprintReturnSourceFromGraveyard step", b.key, steps)
		}
	}
	for k, want := range map[string]string{
		undyingReturnBody.key: CounterPlusOne, persistReturnBody.key: CounterMinusOne, oildyingReturnBody.key: counterOilKind,
	} {
		if got := keyedBodyFootprints[k][0].Counter; got != want {
			t.Errorf("%q puts a %q counter, want %q", k, got, want)
		}
	}
}
