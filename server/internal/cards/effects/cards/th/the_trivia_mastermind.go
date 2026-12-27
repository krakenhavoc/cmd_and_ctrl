package cardsth

import (
	"slices"
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Trivia Mastermind — Legendary Creature {1}{U}{B}{R} 1/4 (Unknown
// Event, S8-21):
//
//	"{1}, {T}: Look at the top three cards of your library. Choose one of
//	 them that isn't a playtest card and say its name, then choose a
//	 category among power, toughness, or mana value. An opponent guesses
//	 in that category about that card, then reveal the card. If they
//	 guessed incorrectly, put the card into your hand. Then, put each
//	 card not put into your hand this way on the bottom of your library in
//	 any order."
//
// The controller looks at the top three (only they learn them) and picks
// one that isn't a playtest card (PrintedPlaytest). Saying its name is the
// engine's announcement: the name goes to the table's log
// (EventCardNameChosen), the card itself stays hidden. The controller
// then names the opponent who guesses and picks the category, both in the
// open; the opponent answers a number of 0 or more. The
// card is revealed and the engine judges the guess against the card's
// power, toughness or mana value in the library (a characteristic-
// defining ability counts there, CR 604.3; a card with no power or
// toughness has none, so any guess in that category is wrong). A wrong
// guess puts the card into its owner's hand; then every looked-at card
// still in the library goes to the bottom in the order the controller
// chooses. With no card to choose (all three playtest cards), nothing is
// said or guessed and the three go to the bottom.
//
// A bot guesses 2.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e33aaabf-5720-4326-bafd-1220c37c51cf",
		Name:         "The Trivia Mastermind",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, {T}: Look at the top three cards of your library. Choose one that isn't a playtest card and say its name, then choose power, toughness or mana value. An opponent guesses it; if they're wrong, put the card into your hand. Put the rest on the bottom in any order.",
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.TapCost()),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				you := ctx.Controller()
				looked := g.LookAtTopOfLibraryForEffect(you, 3)
				var candidates []uuid.UUID
				for _, id := range looked {
					if c, ok := g.LookupCardForEffect(id); ok && !c.PrintedPlaytest() {
						candidates = append(candidates, id)
					}
				}
				if len(candidates) == 0 {
					return triviaMastermindBottom(ctx, looked)
				}
				effects.NotePileOrGuess(ctx)
				g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
					Chooser:  you,
					Source:   ctx.Source(),
					Question: "The Trivia Mastermind — choose a card that isn't a playtest card; its name is said to the table",
					Cards:    candidates,
					Min:      1,
					Max:      1,
					Zone:     game.ZoneLibrary,
					LiveZone: game.ZoneLibrary,
					ThenKey:  triviaMastermindChosen,
					Carry:    append([]uuid.UUID{you}, looked...),
				})
				return nil
			},
		}},
	})
}

// The categories, in printed order. Also the words the chain carries.
var triviaMastermindCategories = []string{"power", "toughness", "mana value"}

// triviaMastermindChosen says the name and names the guesser. An on-disk
// key. Carry: the controller, then the looked-at cards.
var triviaMastermindChosen = game.RegisterChooseCardsThen("choose-cards/the-trivia-mastermind-chosen", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Carry) == 0 {
		return nil
	}
	you, looked := r.Carry[0], r.Carry[1:]
	ctx := effects.KeyedContext(g, you, r.Source)
	if len(r.Picked) == 0 {
		return triviaMastermindBottom(ctx, looked)
	}
	card := r.Picked[0]
	if c, ok := g.LookupCardForEffect(card); ok {
		g.EmitEvent(game.Event{Kind: game.EventCardNameChosen, Actor: you, CardID: r.Source, Label: c.Name})
	}
	return effects.ChoosePlayer{
		Among:    effects.Opponents,
		Question: "The Trivia Mastermind — choose an opponent to guess about the named card",
		Decides:  true,
		ThenKey:  triviaMastermindGuesser,
		Carry:    append([]uuid.UUID{card}, looked...),
	}.Apply(ctx)
})

// triviaMastermindGuesser asks the controller for the category. An
// on-disk key. Carry: the chosen card, then the looked-at cards.
var triviaMastermindGuesser = effects.ChoosePlayerThen("option-pick/the-trivia-mastermind-guesser", func(ctx *effects.Context, opp uuid.UUID, carry []uuid.UUID) error {
	if len(carry) == 0 {
		return nil
	}
	opts := make([]game.ChoiceOption, len(triviaMastermindCategories))
	for i, w := range triviaMastermindCategories {
		opts[i] = game.ChoiceOption{Label: w}
	}
	return effects.PickOption{
		Question: "The Trivia Mastermind — choose a category",
		Options:  opts,
		ThenKey:  triviaMastermindCategory,
		Carry:    append([]uuid.UUID{opp}, carry...),
	}.Apply(ctx)
})

// triviaMastermindCategory asks the guess. An on-disk key. Carry: the
// guesser (uuid.Nil for none), the chosen card, then the looked-at cards.
var triviaMastermindCategory = effects.OptionPickThen("option-pick/the-trivia-mastermind-category", func(ctx *effects.Context, r game.OptionPicked) error {
	if len(r.Carry) < 2 {
		return nil
	}
	cat := max(r.Index, 0)
	opp, card, looked := r.Carry[0], r.Carry[1], r.Carry[2:]
	if opp == uuid.Nil {
		return triviaMastermindSettle(ctx, card, looked, cat, 0, false)
	}
	return effects.ChooseNumber{
		Chooser:  opp,
		Min:      0,
		NoMax:    true,
		Question: "The Trivia Mastermind — guess the named card's " + triviaMastermindCategories[cat],
		// S11-15: a guesser who chooses the outcome (The Fact Checker) is
		// shown the value.
		GuessShown: effects.GuessShownFor(ctx.Game, opp, func() []string {
			return []string{triviaMastermindFact(ctx.Game, card, cat)}
		}),
		Goal:  func(*effects.Context) int { return 2 },
		Then:  triviaMastermindGuessed,
		Carry: r.Carry[1:],
		Nums:  []int{cat},
	}.Apply(ctx)
})

// triviaMastermindGuessed judges the guess. An on-disk key. Carry: the
// chosen card, then the looked-at cards; Nums: the category.
var triviaMastermindGuessed = effects.NumberThen("number/the-trivia-mastermind-guess", func(ctx *effects.Context, r game.NumberAnswer) error {
	if len(r.Carry) == 0 || len(r.Nums) == 0 {
		return nil
	}
	return triviaMastermindSettle(ctx, r.Carry[0], r.Carry[1:], r.Nums[0], r.Number, true)
})

// triviaMastermindSettle reveals the card, puts it into its owner's hand
// on a wrong guess, and the rest on the bottom.
func triviaMastermindSettle(ctx *effects.Context, card uuid.UUID, looked []uuid.UUID, cat, guess int, guessed bool) error {
	g := ctx.Game
	c, ok := g.LookupCardForEffect(card)
	if !ok || !triviaMastermindInLibrary(g, card) {
		return triviaMastermindBottom(ctx, looked)
	}
	g.RevealForEffect(game.RevealSpec{Player: c.Owner, Source: ctx.Source(), Reason: "The Trivia Mastermind — reveal the named card", Cards: []uuid.UUID{card}})
	if guessed && !triviaMastermindRight(g, c, cat, guess) {
		g.TakeFromLibraryToHandForEffect(c.Owner, []uuid.UUID{card})
	}
	return triviaMastermindBottom(ctx, looked)
}

// triviaMastermindRight reports whether `guess` is the card's value in
// the category.
func triviaMastermindRight(g *game.Game, c game.Card, cat, guess int) bool {
	switch cat {
	case 0:
		return triviaMastermindHasPT(c) && g.PowerAnywhereForEffect(c) == guess
	case 1:
		return triviaMastermindHasPT(c) && g.ToughnessAnywhereForEffect(c) == guess
	default:
		mv, ok := g.ManaValueForEffect(c)
		return ok && mv == guess
	}
}

// triviaMastermindBottom puts each looked-at card still in its library on
// the bottom, in the order the controller chooses.
func triviaMastermindBottom(ctx *effects.Context, looked []uuid.UUID) error {
	var rest []uuid.UUID
	for _, id := range looked {
		if triviaMastermindInLibrary(ctx.Game, id) && !slices.Contains(rest, id) {
			rest = append(rest, id)
		}
	}
	if len(rest) == 0 {
		return nil
	}
	return ctx.Game.PutInLibraryInChosenOrderThenForEffect(game.PutInLibrarySpec{
		Chooser:   ctx.Controller(),
		Source:    ctx.Source(),
		Cards:     rest,
		From:      game.ZoneLibrary,
		Placement: game.LibraryPlaceBottom,
		Reason:    "The Trivia Mastermind — put the rest on the bottom of your library in any order",
	})
}

// triviaMastermindHasPT reports whether a card in a library has a power
// and toughness: a creature card, or a Vehicle or Spacecraft (CR 208.1).
func triviaMastermindHasPT(c game.Card) bool {
	return c.IsCreature() || c.HasSubtype("Vehicle") || c.HasSubtype("Spacecraft")
}

func triviaMastermindInLibrary(g *game.Game, id uuid.UUID) bool {
	z := g.FindCardZoneForEffect(id)
	return z != nil && z.Kind == game.ZoneLibrary
}

// triviaMastermindFact is the value a guess in category `cat` is about,
// for a guesser who chooses the outcome (S82 S11-15).
func triviaMastermindFact(g *game.Game, card uuid.UUID, cat int) string {
	c, ok := g.LookupCardForEffect(card)
	if !ok {
		return ""
	}
	name := triviaMastermindCategories[cat]
	switch cat {
	case 0, 1:
		if !triviaMastermindHasPT(c) {
			return "it has no " + name + ", so every guess is wrong"
		}
		v := g.PowerAnywhereForEffect(c)
		if cat == 1 {
			v = g.ToughnessAnywhereForEffect(c)
		}
		return "its " + name + " is " + strconv.Itoa(v)
	}
	mv, _ := g.ManaValueForEffect(c)
	return "its mana value is " + strconv.Itoa(mv)
}
