package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// look_option_purpose_test.go — #7411: the cards a library look offers say
// what they do, as a hand card does. The library zone itself carries
// neither field, and an opponent is sent none of it.

func TestLookOptionsCarryPurposeAndRows(t *testing.T) {
	g := newTwoSeatGame(t)
	me, them := g.Seats[0], g.Seats[1]
	put := func(name, oracle, typeLine string) {
		c := game.NewCard(name, me.ID)
		c.TypeLine, c.OracleID, c.Controller = typeLine, oracle, me.ID
		me.Library.PushTop(c)
	}
	put("Rapid Hybridization", "06692cd9-ac2f-4a32-8fd1-043ba3c0fe71", "Instant")
	put("Oversimplify", "25e1d5fe-c2d8-4a11-ad54-bf1626f9ab45", "Sorcery")
	put("Scrawling Crawler", "1d60c80d-9a95-4051-bbf7-02ca51ee1be2", "Artifact Creature — Phyrexian Construct")
	theirs := game.NewCard("Runeclaw Bear", them.ID)
	theirs.TypeLine, theirs.Controller = "Creature — Bear", them.ID
	g.Battlefield.PushTop(theirs)
	g.WithWriteLock(func() {
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser: me.ID, Question: "Look — put one of them into your hand",
			Cards: g.LookAtTopOfLibraryForEffect(me.ID, 3), Min: 1, Max: 1, Zone: game.ZoneLibrary,
		})
	})

	opts := map[string]CardView{}
	mine := FilterViewFor(ViewOfGame(g), me.ID.String())
	for _, o := range mine.PendingChoices[0].Options {
		opts[o.Name] = o
	}
	if p := opts["Rapid Hybridization"].Purpose; p == nil || p.Targets == nil || (*p.Targets)[0].Returns == nil || (*p.Targets)[0].Returns.CreatureTokens != 1 {
		t.Errorf("Rapid Hybridization purpose = %+v, want the returned 3/3", p)
	}
	// #7147: and what it could target now.
	if lt := opts["Rapid Hybridization"].LegalTargets; lt == nil || len(lt.Cards) != 1 || lt.Cards[0] != theirs.InstanceID.String() {
		t.Errorf("Rapid Hybridization legal targets = %+v, want the opponent's Bear", lt)
	}
	if lt := opts["Scrawling Crawler"].LegalTargets; lt != nil {
		t.Errorf("Scrawling Crawler carries legal targets %+v", lt)
	}
	if p := opts["Oversimplify"].Purpose; p == nil || p.Sweep == nil || p.Sweep.Matches != "creatures" {
		t.Errorf("Oversimplify purpose = %+v, want a creature sweep", p)
	}
	if n := len(opts["Scrawling Crawler"].AbilityRows); n != 2 {
		t.Errorf("Scrawling Crawler has %d ability rows, want 2", n)
	}
	if n := len(FilterViewFor(ViewOfGame(g), them.ID.String()).PendingChoices[0].Options); n != 0 {
		t.Errorf("the opponent sees %d looked-at cards", n)
	}
}

// A pick over a hand card is unchanged: the hand zone already says it.
func TestHandPickOptionsCarryNoPurpose(t *testing.T) {
	g := newTwoSeatGame(t)
	me := g.Seats[0]
	c := game.NewCard("Oversimplify", me.ID)
	c.TypeLine, c.OracleID, c.Controller = "Sorcery", "25e1d5fe-c2d8-4a11-ad54-bf1626f9ab45", me.ID
	me.Hand.PushTop(c)
	g.WithWriteLock(func() {
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser: me.ID, Question: "Discard a card", Cards: []uuid.UUID{c.InstanceID}, Min: 1, Max: 1, Zone: game.ZoneHand,
		})
	})
	if o := FilterViewFor(ViewOfGame(g), me.ID.String()).PendingChoices[0].Options[0]; o.Purpose != nil || o.AbilityRows != nil {
		t.Errorf("a hand pick's option carries %+v / %+v", o.Purpose, o.AbilityRows)
	}
}
