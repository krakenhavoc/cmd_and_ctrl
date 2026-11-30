package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The face-up Conspiracy cards that note or remove a card as their
// drafter drafts it (CR 905.2c, #6102). Their draft half is
// internal/draft; here, the game half reads the notes.

const (
	cdNobleBanneretOracle     = "96d88811-d0d8-4c64-b7f2-8304d81c8cfa"
	cdPalianoVanguardOracle   = "6dd3be81-b6dc-42ee-9e0a-2e39e3f4e793"
	cdSmugglerCaptainOracle   = "dc90b4aa-ba5e-4188-939d-b3920bd9ab0d"
	cdCogworkGrinderOracle    = "f10898a5-87ec-4a30-a383-9f9bcba3e4d0"
	cdAnimusOfPredationOracle = "70ff487d-96b3-4322-9975-59bf3c6b517f"
)

func TestConspiracyDraftPickCardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		cdNobleBanneretOracle:     "Noble Banneret",
		cdPalianoVanguardOracle:   "Paliano Vanguard",
		cdSmugglerCaptainOracle:   "Smuggler Captain",
		cdCogworkGrinderOracle:    "Cogwork Grinder",
		cdAnimusOfPredationOracle: "Animus of Predation",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func notes(g *game.Game, player uuid.UUID, ns ...game.DraftNote) {
	g.SetDraftRecordForTest(player, &game.DraftRecord{Notes: ns})
}

// Noble Banneret: while you control a creature with a noted name, it and
// those creatures get +1/+1 and have lifelink. An opponent's creature of
// that name, and a creature of another name, get nothing.
func TestNobleBanneretPumpsItselfAndTheNotedCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, foe := g.Seats[0], g.Seats[1]
	notes(g, me.ID, game.DraftNote{Card: "Noble Banneret", Kind: game.DraftNoteName, Name: "Grizzly Bears"})
	banneret := effectstest.B12Push(g, me.ID, "Noble Banneret", "Creature — Human Knight", cdNobleBanneretOracle, 3, 3)
	other := effectstest.PushVanillaCreature(g, me.ID, "Hill Giant", 3, 3)
	theirs := effectstest.PushVanillaCreature(g, foe.ID, "Grizzly Bears", 2, 2)
	bears := effectstest.PushVanillaCreature(g, me.ID, "Grizzly Bears", 2, 2)
	for id, want := range map[uuid.UUID][2]int{banneret: {4, 4}, bears: {3, 3}, other: {3, 3}, theirs: {2, 2}} {
		if p, tt := effectstest.PtOf(t, g, id); p != want[0] || tt != want[1] {
			t.Errorf("%v is %d/%d, want %d/%d", id, p, tt, want[0], want[1])
		}
	}
	if !effectstest.HasEffectiveKeyword(t, g, banneret, "lifelink") || !effectstest.HasEffectiveKeyword(t, g, bears, "lifelink") {
		t.Error("the Banneret or the noted creature has no lifelink")
	}
	if effectstest.HasEffectiveKeyword(t, g, other, "lifelink") || effectstest.HasEffectiveKeyword(t, g, theirs, "lifelink") {
		t.Error("a creature not named gets lifelink")
	}
}

// Only a creature its controller controls counts: with the noted name on
// an opponent's creature alone, nothing is pumped.
func TestNobleBanneretNeedsANotedCreatureOfYourOwn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, foe := g.Seats[0], g.Seats[1]
	notes(g, me.ID, game.DraftNote{Card: "Noble Banneret", Kind: game.DraftNoteName, Name: "Grizzly Bears"})
	banneret := effectstest.B12Push(g, me.ID, "Noble Banneret", "Creature — Human Knight", cdNobleBanneretOracle, 3, 3)
	effectstest.PushVanillaCreature(g, foe.ID, "Grizzly Bears", 2, 2)
	if p, tt := effectstest.PtOf(t, g, banneret); p != 3 || tt != 3 {
		t.Fatalf("the Banneret is %d/%d, want 3/3", p, tt)
	}
}

// Outside a draft no name was noted: the Banneret is a vanilla 3/3.
func TestNobleBanneretOutsideADraftDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	banneret := effectstest.B12Push(g, me.ID, "Noble Banneret", "Creature — Human Knight", cdNobleBanneretOracle, 3, 3)
	effectstest.PushVanillaCreature(g, me.ID, "Grizzly Bears", 2, 2)
	if p, tt := effectstest.PtOf(t, g, banneret); p != 3 || tt != 3 || effectstest.HasEffectiveKeyword(t, g, banneret, "lifelink") {
		t.Fatalf("the Banneret is %d/%d, want a vanilla 3/3", p, tt)
	}
}

// Paliano Vanguard: other creatures you control of a noted type get +1/+1.
func TestPalianoVanguardPumpsOtherCreaturesOfANotedType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, foe := g.Seats[0], g.Seats[1]
	notes(g, me.ID, game.DraftNote{Card: "Paliano Vanguard", Kind: game.DraftNoteTypes, Values: []string{"Elf", "Warrior"}})
	vanguard := effectstest.B12Push(g, me.ID, "Paliano Vanguard", "Creature — Human Soldier", cdPalianoVanguardOracle, 2, 2)
	elf := effectstest.B12Creature(g, me.ID, "Elf", "Creature — Elf Druid", 1, 1)
	warrior := effectstest.B12Creature(g, me.ID, "Warrior", "Creature — Human Warrior", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirElf := effectstest.B12Creature(g, foe.ID, "Their Elf", "Creature — Elf", 1, 1)
	for id, want := range map[uuid.UUID]int{vanguard: 2, elf: 2, warrior: 3, bear: 2, theirElf: 1} {
		if p, _ := effectstest.PtOf(t, g, id); p != want {
			t.Errorf("%v has power %d, want %d", id, p, want)
		}
	}
}

// Smuggler Captain finds a card with a noted name, and only such a card.
func TestSmugglerCaptainSearchesForANotedName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	notes(g, me.ID, game.DraftNote{Card: "Smuggler Captain", Kind: game.DraftNoteName, Name: "Lore Seeker"})
	effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Cogwork Spy", TypeLine: "Artifact Creature — Bird Construct"},
		game.Card{Name: "Lore Seeker", TypeLine: "Artifact Creature — Construct"},
	)
	effectstest.CastHoldCreature(t, g, "Smuggler Captain", "Creature — Human Pirate", cdSmugglerCaptainOracle, 2, 2)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no search after agreeing")
	}
	if effectstest.SearchOptionNamed(g, c, "Cogwork Spy") != uuid.Nil {
		t.Error("a card with a name not noted was offered")
	}
	effectstest.AnswerSearchNamed(t, g, me.ID, "Lore Seeker")
	found := false
	for _, card := range me.Hand.Cards {
		found = found || card.Name == "Lore Seeker"
	}
	if !found {
		t.Error("Lore Seeker is not in hand")
	}
}

// Cogwork Grinder enters with a counter for each card removed with it.
func TestCogworkGrinderEntersWithACounterPerRemovedCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	removed := game.DraftNote{Card: "Cogwork Grinder", Kind: game.DraftNoteRemoved, FaceDown: true}
	notes(g, me.ID, removed, removed, removed,
		game.DraftNote{Card: "Animus of Predation", Kind: game.DraftNoteRemoved, Name: "Bear", TypeLine: "Creature — Bear"})
	grinder := effectstest.CastHoldCreature(t, g, "Cogwork Grinder", "Artifact Creature — Construct", cdCogworkGrinderOracle, 0, 0)
	if got := effectstest.CounterCount(g, grinder, game.CounterPlusOne); got != 3 {
		t.Fatalf("%d +1/+1 counters, want 3", got)
	}
}

// Animus of Predation has the keywords of the creature cards removed
// with it, and not those of a noncreature card.
func TestAnimusOfPredationHasTheRemovedCreaturesKeywords(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	notes(g, me.ID,
		game.DraftNote{Card: "Animus of Predation", Kind: game.DraftNoteRemoved, Name: "Hawk", TypeLine: "Creature — Bird", Values: []string{"flying", "vigilance"}},
		game.DraftNote{Card: "Animus of Predation", Kind: game.DraftNoteRemoved, Name: "Sword", TypeLine: "Artifact — Equipment", Values: []string{"deathtouch"}},
		game.DraftNote{Card: "Cogwork Grinder", Kind: game.DraftNoteRemoved, Name: "Snake", TypeLine: "Creature — Snake", Values: []string{"haste"}},
	)
	animus := effectstest.B12Push(g, me.ID, "Animus of Predation", "Creature — Avatar", cdAnimusOfPredationOracle, 4, 4)
	for kw, want := range map[string]bool{"flying": true, "vigilance": true, "deathtouch": false, "haste": false, "reach": false} {
		if got := effectstest.HasEffectiveKeyword(t, g, animus, kw); got != want {
			t.Errorf("%s: %v, want %v", kw, got, want)
		}
	}
}
