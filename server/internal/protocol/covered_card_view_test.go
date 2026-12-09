package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// covered_card_view_test.go — Squirrel Farm's reveal with the artist credit
// covered (S82 gap11 k015, #6479, owner answer Q32 (a)): every viewer gets
// the guess prompt's text-only card and a log line naming it, and no viewer
// gets the card's image, its artist, a reveal frame or a knower's view of it.
func TestCoveredRevealIsTextOnlyForEveryViewer(t *testing.T) {
	g := buildActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{
			InstanceID: id, Name: "Guay Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}",
			Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID, ScryfallID: "scry-guay-bear",
			Printed: &game.PrintedFacts{Artist: "Rebecca Guay"},
		})
		if !g.RevealCoveredForEffect(me.ID, uuid.Nil, id, "Squirrel Farm — reveal a card, covering the artist credit") {
			t.Fatal("the hand card was not revealed")
		}
		g.QueueWordPromptForEffect(game.WordPrompt{
			Chooser: opp.ID, Reason: "Squirrel Farm — guess the artist of the revealed card",
			Vocabulary: game.WordVocabularyArtist, Covered: id,
		})
	})

	for _, viewer := range []string{me.ID.String(), opp.ID.String(), SpectatorViewerID} {
		v := FilterViewFor(ViewOfGame(g), viewer)
		c := choiceFor(t, v, string(game.PendingChoiceWord))
		want := CoveredCardView{Name: "Guay Bear", ManaCost: "{1}{G}", TypeLine: "Creature — Bear", PT: "2/2"}
		if c.CoveredCard == nil || *c.CoveredCard != want {
			t.Errorf("viewer %s: covered_card = %+v, want %+v", viewer, c.CoveredCard, want)
		}
		raw, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		for _, leak := range []string{"Rebecca Guay", "scry-guay-bear", id.String()} {
			if strings.Contains(string(raw), leak) {
				t.Errorf("viewer %s: the prompt carries %q: %s", viewer, leak, raw)
			}
		}
		if len(v.Reveals) != 0 {
			t.Errorf("viewer %s: a reveal frame was projected (it shows the image): %+v", viewer, v.Reveals)
		}
		named := false
		for _, e := range v.Log {
			if e.Kind == LogReveal && strings.Contains(e.Text, "Guay Bear") {
				named = true
			}
		}
		if !named {
			t.Errorf("viewer %s: no log line names the revealed card", viewer)
		}
		if viewer == opp.ID.String() {
			for _, s := range v.Seats {
				for _, hc := range s.Hand.Cards {
					if hc.InstanceID == id.String() {
						t.Errorf("the opponent's view holds the covered card's face: %+v", hc)
					}
				}
			}
		}
	}

	// Once the card leaves the hand the prompt shows nothing.
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	if c := choiceFor(t, ViewOfGame(g), string(game.PendingChoiceWord)); c.CoveredCard != nil {
		t.Errorf("a card no longer in hand is still shown: %+v", c.CoveredCard)
	}
}
