package testsa

import "testing"

// autotap_tap88_unplanned_test.go — tap88, #9539. tap86's two-spell probe
// left a held card stranded where one more tap keeps it castable: an
// untapped one-mana source pays one of the held card's symbols, and the
// rest floats from a chain the payment's plan funds. Asked for the cost
// plus the held card's pips, the costed planner books that source as
// well, one tap too many.

// Gruul Turf, a Plains and Mossfire Valley pay {1}{G} beside a held
// {1}{W}: the Turf's {R} funds Mossfire for {R}{G}, the {1}{G} is paid,
// one mana floats, and the Plains pays the rest (probe board 1, 1071).
func TestTap88TurfFundsMossfireForAHeldW(t *testing.T) {
	tap86Strands(t, "{1}{G}", "{1}{W}", tap80Turf, tap78Plains, tap80Mossfire)
}

// Boros Garrison, a Plains and Dimir Signet pay {1}{R} beside a held
// {1}{W}: the Garrison's {W} funds the Signet, its {R} and the Signet's
// {U} pay, the {B} floats, and the Plains pays the {W}.
func TestTap88GarrisonFundsTheSignetForAHeldW(t *testing.T) {
	tap86Strands(t, "{1}{R}", "{1}{W}", tap78Garrison, tap78Plains, tap80DimirSignet)
}

// Guards: with nothing held the plan is unchanged, one tap of the
// bounce land.
func TestTap88BounceLandBoardsTapOneWithNothingHeld(t *testing.T) {
	for _, tc := range []struct {
		cost    string
		sources []tap74Source
	}{
		{"{1}{G}", []tap74Source{tap80Turf, tap78Plains, tap80Mossfire}},
		{"{1}{R}", []tap74Source{tap78Garrison, tap78Plains, tap80DimirSignet}},
	} {
		if got := tap86Taps(t, tc.cost, tc.sources...); got != 1 {
			t.Errorf("%s with nothing held taps %d sources, want 1", tc.cost, got)
		}
	}
}
