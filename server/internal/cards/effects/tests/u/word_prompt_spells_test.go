package testsu

import (
	"errors"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// word_prompt_spells_test.go — S82 seam S8-35 (#6479): the "artist of your
// choice" spells, Graphic Violence, Framed!, Mana Flair and Persecute
// Artist, driven through the engine.

const (
	s835GraphicViolence = "2fc1d037-d371-4936-bc82-0b72897fa77f"
	s835Framed          = "e7ff05e7-f5ce-4bfd-9d2f-71883032752b"
	s835ManaFlair       = "e7144395-a68e-4e8b-9daa-a8eeb01f876a"
	s835PersecuteArtist = "1c17a602-84c2-4346-9acd-a7f45d992868"
)

func s835Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	effectstest.InstallArtists(t, "Rebecca Guay", "Mark Tedin", "Ron Spencer")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func TestS835ArtistSpellsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s835GraphicViolence: "Graphic Violence", s835Framed: "Framed!",
		s835ManaFlair: "Mana Flair", s835PersecuteArtist: "Persecute Artist",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func TestGraphicViolencePumpsEveryCreatureWithArtByTheChosenArtist(t *testing.T) {
	g, me, opp := s835Table(t)
	guay := effectstest.PushArtCreature(g, opp.ID, "Guay Elf", "Rebecca Guay", 1, 1)
	tedin := effectstest.PushArtCreature(g, me.ID, "Tedin Bear", "Mark Tedin", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Graphic Violence", "Instant", s835GraphicViolence, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerWord(t, g, me.ID, "Rebecca Guay")
	if p, tg := effectstest.EoeCDPT(t, g, guay); p != 3 || tg != 3 || !effectstest.P1g2HasKeyword(g, guay, "trample") {
		t.Errorf("Guay's creature: %d/%d trample=%v, want 3/3 with trample", p, tg, effectstest.P1g2HasKeyword(g, guay, "trample"))
	}
	if p, tg := effectstest.EoeCDPT(t, g, tedin); p != 2 || tg != 2 || effectstest.P1g2HasKeyword(g, tedin, "trample") {
		t.Errorf("another artist's creature changed: %d/%d", p, tg)
	}
}

func TestFramedTapsOrUntapsThePermanentsWithArtByTheArtist(t *testing.T) {
	for _, tc := range []struct {
		name  string
		index int
	}{{"tap", 0}, {"untap", 1}} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, opp := s835Table(t)
			up := effectstest.PushArtPermanent(g, opp.ID, "Guay Shrine", "Artifact", "Rebecca Guay", false)
			down := effectstest.PushArtPermanent(g, me.ID, "Guay Land", "Land", "Rebecca Guay", true)
			other := effectstest.PushArtPermanent(g, opp.ID, "Tedin Relic", "Artifact", "Mark Tedin", false)
			effectstest.CastCatalogSpell(t, g, "Framed!", "Instant", s835Framed, nil)
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.AnswerWord(t, g, me.ID, "rebecca guay")
			effectstest.AnswerOptionPick(t, g, me.ID, tc.index)
			tapAll := tc.index == 0
			if got := effectstest.IsTapped(g, up); got != tapAll {
				t.Errorf("the untapped one: tapped=%v", got)
			}
			if got := effectstest.IsTapped(g, down); got != tapAll {
				t.Errorf("the tapped one: tapped=%v", got)
			}
			if effectstest.IsTapped(g, other) {
				t.Error("another artist's permanent was tapped")
			}
		})
	}
}

func TestManaFlairAddsRedForEachNonlandPermanentWithArt(t *testing.T) {
	g, me, opp := s835Table(t)
	effectstest.PushArtPermanent(g, opp.ID, "Guay Shrine", "Artifact", "Rebecca Guay", false)
	effectstest.PushArtCreature(g, me.ID, "Guay Elf", "Ron Spencer & Rebecca Guay", 1, 1)
	effectstest.PushArtPermanent(g, me.ID, "Guay Land", "Land", "Rebecca Guay", false)
	effectstest.PushArtCreature(g, me.ID, "Tedin Bear", "Mark Tedin", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Mana Flair", "Instant", s835ManaFlair, nil)
	effectstest.PassPriorityAroundTable(t, g)
	before := effectstest.PoolCount(me, "R")
	effectstest.AnswerWord(t, g, me.ID, "Rebecca Guay")
	if got := effectstest.PoolCount(me, "R") - before; got != 2 {
		t.Errorf("added %d {R}, want 2 (the land is not counted)", got)
	}
}

func TestPersecuteArtistDiscardsNonlandCardsWithArtAndRefusesRebeccaGuay(t *testing.T) {
	g, me, opp := s835Table(t)
	tedinSpell := effectstest.PushArtHandCard(g, opp, "Tedin Bolt", "Instant", "Mark Tedin")
	tedinLand := effectstest.PushArtHandCard(g, opp, "Tedin Land", "Land", "Mark Tedin")
	guay := effectstest.PushArtHandCard(g, opp, "Guay Elf", "Creature — Elf", "Rebecca Guay")
	effectstest.CastCatalogSpell(t, g, "Persecute Artist", "Sorcery", s835PersecuteArtist, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PendingOfKind(g, game.PendingChoiceWord)
	if c == nil {
		t.Fatal("no artist prompt")
	}
	if err := g.ResolveWordChoice(c.ID, me.ID, "Rebecca Guay"); !errors.Is(err, game.ErrInvalidParam) {
		t.Fatalf("Rebecca Guay was accepted: %v", err)
	}
	effectstest.AnswerWord(t, g, me.ID, "Mark Tedin")
	inHand := func(id [16]byte) bool {
		for _, h := range opp.Hand.Cards {
			if h.InstanceID == id {
				return true
			}
		}
		return false
	}
	if inHand(tedinSpell) {
		t.Error("the nonland card with art by the artist was not discarded")
	}
	if !inHand(tedinLand) || !inHand(guay) {
		t.Error("a land, or a card by another artist, was discarded")
	}
}
