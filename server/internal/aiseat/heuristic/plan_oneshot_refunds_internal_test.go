package heuristic

import "testing"

// TestOneShotRefundedSpendsOnlyWhatTheSpellNeeds is oneShotRefunded on
// its own: an untapper at slot 0, then a second card.
func TestOneShotRefundedSpendsOnlyWhatTheSpellNeeds(t *testing.T) {
	island := manaU | manaOfLand
	for _, tc := range []struct {
		name          string
		base, oneShot []manaUnit
		tapped        int
		second        string
		sweep         bool
		discards      bool
		want          bool
	}{
		{name: "the refund pays the second", base: []manaUnit{manaC}, oneShot: []manaUnit{manaAnyColor}, tapped: 3, second: "{2}{U}", want: true},
		{name: "a spare one-shot pays nothing else", base: []manaUnit{manaC}, oneShot: []manaUnit{manaAnyColor, manaAnyColor}, tapped: 3, second: "{3}{U}"},
		{name: "whichever one is spare", base: []manaUnit{manaC}, oneShot: []manaUnit{manaC, manaAnyColor}, tapped: 3, second: "{3}{U}"},
		{name: "two when it needs two", oneShot: []manaUnit{manaAnyColor, manaAnyColor}, tapped: 3, second: "{2}{U}", want: true},
		{name: "fewer lands back than it costs", base: []manaUnit{manaC}, oneShot: []manaUnit{manaAnyColor}, tapped: 1, second: "{U}"},
		{name: "not when plain mana starts it", base: []manaUnit{manaC, manaU}, oneShot: []manaUnit{manaAnyColor}, tapped: 3, second: "{4}{U}"},
		{name: "a discard stays behind a sweep", base: []manaUnit{manaC}, oneShot: []manaUnit{manaAnyColor}, tapped: 3, second: "{U}", sweep: true, discards: true},
		{name: "a sweep it cannot discard may follow", base: []manaUnit{manaC}, oneShot: []manaUnit{manaAnyColor}, tapped: 3, second: "{U}", sweep: true, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &landRefund{n: 3, landsPay: true}
			for range tc.tapped {
				r.tapped = append(r.tapped, island)
			}
			cands := []*planCandidate{
				{cost: parseManaCost("{1}{U}", 0), refund: r, discards: tc.discards},
				{cost: parseManaCost(tc.second, 0), sweep: tc.sweep},
			}
			s := setSearch{base: tc.base, oneShot: tc.oneShot}
			_, order, got := s.oneShotRefunded(cands, withoutRefunds(cands), identityOrder(2), 3, nil)
			if got != tc.want || (got && order[0] != 0) {
				t.Errorf("paid = %v in order %v, want %v", got, order, tc.want)
			}
		})
	}
}
