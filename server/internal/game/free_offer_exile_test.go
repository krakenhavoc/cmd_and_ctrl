package game

import (
	"testing"

	"github.com/google/uuid"
)

// free_offer_exile_test.go — #6091: Djinn of Wishes' "you may play that
// card without paying its mana cost. If you don't, exile it." is the
// library-top offer with DeclineToExile, asked under the exile forms of its
// keywords (free_or_exile, play_or_exile, play_or_free_or_exile) so the
// client can say the declined card is exiled. Each shape is checked for its
// keyword, its decline label and where a declined card goes.

// exileOfferOver puts c on top of the active player's library and makes
// the Djinn's offer (any mana value, lands too, revealed) inside an open
// resolution, as the ability makes it.
func exileOfferOver(t *testing.T, c Card) (*Game, *Player, uuid.UUID) {
	t.Helper()
	g := newActiveGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	toMainPhase(t, g)
	c.Owner, c.Controller = me.ID, me.ID
	g.WithWriteLock(func() {
		me.Library.PushTop(c)
		g.resolutionOpen = true
		if err := g.OfferFreePlayFromTopOrHandForEffect(FreePlayFromTop{
			Player: me.ID, Source: uuid.New(), SourceName: "Test Djinn",
			MaxManaValue: 1 << 20, Land: true, Reveal: true, DeclineToExile: true,
		}); err != nil {
			t.Fatalf("OfferFreePlayFromTopOrHandForEffect: %v", err)
		}
	})
	return g, me, c.InstanceID
}

func resolutionCastChoiceFor(g *Game, chooser uuid.UUID) *PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceResolutionCast && c.Chooser == chooser {
			return c
		}
	}
	return nil
}

func TestExileFormOfTheTopOfferAsksUnderItsOwnKeyword(t *testing.T) {
	for _, tc := range []struct {
		name    string
		card    func(uuid.UUID) Card
		kind    PendingChoiceKind
		keyword string
	}{
		{"a spell", func(uuid.UUID) Card {
			return Card{InstanceID: uuid.New(), Name: "Fixture Bolt", TypeLine: "Instant", ManaCost: "{R}"}
		}, PendingChoiceResolutionCast, MayCastKeywordFreeOrExile},
		{"a land", func(uuid.UUID) Card {
			return Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest"}
		}, PendingChoiceMayCast, MayCastKeywordPlayOrExile},
		{"a pathway", pathwayFixture, PendingChoiceResolutionCast, MayCastKeywordPlayOrFreeOrExile},
		{"a spell front and a land back", cheapSpellLandMDFC, PendingChoiceResolutionCast, MayCastKeywordPlayOrFreeOrExile},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, id := exileOfferOver(t, tc.card(uuid.Nil))
			var c *PendingChoice
			if tc.kind == PendingChoiceMayCast {
				c = mayCastChoiceFor(g, me.ID)
			} else {
				c = resolutionCastChoiceFor(g, me.ID)
			}
			if c == nil || c.MayCastKeyword != tc.keyword || c.DeclineLabel != "Exile it" {
				t.Fatalf("offer %+v, want %s under %q declining with \"Exile it\"", c, tc.kind, tc.keyword)
			}
			if tc.kind == PendingChoiceMayCast {
				if err := g.ResolveMayCast(c.ID, me.ID, false); err != nil {
					t.Fatalf("decline: %v", err)
				}
			} else if err := g.ResolvePendingChoice(c.ID, me.ID, nil); err != nil {
				t.Fatalf("decline: %v", err)
			}
			if !g.Exile.Contains(id) || me.Hand.Contains(id) || me.Library.Contains(id) {
				t.Fatalf("the declined card is not in exile (hand %v, library %v)", me.Hand.Contains(id), me.Library.Contains(id))
			}
			if freeCastGrantOn(g, id) != nil {
				t.Error("the free cast outlived the decline")
			}
		})
	}
}

// The hand forms keep their keywords: Ziatora's Envoy is unchanged.
func TestHandFormOfTheTopOfferKeepsItsKeywords(t *testing.T) {
	// combinedOfferOver fails unless the keyword is play_or_free_or_hand.
	_, _, _, c := combinedOfferOver(t, pathwayFixture(uuid.Nil))
	if c.DeclineLabel != "Put it into your hand" {
		t.Errorf("decline label %q", c.DeclineLabel)
	}
}

// The combined exile offer takes a land play of a land face, as the hand
// form does.
func TestCombinedExileOfferPlaysALandFace(t *testing.T) {
	g, me, id := exileOfferOver(t, pathwayFixture(uuid.Nil))
	c := resolutionCastChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no offer")
	}
	if err := g.CastForResolutionChoice(me.ID, c.ID, id, CastSpellParams{FromZone: "library", Face: 1}); err != nil {
		t.Fatalf("play the back face: %v", err)
	}
	if land := findCardForTest(g.Battlefield, id); land == nil || land.ActiveFace != 1 || !land.IsLand() {
		t.Fatalf("on the battlefield: %+v, want the back face", land)
	}
	if g.Exile.Contains(id) {
		t.Error("the played land was also exiled")
	}
	combinedAnswered(t, g, me, id)
}

func TestFreePlayKeywordPredicates(t *testing.T) {
	for k, want := range map[string][2]bool{
		MayCastKeywordPlayOrHand:        {true, false},
		MayCastKeywordPlayOrExile:       {true, false},
		MayCastKeywordPlayOrFreeOrHand:  {false, true},
		MayCastKeywordPlayOrFreeOrExile: {false, true},
		MayCastKeywordFreeOrHand:        {false, false},
		MayCastKeywordFreeOrExile:       {false, false},
	} {
		if got := [2]bool{IsFreePlayLandKeyword(k), IsCombinedFreePlayKeyword(k)}; got != want {
			t.Errorf("%s: land %v combined %v, want %v", k, got[0], got[1], want)
		}
	}
}
