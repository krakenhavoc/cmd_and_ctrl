package testsu

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// word_prompt_permanents_test.go — S82 seam S8-35 (#6479): the permanents
// that choose an artist or a word as they enter — Ineffable Blessing (the
// artist version), Zombie Fanboy, Nocturno of Myra's Marvels and Meddling
// Kids — driven through the engine.

const (
	s835IneffableBlessing = "203ba042-f65b-4052-96b4-f11167693828"
	s835ZombieFanboy      = "3c813e0b-2454-4096-b314-6fc6ffd3eddc"
	s835Nocturno          = "1f5f14de-eb42-42c0-a670-977bafccd7a9"
	s835MeddlingKids      = "39701169-d61e-4bc8-be4b-72f905080859"
)

func TestS835WordPermanentsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s835IneffableBlessing: "Ineffable Blessing", s835ZombieFanboy: "Zombie Fanboy",
		s835Nocturno: "Nocturno of Myra's Marvels", s835MeddlingKids: "Meddling Kids",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

// s835Enter casts the catalog permanent and answers its as-enters prompt.
func s835Enter(t *testing.T, g *game.Game, me *game.Player, name, typeLine, oracle, answer string) uuid.UUID {
	t.Helper()
	id := effectstest.CastCatalogSpell(t, g, name, typeLine, oracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerWord(t, g, me.ID, answer)
	return id
}

func TestIneffableBlessingDrawsForYourCreaturesWithArtByTheArtist(t *testing.T) {
	g, me, _ := s835Table(t)
	s835Enter(t, g, me, "Ineffable Blessing", "Enchantment", s835IneffableBlessing, "Mark Tedin")
	for _, tc := range []struct {
		artist, typeLine string
		draws            int
	}{
		{"Mark Tedin", "Creature — Bear", 1},
		{"Ron Spencer & Mark Tedin", "Creature — Elf", 1},
		{"Rebecca Guay", "Creature — Bear", 0},
		{"Mark Tedin", "Artifact", 0},
	} {
		before := effectstest.HandSize(me)
		effectstest.CastFromHand(t, g, game.Card{Name: "Test", TypeLine: tc.typeLine, Power: 1, Toughness: 1,
			Printed: &game.PrintedFacts{Artist: tc.artist}}, game.CastSpellParams{})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.HandSize(me) - before; got != tc.draws {
			t.Errorf("%s %s: drew %d, want %d", tc.artist, tc.typeLine, got, tc.draws)
		}
	}
}

func TestZombieFanboyGrowsWhenAPermanentWithArtGoesToAGraveyard(t *testing.T) {
	g, me, opp := s835Table(t)
	fanboy := s835Enter(t, g, me, "Zombie Fanboy", "Creature — Zombie Gamer", s835ZombieFanboy, "rebecca guay")
	guay := effectstest.PushArtPermanent(g, opp.ID, "Guay Shrine", "Artifact", "Rebecca Guay", false)
	tedin := effectstest.PushArtPermanent(g, opp.ID, "Tedin Relic", "Artifact", "Mark Tedin", false)
	effectstest.Destroy(t, g, tedin)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PlusOneCounters(g, fanboy); got != 0 {
		t.Fatalf("another artist's permanent grew it: %d counters", got)
	}
	effectstest.Destroy(t, g, guay)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PlusOneCounters(g, fanboy); got != 2 {
		t.Errorf("%d +1/+1 counters, want 2", got)
	}
}

func TestNocturnoDrawsAndDrainsForSpellsWithTheChosenWord(t *testing.T) {
	effectstest.InstallRulesTexts(t, map[string]string{
		"s835-flier": "Flying\nWhen this creature enters, scry 1.",
		"s835-fly":   "Target creature can't fly this turn.",
	})
	g, me, _ := s835Table(t)
	effectstest.CastCatalogSpell(t, g, "Nocturno of Myra's Marvels", "Legendary Creature — Vampire Performer", s835Nocturno, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PendingOfKind(g, game.PendingChoiceWord)
	if c == nil || c.WordMin != 5 {
		t.Fatalf("prompt = %+v, want a word of five or more letters", c)
	}
	if err := g.ResolveWordChoice(c.ID, me.ID, "scry"); !errors.Is(err, game.ErrInvalidParam) {
		t.Fatalf("a four-letter word was accepted: %v", err)
	}
	effectstest.AnswerWord(t, g, me.ID, "FLYING")

	cast := func(oracle string) (drew, lost int) {
		hand, life := effectstest.HandSize(me), effectstest.LifeOf(g, me.ID)
		effectstest.CastFromHand(t, g, game.Card{Name: "Test Spell", TypeLine: "Sorcery", OracleID: oracle}, game.CastSpellParams{})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		// The cast card is put into the hand and cast, so the hand's size
		// moves only by what was drawn.
		return effectstest.HandSize(me) - hand, life - effectstest.LifeOf(g, me.ID)
	}
	if drew, lost := cast("s835-flier"); drew != 1 || lost != 2 {
		t.Errorf("a spell with the word: drew %d, lost %d; want 1 and 2", drew, lost)
	}
	if drew, lost := cast("s835-fly"); drew != 0 || lost != 0 {
		t.Errorf("a spell with only part of the word: drew %d, lost %d", drew, lost)
	}
}

func TestMeddlingKidsStopsSpellsWithTheChosenWord(t *testing.T) {
	effectstest.InstallRulesTexts(t, map[string]string{
		"s835-draw": "Draw a card.",
		"s835-life": "You gain 3 life. (Draws nothing.)",
		"s835-gain": "You gain 3 life.",
	})
	g, me, _ := s835Table(t)
	s835Enter(t, g, me, "Meddling Kids", "Creature — Human Child", s835MeddlingKids, "Draw")
	try := func(oracle string) error {
		_, err := effectstest.CastFromHandErr(g, me, "Test Spell", "Instant", "", oracle, game.CastSpellParams{})
		return err
	}
	if err := try("s835-draw"); err == nil {
		t.Error("a spell with the chosen word was cast")
	}
	if err := try("s835-life"); err != nil {
		t.Errorf("a spell with \"Draws\", not \"draw\", was refused: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := try("s835-gain"); err != nil {
		t.Errorf("a spell without the word was refused: %v", err)
	}
}
