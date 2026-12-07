package testsg

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// hidden_picks_cards_test.go — S8-21 (#6479): the cards built on the
// secret choice round and the hidden-pick helpers. Every answer is made
// through the engine's own prompts.

const (
	hiddenCulprit = "9b7d76c6-82a1-4c4a-96ed-ee47f0859c10"
	hiddenSixy    = "b40202ff-8c51-4ca5-a641-61bc5c21ba79"
	hiddenPLA     = "13e13155-93b1-49ee-9f18-4dd0d2b3dd06"
	hiddenWarlock = "5c15e4dd-6529-43aa-a58c-31ea8dd83ae9"
	hiddenTrivia  = "e33aaabf-5720-4326-bafd-1220c37c51cf"
)

func TestHiddenPickCardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		hiddenCulprit: "Identify the Culprit",
		hiddenSixy:    "Six-y Beast",
		hiddenPLA:     "Power Level Analyzer",
		hiddenWarlock: "The River Warlock",
		hiddenTrivia:  "The Trivia Mastermind",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// --- Identify the Culprit ---------------------------------------------

func culpritBoard(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a := effectstest.B12Creature(g, opp.ID, "Suspect Alpha", "Creature — Human", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "Suspect Beta", "Creature — Human", 2, 2)
	effectstest.B12Creature(g, me.ID, "My Witness", "Creature — Human", 1, 1)
	spell := effectstest.B12PlayFromHand(t, g, "Identify the Culprit", "Sorcery", hiddenCulprit, game.CastSpellParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	})
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, opp, a, b, spell
}

func TestIdentifyTheCulpritWrongGuessExilesTheChosenCreature(t *testing.T) {
	g, me, opp, a, b, spell := culpritBoard(t)
	pick := effectstest.BallotFor(g, me.ID)
	if pick == nil {
		t.Fatalf("no secret pick for the caster: %+v", g.PendingChoices)
	}
	if len(pick.PickOptions) != 2 {
		t.Fatalf("offered %d creatures, want only the opponent's two", len(pick.PickOptions))
	}
	effectstest.VoteFor(t, g, me.ID, "Suspect Beta")
	effectstest.VoteFor(t, g, opp.ID, "Suspect Alpha")
	effectstest.PassPriorityAroundTable(t, g)
	if z := g.FindCardZoneForEffect(b); z == nil || z.Kind != game.ZoneExile {
		t.Errorf("the chosen creature was not exiled: %+v", z)
	}
	if z := g.FindCardZoneForEffect(a); z == nil || z.Kind != game.ZoneBattlefield {
		t.Errorf("the guessed creature moved: %+v", z)
	}
	if z := g.FindCardZoneForEffect(spell); z == nil || z.Kind != game.ZoneGraveyard {
		t.Errorf("the spell went to %+v, want the graveyard", z)
	}
}

func TestIdentifyTheCulpritRightGuessReturnsItAndBansItThisTurn(t *testing.T) {
	g, me, opp, a, b, spell := culpritBoard(t)
	effectstest.VoteFor(t, g, me.ID, "Suspect Alpha")
	effectstest.VoteFor(t, g, opp.ID, "Suspect Alpha")
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneBattlefield {
			t.Errorf("a creature left the battlefield on a right guess: %+v", z)
		}
	}
	if !me.Hand.Contains(spell) {
		t.Fatalf("a right guess did not return the spell to its owner's hand")
	}
	err := g.CastSpell(me.ID, spell, game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
	if !errors.Is(err, game.ErrCantCast) {
		t.Fatalf("recasting it this turn: got %v, want a cast refusal", err)
	}
	// The ban ends with the turn.
	effectstest.AdvanceToNextSeatsTurn(t, g)
	var gate error
	g.ReadSnapshot(func() {
		c, _ := g.LookupCardForEffect(spell)
		gate = g.CastGateLocked(me.ID, c, game.ZoneHand, game.CastSpellParams{})
	})
	if gate != nil {
		t.Errorf("the ban outlived the turn: %v", gate)
	}
}

func TestIdentifyTheCulpritWithNoCreatureDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	spell := effectstest.B12PlayFromHand(t, g, "Identify the Culprit", "Sorcery", hiddenCulprit, game.CastSpellParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BallotFor(g, me.ID) != nil {
		t.Fatal("a pick was asked with no creature to choose")
	}
	if z := g.FindCardZoneForEffect(spell); z == nil || z.Kind != game.ZoneGraveyard {
		t.Errorf("the spell went to %+v, want the graveyard", z)
	}
}

// --- Six-y Beast and Power Level Analyzer ------------------------------

func castZeroZero(t *testing.T, g *game.Game, name, typeLine, oracle string) uuid.UUID {
	t.Helper()
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, OracleID: oracle, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func plusOnes(g *game.Game, id uuid.UUID) int {
	n := 0
	g.ReadSnapshot(func() {
		if c, ok := g.LookupCardForEffect(id); ok {
			n = c.Counters[game.CounterPlusOne]
		}
	})
	return n
}

func onBF(g *game.Game, id uuid.UUID) bool {
	z := g.FindCardZoneForEffect(id)
	return z != nil && z.Kind == game.ZoneBattlefield
}

func TestSixyBeastWrongGuessKeepsItWithTheSecretCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := g.Seats[0], g.Seats[1], g.Seats[2]
	beast := castZeroZero(t, g, "Six-y Beast", "Creature — Beast", hiddenSixy)
	if !onBF(g, beast) {
		t.Fatalf("the Beast died before its counters were chosen: %+v", g.FindCardZoneForEffect(beast))
	}
	effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
	pa := effectstest.AnswerNumber(t, g, me.ID, 5)
	if pa.Min != 0 || pa.Max != 6 {
		t.Errorf("the secret number runs %d..%d, want 0..6", pa.Min, pa.Max)
	}
	if !onBF(g, beast) {
		t.Fatal("the Beast died while the guess was open")
	}
	if plusOnes(g, beast) != 0 {
		t.Error("the counters were put before the guess")
	}
	if effectstest.PayAmountPrompt(g, other.ID) != nil {
		t.Error("an opponent who was not chosen is asked to guess")
	}
	effectstest.AnswerNumber(t, g, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if !onBF(g, beast) || plusOnes(g, beast) != 5 {
		t.Fatalf("after a wrong guess: on battlefield %v with %d counters, want 5", onBF(g, beast), plusOnes(g, beast))
	}
}

func TestSixyBeastRightGuessSacrificesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	beast := castZeroZero(t, g, "Six-y Beast", "Creature — Beast", hiddenSixy)
	effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
	effectstest.AnswerNumber(t, g, me.ID, 4)
	effectstest.AnswerNumber(t, g, opp.ID, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if onBF(g, beast) {
		t.Fatal("a right guess did not sacrifice the Beast")
	}
	if z := g.FindCardZoneForEffect(beast); z == nil || z.Kind != game.ZoneGraveyard {
		t.Errorf("the Beast is in %+v, want the graveyard", z)
	}
}

func TestPowerLevelAnalyzerGetsTheDistanceOrSevenOnAMatch(t *testing.T) {
	for _, tc := range []struct{ mine, theirs, want int }{{2, 9, 7}, {8, 5, 3}, {4, 4, 7}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		pla := castZeroZero(t, g, "Power Level Analyzer", "Artifact Creature — Construct", hiddenPLA)
		effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
		pa := effectstest.AnswerNumber(t, g, me.ID, tc.mine)
		if pa.Min != 1 || pa.Max != 10 {
			t.Errorf("the number runs %d..%d, want 1..10", pa.Min, pa.Max)
		}
		effectstest.AnswerNumber(t, g, opp.ID, tc.theirs)
		effectstest.PassPriorityAroundTable(t, g)
		if got := plusOnes(g, pla); !onBF(g, pla) || got != tc.want {
			t.Errorf("%d and %d: on battlefield %v with %d counters, want %d", tc.mine, tc.theirs, onBF(g, pla), got, tc.want)
		}
	}
}

func TestPowerLevelAnalyzerCannotChooseAHexproofOpponent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		for _, p := range g.Seats[2:] {
			p.Statics = append(p.Statics, game.PlayerStatic{Keyword: game.KeywordHexproof, Label: "test hexproof"})
		}
	})
	pla := castZeroZero(t, g, "Power Level Analyzer", "Artifact Creature — Construct", hiddenPLA)
	// Only the one targetable opponent is offered.
	c := effectstest.LatestOptionPickFor(g, me.ID)
	if c == nil || len(c.PickOptions) != 1 || c.PickOptions[0].Player != opp.ID {
		t.Fatalf("the opponents offered are not just the targetable one: %+v", c)
	}
	effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
	effectstest.AnswerNumber(t, g, me.ID, 1)
	effectstest.AnswerNumber(t, g, opp.ID, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if got := plusOnes(g, pla); got != 2 {
		t.Errorf("counters %d, want 2", got)
	}
}

// --- The River Warlock -------------------------------------------------

func warlockBoard(t *testing.T, mineCost, theirsCost string) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	warlock := effectstest.B12Push(g, me.ID, "The River Warlock", "Legendary Creature — Human Warlock", hiddenWarlock, 1, 1)
	for _, p := range []*game.Player{me, opp} {
		for p.Hand.Size() > 0 {
			_, _ = p.Hand.PopTop()
		}
		p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Drawn Land", TypeLine: "Basic Land — Forest", Owner: p.ID, Controller: p.ID})
	}
	mine := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: mine, Name: "My Discard", TypeLine: "Sorcery", ManaCost: mineCost, Owner: me.ID, Controller: me.ID})
	theirs := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: theirs, Name: "Their Discard", TypeLine: "Sorcery", ManaCost: theirsCost, Owner: opp.ID, Controller: opp.ID})
	keep := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: keep, Name: "Their Spell", TypeLine: "Instant", ManaCost: "{U}", Owner: opp.ID, Controller: opp.ID})
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if !effectstest.HasEffectiveKeyword(t, g, warlock, "flying") || !effectstest.HasEffectiveKeyword(t, g, warlock, "indestructible") ||
		!effectstest.HasEffectiveKeyword(t, g, warlock, "lifelink") {
		t.Fatal("during your turn it does not have flying, lifelink and indestructible")
	}
	if err := g.DeclareAttacker(warlock, opp.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID, mine)
	effectstest.AnswerDiscard(t, g, opp.ID, theirs)
	return g, me, opp, warlock, mine, theirs, keep
}

func TestTheRiverWarlockHigherDiscardExilesACardUntilItLeaves(t *testing.T) {
	g, me, opp, warlock, mine, theirs, keep := warlockBoard(t, "{3}{B}", "{1}{G}")
	for _, id := range []uuid.UUID{mine, theirs} {
		if effectstest.ZoneOfCard(g, id) != game.ZoneGraveyard {
			t.Fatalf("a discard is in %v, want the graveyard", effectstest.ZoneOfCard(g, id))
		}
	}
	pick := effectstest.OpenVariant(t, g)
	if pick.Chooser != me.ID {
		t.Fatalf("the pick is asked of %v", pick.Chooser)
	}
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{keep}); err != nil {
		t.Fatalf("resolve the pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ZoneOfCard(g, keep) != game.ZoneExile {
		t.Fatalf("the card is in %v, want exile", effectstest.ZoneOfCard(g, keep))
	}
	g.WithWriteLock(func() { _ = g.ExileCardForEffect(warlock) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Hand.Contains(keep) {
		t.Errorf("the card did not return when the Warlock left (it is in %v)", effectstest.ZoneOfCard(g, keep))
	}
}

func TestTheRiverWarlockEqualDiscardCounts(t *testing.T) {
	g, _, _, _, _, _, _ := warlockBoard(t, "{2}", "{1}{G}")
	if effectstest.OpenVariant(t, g) == nil {
		t.Fatal("an equal mana value did not look at the hand")
	}
}

func TestTheRiverWarlockLowerDiscardDoesNothing(t *testing.T) {
	g, _, _, _, _, _, keep := warlockBoard(t, "{G}", "{3}{G}")
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceRevealedHandPick {
			t.Fatalf("a lower discard asked %+v", c)
		}
	}
	if effectstest.ZoneOfCard(g, keep) != game.ZoneHand {
		t.Errorf("the card left the hand")
	}
}

// --- The Trivia Mastermind ---------------------------------------------

// triviaBoard puts three known cards on top of the controller's library
// (a 3/2 creature costing {2}{G} on top) and activates the Mastermind,
// then picks that creature and names `opp` as the guesser.
func triviaBoard(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mm := effectstest.B12Push(g, me.ID, "The Trivia Mastermind", "Legendary Creature — Human Gamer", hiddenTrivia, 1, 4)
	var looked []uuid.UUID
	for _, c := range []game.Card{
		{Name: "Bottom Land", TypeLine: "Basic Land — Forest"},
		{Name: "Middle Spell", TypeLine: "Instant", ManaCost: "{U}"},
		{Name: "Top Bear", TypeLine: "Creature — Bear", ManaCost: "{2}{G}", Power: 3, Toughness: 2},
	} {
		c.InstanceID, c.Owner, c.Controller = uuid.New(), me.ID, me.ID
		me.Library.PushTop(c)
		looked = append([]uuid.UUID{c.InstanceID}, looked...)
	}
	effectstest.AddPool(t, g, me.ID, "{C}")
	effectstest.ApaActivate(t, g, me, mm, 0, game.ActivateAbilityParams{})
	pick := effectstest.LatestChooseCards(g, me.ID)
	if pick == nil {
		t.Fatalf("no pick among the top three: %+v", g.PendingChoices)
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{looked[0]}); err != nil {
		t.Fatal(err)
	}
	named := false
	for _, ev := range g.Events {
		if ev.Kind == game.EventCardNameChosen && ev.Label == "Top Bear" {
			named = true
		}
	}
	if !named {
		t.Error("the chosen card's name was not said")
	}
	effectstest.AnswerChoosePlayer(t, g, me.ID, opp)
	return g, me, opp, mm, looked
}

func triviaFinish(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	effectstest.PassPriorityAroundTable(t, g)
	if order := effectstest.PutInLibraryChoiceFor(g, me.ID); order != nil {
		if err := g.ResolvePutInLibrary(order.ID, me.ID, order.ScryCards, nil); err != nil {
			t.Fatalf("ResolvePutInLibrary: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestTheTriviaMastermindWrongGuessPutsTheCardIntoYourHand(t *testing.T) {
	g, me, opp, _, looked := triviaBoard(t)
	pickLabel(t, g, me.ID, "power")
	effectstest.AnswerNumber(t, g, opp.ID, 2)
	triviaFinish(t, g, me)
	if !me.Hand.Contains(looked[0]) {
		t.Fatalf("a wrong guess of 2 for power 3 did not put the card into the hand (zone %v)", effectstest.ZoneOfCard(g, looked[0]))
	}
	bottom := effectstest.LibraryBottomIDs(me, 2)
	for _, id := range looked[1:] {
		if bottom[0] != id && bottom[1] != id {
			t.Errorf("a looked-at card is not on the bottom: %v", bottom)
		}
	}
}

func TestTheTriviaMastermindRightGuessSendsItToTheBottom(t *testing.T) {
	g, me, opp, _, looked := triviaBoard(t)
	pickLabel(t, g, me.ID, "mana value")
	effectstest.AnswerNumber(t, g, opp.ID, 3)
	triviaFinish(t, g, me)
	if me.Hand.Contains(looked[0]) {
		t.Fatal("a right guess put the card into the hand")
	}
	bottom := effectstest.LibraryBottomIDs(me, 3)
	for _, id := range looked {
		found := false
		for _, b := range bottom {
			found = found || b == id
		}
		if !found {
			t.Errorf("%v is not among the bottom three %v", id, bottom)
		}
	}
}

func pickLabel(t *testing.T, g *game.Game, chooser uuid.UUID, label string) {
	t.Helper()
	c := effectstest.LatestOptionPickFor(g, chooser)
	if c == nil {
		t.Fatalf("no option pick for %s: %+v", chooser, g.PendingChoices)
	}
	for i, o := range c.PickOptions {
		if o.Label == label {
			if err := g.ResolveOptionPick(c.ID, chooser, i); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatalf("%q is not offered: %+v", label, c.PickOptions)
}
