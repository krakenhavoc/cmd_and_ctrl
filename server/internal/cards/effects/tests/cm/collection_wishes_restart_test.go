package testscm

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9636: a card that Extrapolate the Impossible left outside the game is
// not a sideboard, so the next wish asks the database before and after a
// restart, and never offers that card alone.
func TestAWishStillAsksTheDatabaseAfterARestart(t *testing.T) {
	for _, restart := range []bool{false, true} {
		effectstest.InstallTestCollection(t)
		g := effectstest.NewSideboardCatalogGame(t, 2) // no sideboard anywhere
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.CastCatalogSpell(t, g, "Extrapolate the Impossible", "Sorcery", effectstest.ExtrapolateOracle, nil)
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.LatestCollectionPickFor(g, me.ID)
		if c == nil {
			t.Fatal("Extrapolate the Impossible did not ask the database")
		}
		if err := g.ResolveOutsideCollection(c.ID, me.ID, []string{"Sol Ring", "Cultivate"}); err != nil {
			t.Fatal(err)
		}
		if effectstest.PendingOfKind(g, game.PendingChoiceOptionPick) != nil {
			effectstest.AnswerChosenPlayer(t, g, me.ID, opp.ID)
		}
		rp := effectstest.LatestRevealPickFor(g, opp.ID)
		if rp == nil {
			t.Fatal("the opponent was not asked")
		}
		if err := g.ResolveRevealPick(rp.ID, opp.ID, []uuid.UUID{effectstest.SideCardID(me, "Cultivate")}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)

		if restart {
			raw, err := json.Marshal(g.CaptureSnapshot())
			if err != nil {
				t.Fatal(err)
			}
			var s game.GameSnapshot
			if err := json.Unmarshal(raw, &s); err != nil {
				t.Fatal(err)
			}
			if g, err = s.RestoreStrict(); err != nil {
				t.Fatal(err)
			}
			me = g.Seats[0]
		}
		if got := effectstest.SideNamed(me); !effectstest.EqualNames(got, []string{"Sol Ring"}) {
			t.Fatalf("restart %v: outside the game: %v, want Sol Ring", restart, got)
		}
		effectstest.CastCatalogSpellWithModes(t, g, "Mastermind's Acquisition", "Sorcery", effectstest.MastermindsOracle, []int{1})
		effectstest.PassPriorityAroundTable(t, g)
		c = effectstest.LatestCollectionPickFor(g, me.ID)
		if c == nil {
			t.Fatalf("restart %v: the wish did not ask the database", restart)
		}
		if !slices.Contains(c.CollectionSuggestions, "Lightning Bolt") {
			t.Errorf("restart %v: suggestions %v", restart, c.CollectionSuggestions)
		}
		if err := g.ResolveOutsideCollection(c.ID, me.ID, []string{"Lightning Bolt"}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if _, ok := effectstest.HandCardNamed(me, "Lightning Bolt"); !ok {
			t.Errorf("restart %v: Lightning Bolt did not come into the hand", restart)
		}
	}
}
