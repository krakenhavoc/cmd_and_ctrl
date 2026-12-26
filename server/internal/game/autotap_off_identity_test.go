package game

import (
	"testing"

	"github.com/google/uuid"
)

// tap65 (#8559): stampOffIdentity marks the colours outside a known
// commander identity, and the generic tier counts them for nothing.
func TestStampOffIdentityCountsOutsideColoursForNothing(t *testing.T) {
	castle := tapSource{CardID: uuid.New(), Slots: []ProducedManaEntry{{Options: []string{"W"}}}}
	fountain := tapSource{CardID: uuid.New(), Slots: []ProducedManaEntry{{Options: []string{"W", "U"}}}}
	cases := []struct {
		name         string
		id           commanderIdentity
		castle, foun int
	}{
		{"temur", commanderIdentity{State: identityKnown, Colors: []string{"G", "R", "U"}}, 0, 1},
		{"azorius", commanderIdentity{State: identityKnown, Colors: []string{"W", "U"}}, 1, 2},
		{"colourless commander", commanderIdentity{State: identityKnown}, 0, 0},
		{"no commander", commanderIdentity{State: identityNoCommander}, 1, 2},
		{"unknown identity", commanderIdentity{State: identityUnknown}, 1, 2},
	}
	for _, tc := range cases {
		srcs := stampOffIdentity([]tapSource{castle, fountain}, tc.id)
		tiers := permanentGenericTiers(srcs)
		if tiers[castle.CardID] != tc.castle || tiers[fountain.CardID] != tc.foun {
			t.Errorf("%s: tiers %d/%d, want %d/%d", tc.name, tiers[castle.CardID], tiers[fountain.CardID], tc.castle, tc.foun)
		}
		o := newGenericRecruitOrder(srcs)
		for i, s := range srcs {
			if got := genericColourCount(o.colors[o.perm[i]], s.OffIdentity); got != tiers[s.CardID] {
				t.Errorf("%s: recruit order tier %d, permanentGenericTiers %d", tc.name, got, tiers[s.CardID])
			}
		}
	}
}
