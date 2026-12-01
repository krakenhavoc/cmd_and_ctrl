package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// land_mana_type_replacement_test.go — #5458 (S82 seam
// land-mana-type-replacement): Deep Water's replacement.
//
//	106.1b There are six types of mana: white, blue, black, red, green, and
//	       colorless.
//	106.12 To "tap [a permanent] for mana" is to activate a mana ability of
//	       that permanent that includes the {T} symbol in its activation
//	       cost. ...
//	106.12b A replacement effect that applies if a permanent "is tapped for
//	       mana" ... modifies the mana production event while such an
//	       ability is resolving and producing mana ...
//	614.1a Effects that use the word "instead" are replacement effects. ...

func landManaTypeGame(t *testing.T) (g *Game, mine, theirs, rock uuid.UUID) {
	t.Helper()
	g = newActiveGame(t)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	mine, theirs, rock = uuid.New(), uuid.New(), uuid.New()
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(Card{InstanceID: mine, Name: "Land", TypeLine: "Land", Owner: me, Controller: me})
		g.Battlefield.PushTop(Card{InstanceID: theirs, Name: "Land", TypeLine: "Land", Owner: opp, Controller: opp})
		g.Battlefield.PushTop(Card{InstanceID: rock, Name: "Rock", TypeLine: "Artifact", Owner: me, Controller: me})
		if !g.LandsYouTapProduceTypeThisTurnForEffect(uuid.Nil, me, "U", "Deep Water") {
			t.Fatal("the replacement was not registered")
		}
	})
	return g, mine, theirs, rock
}

// CR 106.1b, 106.12b, 614.1a: every mana of my land's tap becomes {U},
// colourless included, one for one. An opponent's land, a production that is
// not a tap, and a nonland source are untouched. The record survives a
// strict restore.
func TestCR10612bLandYouTapProducesBlueInsteadOfAnyOtherType(t *testing.T) {
	g, mine, theirs, rock := landManaTypeGame(t)
	g = strictRestore(t, g)
	me, opp := g.Seats[0].ID, g.Seats[1].ID
	for _, tc := range []struct {
		name    string
		who     uuid.UUID
		source  uuid.UUID
		fromTap bool
		in      []string
		want    []string
	}{
		{"a Forest", me, mine, true, []string{"G"}, []string{"U"}},
		{"a Wastes", me, mine, true, []string{"C"}, []string{"U"}},
		{"two colourless", me, mine, true, []string{"C", "C"}, []string{"U", "U"}},
		{"a Karoo's two colours", me, mine, true, []string{"W", "R"}, []string{"U", "U"}},
		{"already blue", me, mine, true, []string{"U"}, []string{"U"}},
		{"not tapped for mana", me, mine, false, []string{"C"}, []string{"C"}},
		{"an opponent's land", opp, theirs, true, []string{"G"}, []string{"G"}},
		{"not a land", me, rock, true, []string{"C"}, []string{"C"}},
	} {
		var got []string
		g.ReadSnapshot(func() { got = g.producedManaPreviewLocked(tc.who, tc.source, tc.in, tc.fromTap) })
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %v became %v, want %v", tc.name, tc.in, got, tc.want)
		}
	}
}

// The auto-tap planner books what the land will make: a {C} slot is a {U}
// slot, as is a {W}/{R} pick.
func TestLandManaIsTypeIsPricedForThePlanner(t *testing.T) {
	g, mine, _, _ := landManaTypeGame(t)
	me := g.Seats[0].ID
	var wastes, pick []ProducedManaEntry
	g.ReadSnapshot(func() {
		wastes = g.priceProducedSlotsLocked(me, mine, []ProducedManaEntry{{Options: []string{"C"}}}, true)
		pick = g.priceProducedSlotsLocked(me, mine, []ProducedManaEntry{{Options: []string{"W", "R"}}}, true)
	})
	if len(wastes) != 1 || !slices.Equal(wastes[0].Options, []string{"U"}) {
		t.Errorf("a {C} slot is priced %+v, want one {U} slot", wastes)
	}
	if len(pick) != 1 || !slices.Equal(pick[0].Options, []string{"U"}) {
		t.Errorf("a {W}/{R} pick is priced %+v, want one {U} slot", pick)
	}
}

// A land that changes controller is judged by who controls it as it is
// tapped: "a land you control".
func TestLandManaIsTypeFollowsTheLandsController(t *testing.T) {
	g, _, theirs, _ := landManaTypeGame(t)
	me := g.Seats[0].ID
	g.WithWriteLock(func() { findBattlefieldCard(g, theirs).Controller = me })
	var got []string
	g.ReadSnapshot(func() { got = g.producedManaPreviewLocked(me, theirs, []string{"G"}, true) })
	if !slices.Equal(got, []string{"U"}) {
		t.Errorf("a land I now control made %v, want U", got)
	}
}

// Registration refuses a type that is not one of the five colours and a
// record with no player.
func TestLandManaIsTypeRefusesABadRecord(t *testing.T) {
	g := newActiveGame(t)
	g.WithWriteLock(func() {
		for _, bad := range []string{"", "C", "purple"} {
			if g.LandsYouTapProduceTypeThisTurnForEffect(uuid.Nil, g.Seats[0].ID, bad, "Deep Water") {
				t.Errorf("registered a replacement for %q", bad)
			}
		}
		if g.LandsYouTapProduceTypeThisTurnForEffect(uuid.Nil, uuid.Nil, "U", "Deep Water") {
			t.Error("registered a replacement for no player")
		}
	})
	if playerColorModProblem(Mod{Kind: ModLandManaIsTypeForPlayer, Colors: []string{"U"}}) == "" {
		t.Error("a record with no player is accepted")
	}
}
