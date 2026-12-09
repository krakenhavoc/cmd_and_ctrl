package testst

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// the_fact_checker_test.go — S82 S11-15 (#6479, owner answer Q32 (a)):
// The Fact Checker's card-facts answer and its guess replacement.

const (
	factChecker      = "2a5d55a4-94fa-4e50-be86-b44b7e4e1d53"
	factToymakerTrap = "8e93ea21-5e3f-448e-a175-96c8438c328e"
	factPendulum     = "4f88ddfa-5478-426a-a978-dfc64c687db1"
)

func TestFactCheckerIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(factChecker)
	if !ok {
		t.Fatal("The Fact Checker is not registered")
	}
	if spec.Name != "The Fact Checker" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 || !spec.ChoosesGuessOutcome {
		t.Errorf("spec: name %q, completeness %s, caveats %v, guess outcome %v", spec.Name, spec.Completeness, spec.Caveats, spec.ChoosesGuessOutcome)
	}
}

// factCheckerTable puts The Fact Checker under seat 0 and a known card on
// top of seat 1's library, then walks to seat 1's upkeep and resolves the
// trigger up to the answer.
func factCheckerTable(t *testing.T, top game.Card) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "The Fact Checker", "Legendary Creature — Human Wizard", factChecker, 3, 3)
	top.InstanceID, top.Owner, top.Controller = uuid.New(), opp.ID, opp.ID
	g.WithWriteLock(func() { opp.Library.PushTop(top) })
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, opp, top.InstanceID
}

func factCheckerBear() game.Card {
	return game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2}
}

func factCheckerRevealed(g *game.Game, card uuid.UUID) bool {
	for _, ev := range g.Events {
		if ev.Kind == game.EventRevealCards && ev.CardID == card {
			return true
		}
	}
	return false
}

func TestFactCheckerRightAnswerDrawsNothingAndRevealsTheCard(t *testing.T) {
	g, me, opp, top := factCheckerTable(t, factCheckerBear())
	c := effectstest.PendingOfKind(g, game.PendingChoiceWord)
	if c == nil || c.WordVocabulary != game.WordVocabularyCardFacts || c.Chooser != opp.ID {
		t.Fatalf("no card-facts prompt for the upkeep player: %+v", c)
	}
	if !strings.Contains(c.Reason, "Grizzly Bears") {
		t.Errorf("the prompt does not tell the name: %q", c.Reason)
	}
	if c.GuessShown != "" {
		t.Errorf("a player without the replacement is shown %q", c.GuessShown)
	}
	named := false
	for _, ev := range g.Events {
		if ev.Kind == game.EventCardNameChosen && ev.Label == "Grizzly Bears" {
			named = true
		}
	}
	if !named {
		t.Error("the name was not told to the table")
	}
	hand := me.Hand.Size()
	// Symbols in another order, another dash and case: still right.
	effectstest.AnswerWord(t, g, opp.ID, "{G}{1} | creature - bear | 2 | 2")
	if me.Hand.Size() != hand {
		t.Errorf("a right answer drew: hand %d, was %d", me.Hand.Size(), hand)
	}
	if !factCheckerRevealed(g, top) {
		t.Error("the card was not revealed")
	}
}

func TestFactCheckerAnyWrongFactDrawsACard(t *testing.T) {
	for _, answer := range []string{
		"{2}{G} | Creature — Bear | 2 | 2",
		"{1}{G} | Creature — Wolf | 2 | 2",
		"{1}{G} | Creature — Bear | 3 | 2",
		"{1}{G} | Creature — Bear | 2 | none",
		"none | Creature — Bear | 2 | 2",
	} {
		g, me, opp, _ := factCheckerTable(t, factCheckerBear())
		hand := me.Hand.Size()
		effectstest.AnswerWord(t, g, opp.ID, answer)
		if me.Hand.Size() != hand+1 {
			t.Errorf("%q: hand %d, want %d", answer, me.Hand.Size(), hand+1)
		}
	}
}

func TestFactCheckerANoncreatureHasNoPowerOrToughness(t *testing.T) {
	land := game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"}
	g, me, opp, _ := factCheckerTable(t, land)
	hand := me.Hand.Size()
	effectstest.AnswerWord(t, g, opp.ID, "none | Basic Land — Forest | none | none")
	if me.Hand.Size() != hand {
		t.Errorf("a right answer about a land drew")
	}
	g, me, opp, _ = factCheckerTable(t, land)
	hand = me.Hand.Size()
	effectstest.AnswerWord(t, g, opp.ID, "none | Basic Land — Forest | 0 | 0")
	if me.Hand.Size() != hand+1 {
		t.Errorf("a land given a power and toughness did not draw")
	}
}

func TestFactCheckerRefusesAnAnswerThatIsNotFourFacts(t *testing.T) {
	g, _, opp, _ := factCheckerTable(t, factCheckerBear())
	c := effectstest.PendingOfKind(g, game.PendingChoiceWord)
	for _, bad := range []string{"Grizzly Bears", "{1}{G} | Creature — Bear | 2", "{Q} | Creature — Bear | 2 | 2", "{1}{G} | Creature — Bear | two | 2", "{1}{G} | Creature 9 | 2 | 2"} {
		if err := g.ResolveWordChoice(c.ID, opp.ID, bad); err == nil {
			t.Errorf("answer %q was taken", bad)
		}
	}
}

func TestFactCheckerTypeLineIsCheckedAgainstTheDatabase(t *testing.T) {
	prev := game.TypeLines
	game.TypeLines = factTypeLines{"Creature — Bear", "Legendary Creature — Human Wizard"}
	t.Cleanup(func() { game.TypeLines = prev })
	g, me, opp, _ := factCheckerTable(t, factCheckerBear())
	c := effectstest.PendingOfKind(g, game.PendingChoiceWord)
	if err := g.ResolveWordChoice(c.ID, opp.ID, "{1}{G} | Creature — Teddy | 2 | 2"); err == nil {
		t.Fatal("a type line the database does not print was taken")
	}
	rows, err := g.SearchWordOptions(c.ID, opp.ID, "bear", 0)
	if err != nil || len(rows) != 1 || rows[0] != "Creature — Bear" {
		t.Fatalf("type-line search: %v, %v", rows, err)
	}
	if _, err := g.SearchWordOptions(c.ID, me.ID, "bear", 0); err == nil {
		t.Error("another seat searched the guesser's prompt")
	}
	hand := me.Hand.Size()
	effectstest.AnswerWord(t, g, opp.ID, "{1}{G} | creature — bear | 2 | 2")
	if me.Hand.Size() != hand {
		t.Error("the database's spelling of a right answer drew")
	}
}

type factTypeLines []string

func (f factTypeLines) CanonicalTypeLine(line string) (string, bool) {
	for _, l := range f {
		if game.SameTypeLine(l, line) {
			return l, true
		}
	}
	return "", false
}

func (f factTypeLines) SearchTypeLines(q string, limit int) []string {
	var out []string
	for _, l := range f {
		if strings.Contains(strings.ToLower(l), strings.ToLower(q)) && len(out) < limit {
			out = append(out, l)
		}
	}
	return out
}

// The upkeep player who controls a Fact Checker of their own chooses the
// outcome: they are shown the facts, and nobody else sees them.
func TestFactCheckerAnswererWithTheReplacementIsShownTheFacts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "The Fact Checker", "Legendary Creature — Human Wizard", factChecker, 3, 3)
	effectstest.B12Push(g, opp.ID, "The Fact Checker", "Legendary Creature — Human Wizard", factChecker, 3, 3)
	bear := factCheckerBear()
	bear.InstanceID, bear.Owner, bear.Controller = uuid.New(), opp.ID, opp.ID
	g.WithWriteLock(func() { opp.Library.PushTop(bear) })
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PendingOfKind(g, game.PendingChoiceWord)
	if c == nil || c.Chooser != opp.ID {
		t.Fatalf("no card-facts prompt: %+v", c)
	}
	for _, want := range []string{"{1}{G}", "Creature — Bear", "power 2 and toughness 2"} {
		if !strings.Contains(c.GuessShown, want) {
			t.Errorf("shown %q, missing %q", c.GuessShown, want)
		}
	}
	factGuessShownOnlyToChooser(t, g, opp.ID, me.ID)
}

// factGuessShownOnlyToChooser checks the wire: the chooser's view carries
// guess_shown, another seat's and a spectator's do not.
func factGuessShownOnlyToChooser(t *testing.T, g *game.Game, chooser, other uuid.UUID) {
	t.Helper()
	g.ReadSnapshot(func() {
		v := protocol.ViewOfGame(g)
		shown := func(viewer string) bool {
			for _, c := range protocol.FilterViewFor(v, viewer).PendingChoices {
				if c.GuessShown != "" {
					return true
				}
			}
			return false
		}
		if !shown(chooser.String()) {
			t.Error("the chooser's view has no guess_shown")
		}
		if shown(other.String()) || shown(protocol.SpectatorViewerID) {
			t.Error("guess_shown reached another viewer")
		}
	})
}

// "Every guess prompt": a yes-or-no guess (Liar's Pendulum) shows its
// guesser the answer only while they control The Fact Checker.
func TestFactCheckerReplacementShowsAYesNoGuessTheAnswer(t *testing.T) {
	for _, withChecker := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		if withChecker {
			effectstest.B12Push(g, opp.ID, "The Fact Checker", "Legendary Creature — Human Wizard", factChecker, 3, 3)
		}
		pendulum := effectstest.B12Push(g, me.ID, "Liar's Pendulum", "Artifact", factPendulum, 0, 0)
		g.WithWriteLock(func() {
			me.Hand.Cards = nil
			me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Secret Card", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
		})
		effectstest.ApaMana(me, "C", "C")
		if err := g.ActivateCatalogAbility(me.ID, pendulum, 0, game.ActivateAbilityParams{Strict: true,
			Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.ActNameFor(t, g, me.ID, "Secret Card")
		c := effectstest.LatestConfirmFor(g, opp.ID)
		if c == nil {
			t.Fatal("no guess prompt")
		}
		if withChecker != (c.GuessShown != "") {
			t.Fatalf("checker %v: shown %q", withChecker, c.GuessShown)
		}
		if withChecker {
			if !strings.Contains(c.GuessShown, "Secret Card is in their hand") {
				t.Errorf("shown %q", c.GuessShown)
			}
			factGuessShownOnlyToChooser(t, g, opp.ID, me.ID)
		}
	}
}

// A secret round's guess (The Toymaker's Trap) shows the guesser the
// number chosen, as the guess is put, only with the replacement; a
// Fact Checker that lost its abilities shows nothing.
func TestFactCheckerReplacementShowsASecretRoundGuessTheChoice(t *testing.T) {
	for _, tc := range []struct {
		name          string
		checker, lose bool
	}{{"none", false, false}, {"checker", true, false}, {"lost abilities", true, true}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		trap := effectstest.B12Permanent(g, me.ID, "The Toymaker's Trap", "Enchantment")
		g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, trap).OracleID = factToymakerTrap })
		effectstest.B12ToMyNextUpkeep(t, g)
		// Put in after the upkeep began, so only the guess reads it.
		if tc.checker {
			fc := effectstest.B12Push(g, opp.ID, "The Fact Checker", "Legendary Creature — Human Wizard", factChecker, 3, 3)
			if tc.lose {
				effectstest.Gl6LoseAllAbilities(g, fc)
				g.RunStateChecksForTest()
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
		pick := effectstest.LatestOptionPickFor(g, me.ID)
		if pick == nil {
			t.Fatalf("%s: no choose-an-opponent prompt", tc.name)
		}
		for i, o := range pick.PickOptions {
			if o.Player == opp.ID {
				effectstest.AnswerOptionPick(t, g, me.ID, i)
			}
		}
		effectstest.VoteFor(t, g, me.ID, "4")
		guess := effectstest.LatestOptionPickFor(g, opp.ID)
		if guess == nil {
			t.Fatalf("%s: no guess prompt", tc.name)
		}
		want := tc.checker && !tc.lose
		if want != strings.Contains(guess.GuessShown, "the choice is 4") {
			t.Fatalf("%s: shown %q", tc.name, guess.GuessShown)
		}
		if want {
			factGuessShownOnlyToChooser(t, g, opp.ID, me.ID)
		}
	}
}
