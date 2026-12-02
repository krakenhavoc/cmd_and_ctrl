package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// free_play_exile_view_test.go — #6091. Djinn of Wishes' "reveal the top
// card of your library. You may play that card without paying its mana
// cost. If you don't, exile it." asks under the exile form of the land
// offer's keyword, play_or_exile, with "Exile it" as the decline. The
// reveal makes the prompt public: every viewer gets the keyword, the
// branches and the card, which is what the client words "it is exiled"
// from.
func TestARevealedTopLandOfferThatExilesIsWordedForEveryViewer(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	them := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	advanceTo(t, g, game.StepPrecombatMain)
	land := game.NewCard("Forest", me.ID)
	land.TypeLine = "Basic Land — Forest"
	me.Library.PushTop(land)
	g.WithWriteLock(func() {
		if err := g.OfferFreePlayFromTopOrHandForEffect(game.FreePlayFromTop{
			Player: me.ID, Source: uuid.New(), SourceName: "Test Djinn",
			MaxManaValue: 1 << 20, Land: true, Reveal: true, DeclineToExile: true,
		}); err != nil {
			t.Fatalf("offer: %v", err)
		}
	})
	for _, viewer := range []string{me.ID.String(), them.ID.String()} {
		var offer *PendingChoiceView
		v := ViewOfGameFor(g, viewer)
		for i := range v.PendingChoices {
			if v.PendingChoices[i].Kind == string(game.PendingChoiceMayCast) {
				offer = &v.PendingChoices[i]
			}
		}
		if offer == nil {
			t.Fatalf("viewer %s: no may_cast", viewer)
		}
		if offer.MayCastKeyword != "play_or_exile" || offer.AcceptLabel != "Play it" || offer.DeclineLabel != "Exile it" {
			t.Errorf("viewer %s: keyword %q, labels %q / %q", viewer, offer.MayCastKeyword, offer.AcceptLabel, offer.DeclineLabel)
		}
		if offer.MayCastCard != land.InstanceID.String() {
			t.Errorf("viewer %s: may_cast_card %q, want the revealed land", viewer, offer.MayCastCard)
		}
	}
}
