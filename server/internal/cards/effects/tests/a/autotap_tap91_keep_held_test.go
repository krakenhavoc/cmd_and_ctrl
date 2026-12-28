package testsa

import "testing"

// autotap_tap91_keep_held_test.go — tap91, #9599. tap88's two-spell probe
// left four held cards stranded that a wider one-more-tap bound did not
// clear.

// Probe seed 3, board 5293: Mind Stone, Dimir Aqueduct and Mossfire
// Valley pay {1}{B} beside a held {U}.
func TestTap91MindStoneBesideAqueductForAHeldU(t *testing.T) {
	tap86Strands(t, "{1}{B}", "{U}", tap74MindStone, tap78Aqueduct, tap80Mossfire)
}

// Probe seed 1, board 843: the Aqueduct, Mossfire Valley, Mind Stone and
// a Plains pay {2}{W} beside a held {U}.
func TestTap91PlainsMindStoneAqueductForAHeldU(t *testing.T) {
	tap86Strands(t, "{2}{W}", "{U}", tap78Aqueduct, tap80Mossfire, tap74MindStone, tap78Plains)
}

// Probe seed 3, board 1558: Mind Stone, Golgari Rot Farm and Boros Signet
// pay {1}{G} beside a held {B}.
func TestTap91MindStoneBesideRotFarmForAHeldB(t *testing.T) {
	tap86Strands(t, "{1}{G}", "{B}", tap74MindStone, tap74RotFarm, tap76Boros)
}

// Probe seed 1, board 2: two Orzhov Signets and Gruul Turf pay {B}{B}
// beside a held {1}{R}.
func TestTap91TwoOrzhovSignetsAndTurfForAHeld1R(t *testing.T) {
	tap86Strands(t, "{B}{B}", "{1}{R}", tap76Orzhov, tap80Turf, tap76Orzhov)
}

// tap91's probe, seed 2, board 1013: Boros Garrison, Sol Ring and Dimir
// Signet pay {2}{R}{U} beside a held {W}. All three are needed; the
// Garrison's {W} funded the Signet and the {B} floated. Sol Ring's spare
// {C} funds it instead, and the {W} floats.
func TestTap91SolRingFundsTheSignetForAHeldW(t *testing.T) {
	tap86Strands(t, "{2}{R}{U}", "{W}", tap78Garrison, tap74SolRing, tap80DimirSignet)
}

// tap91's audit, seed 13, board 3235 (4–5 sources): Forest, Simic Signet,
// Simic Growth Chamber and Dimir Signet pay {2}{G} beside a held {G}{B}.
// The Chamber funds both Signets, the {B} floats and the Forest pays the
// {G}. Leaving the Forest out for that {G}, the funding re-book must not
// keep a {G} the Forest already pays.
func TestTap91ForestPaysTheHeldGAndTheChainFloatsB(t *testing.T) {
	tap86Strands(t, "{2}{G}", "{G}{B}", tap74Forest, tap76Simic, tap74Chamber, tap80DimirSignet)
}

// Guards: with nothing held the plans are unchanged: the bounce land
// alone, and the Aqueduct beside the Plains. The two-Signet board has no
// guard here (its Signets share a name, which tap74Board keys by), and
// needs none: keepFunding does nothing with no held colour to keep.
func TestTap91BoardsTapAsBeforeWithNothingHeld(t *testing.T) {
	for _, tc := range []struct {
		cost    string
		sources []tap74Source
		want    int
	}{
		{"{1}{B}", []tap74Source{tap74MindStone, tap78Aqueduct, tap80Mossfire}, 1},
		{"{2}{W}", []tap74Source{tap78Aqueduct, tap80Mossfire, tap74MindStone, tap78Plains}, 2},
		{"{1}{G}", []tap74Source{tap74MindStone, tap74RotFarm, tap76Boros}, 1},
	} {
		if got := tap86Taps(t, tc.cost, tc.sources...); got != tc.want {
			t.Errorf("%s with nothing held taps %d sources, want %d", tc.cost, got, tc.want)
		}
	}
}
