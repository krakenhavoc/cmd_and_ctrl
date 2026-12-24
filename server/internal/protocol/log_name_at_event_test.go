package protocol

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// log_name_at_event_test.go — #7646. A log line keeps the name the card
// had when the line was written, for every viewer, and keeping it never
// names a card the viewer may not identify now.

// tableViewers is every seat and a spectator: allViewers without the
// admin's view, which hides nothing.
func tableViewers(g *game.Game) []string {
	return append(allViewers(g)[1:], SpectatorViewerID)
}

func logTextsAbout(g *game.Game, viewer string, id uuid.UUID) []string {
	var out []string
	for _, e := range ViewOfGameFor(g, viewer).Log {
		if e.CardID == id.String() {
			out = append(out, e.Text)
		}
	}
	return out
}

// wantLogUnnamed checks that no line viewer reads, in the text or in any
// other field the wire carries, holds one of the names.
func wantLogUnnamed(t *testing.T, g *game.Game, viewer string, names ...string) {
	t.Helper()
	for _, e := range ViewOfGameFor(g, viewer).Log {
		for _, name := range names {
			if strings.Contains(e.Text, name) || strings.Contains(e.Label, name) || strings.Contains(e.Choice, name) {
				t.Errorf("viewer %q: a line names the hidden card %q: %+v", viewer, name, e)
			}
		}
	}
}

// wantLogAsAFreshFold checks the cached log against one projected from
// nothing, so a finished log reused across the change would fail.
func wantLogAsAFreshFold(t *testing.T, g *game.Game) {
	t.Helper()
	text := func(log []LogEvent) []string {
		var out []string
		for _, e := range log {
			out = append(out, e.Text)
		}
		return out
	}
	_, fresh := FullLogOf(g)
	if got, want := text(ViewOfGame(g).Log), text(fresh); !slices.Equal(got, want) {
		t.Errorf("the cached log is not a fresh one:\n got %q\nwant %q", got, want)
	}
}

func wantLogText(t *testing.T, g *game.Game, viewer string, id uuid.UUID, want string) {
	t.Helper()
	got := logTextsAbout(g, viewer, id)
	for _, s := range got {
		if s == want {
			return
		}
	}
	t.Errorf("viewer %q: no line %q; lines about the card: %q", viewer, want, got)
}

// A werewolf that turns over and back: both transform lines name both faces.
func TestATransformLineKeepsItsFacesAfterTheNextTransform(t *testing.T) {
	g, me, _ := attachTable(t)
	id := enterDFC(t, g, me, dfcCard(me.ID, "Brutal Cathar", "Moonrage Brute",
		[]string{game.KeywordDaybound}, []string{game.KeywordNightbound}))
	g.WithWriteLock(func() { g.BecomeNightForEffect() })
	for _, viewer := range append(allViewers(g), SpectatorViewerID) {
		wantLogText(t, g, viewer, id, "Brutal Cathar transformed into Moonrage Brute")
		wantLogText(t, g, viewer, id, "Brutal Cathar entered the battlefield")
	}
	g.WithWriteLock(func() { g.BecomeDayForEffect() })
	for _, viewer := range append(allViewers(g), SpectatorViewerID) {
		wantLogText(t, g, viewer, id, "Moonrage Brute transformed into Brutal Cathar")
		wantLogText(t, g, viewer, id, "Brutal Cathar transformed into Moonrage Brute")
	}
}

// The Adventure half is what was cast and what resolved, also once the
// card is in exile as its creature.
func TestAnAdventureCastKeepsItsNameInTheLogAfterItResolves(t *testing.T) {
	g, me, opp := attachTable(t)
	row := cards.Card{
		ID: uuid.New(), Name: "Bonecrusher Giant // Stomp", Layout: "adventure",
		TypeLine: "Creature — Giant // Instant — Adventure",
		OracleID: uuid.MustParse("d6d72f5f-8f5d-4180-b514-f22ff5482902"),
		CardFaces: []cards.CardFace{
			{Name: "Bonecrusher Giant", TypeLine: "Creature — Giant", ManaCost: "{2}{R}", Power: "4", Toughness: "3", Colors: []string{"R"}},
			{Name: "Stomp", TypeLine: "Instant — Adventure", ManaCost: "{1}{R}", Colors: []string{"R"}},
		},
	}
	c := deck.ToGameCard(row, false)
	c.Owner, c.Controller = me.ID, me.ID
	g.WithWriteLock(func() { me.Hand.PushTop(c) })
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{
		Face: 1, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err != nil {
		t.Fatalf("cast Stomp: %v", err)
	}
	cast := me.Name + " cast Stomp"
	for _, viewer := range append(allViewers(g), SpectatorViewerID) {
		wantLogText(t, g, viewer, c.InstanceID, cast)
	}
	for i := 0; len(g.StackMeta) > 0; i++ {
		if i > 8 {
			t.Fatal("Stomp never resolved")
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	for _, viewer := range append(allViewers(g), SpectatorViewerID) {
		wantLogText(t, g, viewer, c.InstanceID, cast)
		wantLogText(t, g, viewer, c.InstanceID, "Stomp resolved")
	}
}

// flippedWerewolf is a werewolf that turned over once, controlled by ctrl
// and owned by owner, with the log read once so the cache holds its lines.
func flippedWerewolf(t *testing.T, g *game.Game, owner, ctrl *game.Player) uuid.UUID {
	t.Helper()
	id := enterDFC(t, g, owner, dfcCard(owner.ID, "Brutal Cathar", "Moonrage Brute", nil, nil))
	g.WithWriteLock(func() {
		if err := g.TransformPermanentForEffect(id); err != nil {
			t.Fatalf("TransformPermanentForEffect: %v", err)
		}
		c, _ := g.LookupCardPtrForEffect(id)
		c.Controller = ctrl.ID
	})
	for _, viewer := range append(allViewers(g), SpectatorViewerID) {
		wantLogText(t, g, viewer, id, "Brutal Cathar entered the battlefield")
	}
	return id
}

// knownOnlyTo leaves the card id known to the given players and nobody
// else, and reports the viewers who may not identify it.
func knownOnlyTo(g *game.Game, id uuid.UUID, who ...uuid.UUID) (hiddenFrom []string) {
	g.WithWriteLock(func() {
		c, _ := g.LookupCardPtrForEffect(id)
		c.KnownBy = map[uuid.UUID]bool{}
		for _, p := range who {
			c.KnownBy[p] = true
		}
	})
	for _, viewer := range tableViewers(g) {
		if !slices.ContainsFunc(who, func(p uuid.UUID) bool { return p.String() == viewer }) {
			hiddenFrom = append(hiddenFrom, viewer)
		}
	}
	return hiddenFrom
}

// The captured name follows the redaction the card has now: once the card
// is hidden from a seat, none of its old lines name it there.
func TestAKeptNameIsStillRedactedWithItsCard(t *testing.T) {
	names := []string{"Brutal Cathar", "Moonrage Brute"}

	t.Run("bounced to hand", func(t *testing.T) {
		g, me, _ := attachTable(t)
		id := flippedWerewolf(t, g, me, me)
		g.WithWriteLock(func() {
			if err := g.BounceToHandForEffect(id); err != nil {
				t.Fatalf("BounceToHandForEffect: %v", err)
			}
		})
		if !me.Hand.Contains(id) {
			t.Fatal("the werewolf is not in its owner's hand")
		}
		for _, viewer := range knownOnlyTo(g, id, me.ID) {
			wantLogUnnamed(t, g, viewer, names...)
		}
		wantLogText(t, g, me.ID.String(), id, "Brutal Cathar transformed into Moonrage Brute")
		wantLogAsAFreshFold(t, g)
	})

	t.Run("shuffled into a library", func(t *testing.T) {
		g, me, _ := attachTable(t)
		id := flippedWerewolf(t, g, me, me)
		g.WithWriteLock(func() {
			if err := g.TuckToLibraryForEffect(id, false); err != nil {
				t.Fatalf("TuckToLibraryForEffect: %v", err)
			}
			if err := g.ShuffleLibraryForEffect(me.ID); err != nil {
				t.Fatalf("ShuffleLibraryForEffect: %v", err)
			}
		})
		if !me.Library.Contains(id) {
			t.Fatal("the werewolf is not in its owner's library")
		}
		for _, viewer := range tableViewers(g) {
			wantLogUnnamed(t, g, viewer, names...)
		}
		wantLogAsAFreshFold(t, g)
	})

	t.Run("exiled face down", func(t *testing.T) {
		g, me, opp := attachTable(t)
		id := flippedWerewolf(t, g, me, me)
		g.WithWriteLock(func() {
			if err := g.ExileCardForEffect(id); err != nil {
				t.Fatalf("ExileCardForEffect: %v", err)
			}
			g.TurnExiledFaceDownForEffect([]uuid.UUID{id})
			if c, _ := g.LookupCardPtrForEffect(id); c == nil || !c.FaceDown {
				t.Fatal("the exiled werewolf is not face down")
			}
		})
		for _, viewer := range knownOnlyTo(g, id, opp.ID) {
			wantLogUnnamed(t, g, viewer, names...)
		}
		wantLogAsAFreshFold(t, g)
	})

	// The kept name is no fallback: a card the view has not got is still
	// "a card", as it was before names were kept.
	t.Run("gone from the view", func(t *testing.T) {
		g, me, _ := attachTable(t)
		id := flippedWerewolf(t, g, me, me)
		g.WithWriteLock(func() {
			if _, err := g.Battlefield.Remove(id); err != nil {
				t.Fatalf("remove: %v", err)
			}
		})
		for _, viewer := range tableViewers(g) {
			wantLogText(t, g, viewer, id, "a card entered the battlefield")
		}
		wantLogAsAFreshFold(t, g)
	})

	// A stolen permanent turned face down is hidden from its owner too: a
	// line names nobody's face-down permanent, its controller's included.
	t.Run("stolen and turned face down", func(t *testing.T) {
		g, me, opp := attachTable(t)
		c := dfcCard(me.ID, "Front Room", "Back Room", nil, nil)
		c.Layout = game.LayoutAdventure
		id := enterDFC(t, g, me, c)
		g.WithWriteLock(func() {
			g.EmitEvent(game.Event{Kind: game.EventPhaseIn, CardID: id})
			c, _ := g.LookupCardPtrForEffect(id)
			c.Controller = opp.ID
		})
		for _, viewer := range tableViewers(g) {
			wantLogText(t, g, viewer, id, "Front Room phased in")
		}
		g.WithWriteLock(func() {
			if got := g.TurnFaceDownForEffect(uuid.Nil, id); len(got) != 1 {
				t.Fatalf("turned %d permanents face down, want 1", len(got))
			}
		})
		for _, viewer := range tableViewers(g) {
			wantLogUnnamed(t, g, viewer, "Front Room", "Back Room")
		}
		wantLogAsAFreshFold(t, g)
	})
}

// A card is milled and revealed as its front face, and is still that in
// those lines after it is on the battlefield as its back face.
func TestARevealAndAMillKeepTheFrontFacesName(t *testing.T) {
	g, me, _ := attachTable(t)
	c := dfcCard(me.ID, "Brutal Cathar", "Moonrage Brute", nil, nil)
	g.WithWriteLock(func() {
		me.Library.PushTop(c)
		g.RevealTopOfLibraryForEffect(me.ID, uuid.Nil, 1, "a reveal")
		if err := g.MillNForEffect(me.ID, 1); err != nil {
			t.Fatalf("MillForEffect: %v", err)
		}
		if err := g.ReturnFromGraveyardForEffect(c.InstanceID, game.ZoneBattlefield); err != nil {
			t.Fatalf("ReturnFromGraveyardForEffect: %v", err)
		}
		if err := g.TransformPermanentForEffect(c.InstanceID); err != nil {
			t.Fatalf("TransformPermanentForEffect: %v", err)
		}
	})
	if got := fieldCardView(t, g, "", c.InstanceID).Name; got != "Moonrage Brute" {
		t.Fatalf("the werewolf is %q, want its back face", got)
	}
	for _, viewer := range append(allViewers(g), SpectatorViewerID) {
		log := ViewOfGameFor(g, viewer).Log
		if got, want := findLog(t, log, LogReveal).Text, me.Name+" revealed Brutal Cathar from their library"; got != want {
			t.Errorf("viewer %q: %q, want %q", viewer, got, want)
		}
		if got, want := findLog(t, log, LogMill).Text, me.Name+" milled Brutal Cathar"; got != want {
			t.Errorf("viewer %q: %q, want %q", viewer, got, want)
		}
	}
}

// A Clone is cast as Clone, is the creature it copied while it is on the
// battlefield, and is Clone again in the graveyard.
func TestACopysLinesKeepTheNameItHad(t *testing.T) {
	g, me, opp := attachTable(t)
	bear := battlefieldCard(t, g, "Grizzly Bears", "Creature — Bear", opp.ID)
	c := game.NewCard("Clone", me.ID)
	c.TypeLine, c.ManaCost = "Creature — Shapeshifter", "{3}{U}"
	c.OracleID = "42226b87-0746-4ebf-9fd0-108d508462af"
	g.WithWriteLock(func() { me.Hand.PushTop(c) })
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast Clone: %v", err)
	}
	for i := 0; len(g.PendingChoices) == 0; i++ {
		if i > 8 {
			t.Fatal("Clone never asked what to copy")
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if err := g.ResolveCopyTarget(g.PendingChoices[0].ID, me.ID, bear); err != nil {
		t.Fatalf("ResolveCopyTarget: %v", err)
	}
	for _, viewer := range append(allViewers(g), SpectatorViewerID) {
		if got := fieldCardView(t, g, viewer, c.InstanceID).Name; got != "Grizzly Bears" {
			t.Fatalf("viewer %q: the Clone is %q, want the copy", viewer, got)
		}
		wantLogText(t, g, viewer, c.InstanceID, me.Name+" cast Clone")
		wantLogText(t, g, viewer, c.InstanceID, "Grizzly Bears entered the battlefield")
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(c.InstanceID); err != nil {
			t.Fatalf("DestroyPermanentForEffect: %v", err)
		}
	})
	g.RunStateChecksForTest()
	for _, viewer := range append(allViewers(g), SpectatorViewerID) {
		wantLogText(t, g, viewer, c.InstanceID, me.Name+" cast Clone")
		wantLogText(t, g, viewer, c.InstanceID, "Grizzly Bears entered the battlefield")
		wantLogText(t, g, viewer, c.InstanceID, "Grizzly Bears was put into the graveyard from the battlefield")
	}
	wantLogAsAFreshFold(t, g)
}
