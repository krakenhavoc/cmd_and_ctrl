package protocol

// log_token_card_test.go — S7-11 (#6479). A token card put into a zone is
// announced by its own line, naming the card (the ability that made it
// names it in public) and whose zone it went to.

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func TestTokenCardLineNamesTheCardAndTheZone(t *testing.T) {
	g := buildActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{
			Kind: game.EventTokenCardCreated, Actor: me.ID, Target: opp.ID,
			NewZone: game.ZoneLibrary, Label: "Gunk", Amount: 1,
		})
	})
	e := findLog(t, ViewOfGame(g).Log, LogTokenCard)
	if want := me.Name + " created a Gunk token card in " + opp.Name + "'s library"; e.Text != want || e.Label != "Gunk" {
		t.Errorf("entry %+v, want text %q", e, want)
	}

	g = buildActiveGame(t)
	me = g.Seats[0]
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{
			Kind: game.EventTokenCardCreated, Actor: me.ID, Target: me.ID,
			NewZone: game.ZoneHand, Label: "Leeches", Amount: 1,
		})
	})
	e = findLog(t, ViewOfGame(g).Log, LogTokenCard)
	if want := me.Name + " created a Leeches token card in their hand"; e.Text != want {
		t.Errorf("text %q, want %q", e.Text, want)
	}
}
