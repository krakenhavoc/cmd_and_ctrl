package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7612: a reveal land's "you may reveal a Swamp or Mountain card from
// your hand; if you don't, it enters tapped" crosses as the land types it
// names, with no land_entry, since the hand decides.
func TestRevealLandEntryCrossesAsItsLandTypes(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	for _, tc := range []struct{ name, oracle, types string }{
		{"Foreboding Ruins", "5c87e2fa-77f1-4978-b25f-f14d227301d1", "Swamp Mountain"},
		{"Prairie Stream", "5330e24a-8568-446e-840a-594cd08bd1bc", ""},
	} {
		c := rowsFixtureCard(tc.name, "Land", tc.oracle, me.ID)
		c.AddKnower(me.ID)
		g.WithWriteLock(func() { me.Hand.PushTop(c) })
		g.BumpLayerVersionForTest()
		v := findCardView(t, seatZones(ViewOfGameFor(g, me.ID.String()), me.ID.String()), c.InstanceID)
		var entry, types string
		if v.Purpose != nil {
			entry, types = v.Purpose.LandEntry, v.Purpose.LandEntryRevealsLandTypes
		}
		if entry != "" || types != tc.types {
			t.Errorf("%s: land_entry %q, reveals %q; want \"\" and %q", tc.name, entry, types, tc.types)
		}
	}
}

// #7612: a search's option says what a row that asks other lands what
// they could produce would add (Cactus Preserve, with judged-69a7f8ae's
// three lands out), and whether a row's activation condition fails now
// (Shrine of the Forsaken Gods' seven lands).
func TestASearchedLandsRowsReadTheBoard(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	newCard := func(name, typeLine, oracle string) game.Card {
		c := game.NewCard(name, me.ID)
		c.TypeLine, c.OracleID, c.Controller = typeLine, oracle, me.ID
		c.AddKnower(me.ID)
		return c
	}
	cactus := newCard("Cactus Preserve", "Land — Desert", "8da29533-f389-4bc2-ab9b-b469f893a362")
	shrine := newCard("Shrine of the Forsaken Gods", "Land", "8ea46945-d5ab-4209-b473-4769e7b8b962")
	g.WithWriteLock(func() {
		g.Battlefield.PushTop(newCard("Temple of Triumph", "Land", "6f0d94d9-64bb-4175-83bc-301e8f79f54f"))
		g.Battlefield.PushTop(newCard("Forest", "Basic Land — Forest", ""))
		g.Battlefield.PushTop(newCard("Shefet Dunes", "Land — Desert", "8305715e-f711-47d6-8efe-d0efe4ced418"))
		me.Library.PushTop(cactus)
		me.Library.PushTop(shrine)
	})
	g.BumpLayerVersionForTest()
	g.QueueChoiceForEffect(game.PendingChoice{
		Kind:        game.PendingChoiceSearchLibrary,
		Chooser:     me.ID,
		Count:       1,
		Reason:      "search for a land",
		SearchCards: []uuid.UUID{cactus.InstanceID, shrine.InstanceID},
		SearchMax:   1,
	})
	rows := func() map[string][]ManaAbilityView {
		out := map[string][]ManaAbilityView{}
		for _, o := range choiceFor(t, ViewOfGameFor(g, me.ID.String()), string(game.PendingChoiceSearchLibrary)).Options {
			out[o.Name] = o.ManaAbilities
		}
		return out
	}
	got := rows()
	if c := got["Cactus Preserve"]; len(c) != 1 || c[0].ProducesNow != "{W|R|G|C}" {
		t.Errorf("Cactus Preserve's rows = %+v, want one that produces {W|R|G|C} now", c)
	}
	if s := got["Shrine of the Forsaken Gods"]; len(s) != 2 || s[0].ConditionUnmet || !s[1].ConditionUnmet {
		t.Errorf("Shrine's rows on three lands = %+v, want the {C}{C} row's condition unmet", s)
	}
	g.WithWriteLock(func() {
		for range 4 {
			g.Battlefield.PushTop(newCard("Forest", "Basic Land — Forest", ""))
		}
	})
	g.BumpLayerVersionForTest()
	if s := rows()["Shrine of the Forsaken Gods"]; len(s) != 2 || s[1].ConditionUnmet {
		t.Errorf("Shrine's rows on seven lands = %+v, want no unmet condition", s)
	}
}
