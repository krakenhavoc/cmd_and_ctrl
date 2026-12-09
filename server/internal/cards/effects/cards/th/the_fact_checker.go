package cardsth

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Fact Checker — Legendary Creature — Human Wizard {1}{W}{U}, 3/3
// (Unknown Event):
//
//	"If you would guess a card, instead just choose the outcome you want.
//	 At the beginning of each opponent's upkeep, look at the top card of
//	 their library. Tell them the name of that card. They tell you its
//	 mana cost, type line, power, and toughness. Then reveal that card.
//	 If they got anything wrong, draw a card."
//
// S82 S11-15 (#6479), owner answer Q32 (a).
//
// The first ability is Spec.ChoosesGuessOutcome (game/guess_outcome.go):
// every guess prompt the catalog asks shows a guesser who controls it the
// answer the guess is about, so what they answer is the outcome they want.
//
// The trigger: the controller looks at the top card of the upkeep
// player's library (only they learn it) and its name is told to the table
// (EventCardNameChosen). That player answers through the card-facts prompt
// (game.WordVocabularyCardFacts): a mana cost from mana symbols, a type
// line from the type lines Scryfall prints, and a power and a toughness,
// each a number or "none". The card is revealed and the engine compares,
// as the card is in its library: the front face's mana cost and type
// line (a split card's combined, CR 709.4), and a power and toughness
// only for a card that has them (a creature, Vehicle or Spacecraft card,
// characteristic-defining abilities counting there, CR 604.3), "none" for
// any other. Anything wrong draws the controller a card. With an empty
// library nothing is looked at and nothing is asked.
//
// The answer is a guess about a card, so it is noted for the turn's
// pile-and-guess tally, and a player who chooses the outcome of their
// guesses (their own Fact Checker) is shown the facts while answering.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:            "2a5d55a4-94fa-4e50-be86-b44b7e4e1d53",
		Name:                "The Fact Checker",
		Completeness:        effects.CompletenessFull,
		ChoosesGuessOutcome: true,
		Purpose:             game.Purpose{Draws: 1},
		Triggered: []game.TriggeredAbility{
			effects.AtEachOpponentsUpkeep("The Fact Checker — look at the top card of their library and tell them its name; they tell you its mana cost, type line, power and toughness; if they got anything wrong, draw a card",
				factCheckerUpkeep),
		},
	})
}

// factCheckerUpkeep looks, tells the name and asks for the facts.
func factCheckerUpkeep(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if item.Trigger == nil {
		return nil
	}
	opp := item.Trigger.Event.Actor
	if opp == uuid.Nil || g.PlayerByIDForEffect(opp) == nil {
		return nil
	}
	top := g.LookAtTopOfPlayersLibraryForEffect(ctx.Controller(), opp, 1)
	if len(top) == 0 {
		return nil
	}
	c, ok := g.LookupCardForEffect(top[0])
	if !ok {
		return nil
	}
	g.EmitEvent(game.Event{Kind: game.EventCardNameChosen, Actor: ctx.Controller(), CardID: ctx.Source(), Label: c.Name})
	effects.NotePileOrGuess(ctx)
	g.QueueWordPromptForEffect(game.WordPrompt{
		Chooser:    opp,
		Source:     ctx.Source(),
		Reason:     "The Fact Checker — the top card of your library is " + c.Name + ": tell its mana cost, type line, power and toughness",
		Vocabulary: game.WordVocabularyCardFacts,
		GuessShown: effects.GuessShownFor(g, opp, func() []string { return factCheckerFacts(g, c) }),
		Then:       effects.WithCarry(ctx.ItemTail(factCheckerAnswered), top[0]),
	})
	return nil
}

// factCheckerAnswered reveals the card and draws on a wrong answer. An
// on-disk key: never renamed, never reused.
var factCheckerAnswered = effects.CardTail("then/the-fact-checker-answered", func(ctx *effects.Context, o game.TailOutcome) error {
	g, card := ctx.Game, effects.TailCarry0(o)
	c, ok := g.LookupCardForEffect(card)
	if !ok {
		return nil
	}
	if z := g.FindCardZoneForEffect(card); z == nil || z.Kind != game.ZoneLibrary {
		return nil
	}
	g.RevealForEffect(game.RevealSpec{Player: c.Owner, Source: ctx.Source(), Reason: "The Fact Checker — reveal that card", Cards: []uuid.UUID{card}})
	a, parsed := game.ParseCardFactsAnswer(o.Tail.Word)
	if parsed && factCheckerRight(g, c, a) {
		return nil
	}
	return effects.DrawCards{N: 1}.Apply(ctx)
})

// factCheckerHasPT reports whether a card in a library has a power and
// toughness: a creature card, or a Vehicle or Spacecraft (CR 208.1).
func factCheckerHasPT(c game.Card) bool {
	return c.IsCreature() || c.HasSubtype("Vehicle") || c.HasSubtype("Spacecraft")
}

// factCheckerRight reports whether the answer gets every fact of the
// library card c right.
func factCheckerRight(g *game.Game, c game.Card, a game.CardFactsAnswer) bool {
	if !game.SameManaCost(game.FrontManaCost(c), a.ManaCost) || !game.SameTypeLine(game.FrontTypeLine(c), a.TypeLine) {
		return false
	}
	if !factCheckerHasPT(c) {
		return a.Power == nil && a.Toughness == nil
	}
	return a.Power != nil && a.Toughness != nil &&
		*a.Power == g.PowerAnywhereForEffect(c) && *a.Toughness == g.ToughnessAnywhereForEffect(c)
}

// factCheckerFacts spells the facts, for a chooser who chooses the
// outcome of their guesses.
func factCheckerFacts(g *game.Game, c game.Card) []string {
	cost := game.FrontManaCost(c)
	if cost == "" {
		cost = "none"
	}
	pt := "no power or toughness"
	if factCheckerHasPT(c) {
		pt = "power " + strconv.Itoa(g.PowerAnywhereForEffect(c)) + " and toughness " + strconv.Itoa(g.ToughnessAnywhereForEffect(c))
	}
	return []string{"its mana cost is " + cost, "its type line is " + game.FrontTypeLine(c), "it has " + pt}
}
