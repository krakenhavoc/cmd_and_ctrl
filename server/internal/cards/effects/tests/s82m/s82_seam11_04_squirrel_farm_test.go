package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_04_squirrel_farm_test.go — Squirrel Farm (S82 gap11 k015,
// #6479, owner answer Q32 (a)), built on seam S11-04: the revealed card is
// a text-only card, and the opponent guesses its artist from the artist
// prompt.

const k015SquirrelFarm = "8673cc01-7d5d-41ee-aede-f21efc74216c"

func k015Farm(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Squirrel Farm", TypeLine: "Enchantment",
		OracleID: k015SquirrelFarm, Owner: owner, Controller: owner,
	})
}

func k015Activate(t *testing.T, g *game.Game, who *game.Player, farm, target uuid.UUID) error {
	t.Helper()
	effectstest.FloatMana(t, g, who, "{G}{G}")
	return g.ActivateCatalogAbility(who.ID, farm, 0, game.ActivateAbilityParams{
		Strict:  true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: target}},
	})
}

func k015Squirrels(g *game.Game, controller uuid.UUID) int {
	return effectstest.TokensNamedControlledBy(g, "Squirrel", controller)
}

func TestSquirrelFarmIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(k015SquirrelFarm)
	if !ok {
		t.Fatal("Squirrel Farm is not registered")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) > 0 {
		t.Errorf("completeness %v, caveats %q", spec.Completeness, spec.Caveats)
	}
}

// k015Guess activates the Farm, reveals `reveal` from the controller's hand
// and has the opponent guess `guess`. It returns the open guess prompt as it
// stood before the answer.
func k015Guess(t *testing.T, g *game.Game, me, opp *game.Player, farm, reveal uuid.UUID, guess string) game.PendingChoice {
	t.Helper()
	if err := k015Activate(t, g, me, farm, opp.ID); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, reveal)
	c := effectstest.PendingOfKind(g, game.PendingChoiceWord)
	if c == nil {
		t.Fatal("no guess prompt after the reveal")
	}
	asked := *c
	effectstest.AnswerWord(t, g, opp.ID, guess)
	return asked
}

func TestSquirrelFarmWrongGuessMakesASquirrel(t *testing.T) {
	effectstest.InstallArtists(t, "Ron Spencer", "Rebecca Guay", "Mark Tedin")
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	farm := k015Farm(g, me.ID)
	elf := effectstest.PushArtHandCard(g, me, "Llanowar Elves", "Creature — Elf Druid", "Anson Maddocks")
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == elf {
				me.Hand.Cards[i].ManaCost = "{G}"
				me.Hand.Cards[i].Power, me.Hand.Cards[i].Toughness = 1, 1
			}
		}
	})
	before := k015Squirrels(g, me.ID)

	asked := k015Guess(t, g, me, opp, farm, elf, "Rebecca Guay")
	// The opponent is asked, over the closed artist vocabulary, about the
	// revealed card.
	if asked.Chooser != opp.ID || asked.WordVocabulary != game.WordVocabularyArtist || asked.WordCovered != elf {
		t.Errorf("guess prompt: chooser %v vocabulary %q covered %v; want the opponent, artist, the Elves",
			asked.Chooser, asked.WordVocabulary, asked.WordCovered)
	}
	if got := k015Squirrels(g, me.ID); got != before+1 {
		t.Errorf("after a wrong guess the controller has %d Squirrels, want %d", got, before+1)
	}
	// The opponent never became a knower of the card's printing: the
	// reveal covered the credit, so no seat's view shows its image.
	g.ReadSnapshot(func() {
		for _, c := range me.Hand.Cards {
			if c.InstanceID == elf && c.IsKnownTo(opp.ID) {
				t.Error("the covered reveal made the opponent a knower of the card's image")
			}
		}
	})
}

func TestSquirrelFarmRightGuessMakesNothing(t *testing.T) {
	effectstest.InstallArtists(t, "Ron Spencer", "Rebecca Guay", "Mark Tedin")
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	farm := k015Farm(g, me.ID)
	card := effectstest.PushArtHandCard(g, me, "Two Artists", "Sorcery", "Rebecca Guay & Mark Tedin")
	before := k015Squirrels(g, me.ID)

	// A credit naming two artists credits each; the case of the answer
	// does not matter.
	k015Guess(t, g, me, opp, farm, card, "mark tedin")
	if got := k015Squirrels(g, me.ID); got != before {
		t.Errorf("after a right guess the controller has %d Squirrels, want %d", got, before)
	}
}

func TestSquirrelFarmShowsTheCardAsTextOnly(t *testing.T) {
	effectstest.InstallArtists(t, "Ron Spencer", "Rebecca Guay")
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	farm := k015Farm(g, me.ID)
	bear := effectstest.PushArtHandCard(g, me, "Guay Bear", "Creature — Bear", "Rebecca Guay")
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			if me.Hand.Cards[i].InstanceID == bear {
				me.Hand.Cards[i].ManaCost = "{1}{G}"
				me.Hand.Cards[i].Power, me.Hand.Cards[i].Toughness = 2, 2
			}
		}
	})
	if err := k015Activate(t, g, me, farm, opp.ID); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, bear)

	c := effectstest.PendingOfKind(g, game.PendingChoiceWord)
	if c == nil {
		t.Fatal("no guess prompt")
	}
	var cc game.CoveredCard
	var ok bool
	g.ReadSnapshot(func() { cc, ok = g.CoveredCardLocked(c) })
	if !ok {
		t.Fatal("the guess prompt shows no covered card")
	}
	want := game.CoveredCard{Name: "Guay Bear", ManaCost: "{1}{G}", TypeLine: "Creature — Bear", PT: "2/2"}
	if cc != want {
		t.Errorf("covered card = %+v, want %+v", cc, want)
	}
	// Only the target opponent answers.
	if err := g.ResolveWordChoice(c.ID, me.ID, "Rebecca Guay"); err == nil {
		t.Error("the Farm's controller answered the opponent's guess")
	}
	// The vocabulary is closed: a name no card credits is refused and
	// the prompt stays open.
	if err := g.ResolveWordChoice(c.ID, opp.ID, "Nobody At All"); err == nil {
		t.Error("an artist the database does not credit was taken")
	}
	effectstest.AnswerWord(t, g, opp.ID, "Rebecca Guay")
	if effectstest.PendingOfKind(g, game.PendingChoiceWord) != nil {
		t.Error("the guess prompt is still open after the answer")
	}
}

func TestSquirrelFarmWithAnEmptyHandAsksNothing(t *testing.T) {
	effectstest.InstallArtists(t, "Ron Spencer")
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	farm := k015Farm(g, me.ID)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	before := k015Squirrels(g, me.ID)
	if err := k015Activate(t, g, me, farm, opp.ID); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.PendingOfKind(g, game.PendingChoiceChooseCards); c != nil {
		t.Errorf("an empty hand was asked to reveal: %+v", c)
	}
	if c := effectstest.PendingOfKind(g, game.PendingChoiceWord); c != nil {
		t.Errorf("a guess was asked with nothing revealed: %+v", c)
	}
	if got := k015Squirrels(g, me.ID); got != before {
		t.Errorf("an empty hand made %d Squirrels", got-before)
	}
}

func TestSquirrelFarmTargetsAnOpponentAndCosts1G(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	farm := k015Farm(g, me.ID)
	effectstest.PushHandCard(g, me)
	if err := g.ActivateCatalogAbility(me.ID, farm, 0, game.ActivateAbilityParams{
		Strict:  true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[1].ID}},
	}); err == nil {
		t.Error("the Farm activated with no mana")
	}
	if err := k015Activate(t, g, me, farm, me.ID); err == nil {
		t.Error("the Farm targeted its own controller")
	}
}
