package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f158_helpers.go — card names, reminder text and letters that the
// Unsanctioned and Unfinity cards of gap7 batch f158 read (S7-10, #6479).

// F158WordsInName is the number of words in a name: runs of characters between
// spaces, a hyphenated word being one ("Hyphenated words are one word").
func F158WordsInName(name string) int { return len(strings.Fields(name)) }

// WithReminderText matches a card whose printing's rules text has reminder
// text (game.PrintedFacts.ReminderText). A token, a copy and a card with no
// printing have none.
func WithReminderText() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.PrintedHasReminderText() }
}

// WithoutReminderText matches a card with no reminder text, a token or a card
// with no printing included.
func WithoutReminderText() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return !c.PrintedHasReminderText() }
}

// F158NameStartsWith matches a permanent whose name, as the layers give it,
// starts with `letter` (case-insensitive).
func F158NameStartsWith(letter string) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		name := strings.TrimSpace(c.Effective().Name)
		return letter != "" && name != "" && strings.EqualFold(name[:min(len(letter), len(name))], letter)
	}
}

// F158MostWordsAmongYourPermanents is the number of words in the name with the
// most words among the permanents `you` control (Busted!), read as the spell
// resolves.
func F158MostWordsAmongYourPermanents(g *game.Game, you uuid.UUID) int {
	most := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == you {
			most = max(most, F158WordsInName(c.Effective().Name))
		}
	}
	return most
}

// F158CreaturesYouControlWithThreeOrMoreWords is Angelic Harold's "Each
// creature you control with three or more words in its name gets +1/+1": a
// layer 7c modify, the name read as the layers have it by then.
func F158CreaturesYouControlWithThreeOrMoreWords() game.StaticAbility {
	return game.StaticAbility{
		Label:    "Each creature you control with three or more words in its name gets +1/+1.",
		Layer:    game.Layer7PT,
		SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target != nil && source != nil && target.IsCreature() && target.Controller == source.Controller &&
				F158WordsInName(target.Effective().Name) >= 3
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Power++
			c.Toughness++
		},
	}
}

// F158Letters is the alphabet A to Z.
func F158Letters() []string {
	out := make([]string, 0, 26)
	for r := 'A'; r <= 'Z'; r++ {
		out = append(out, string(r))
	}
	return out
}

// F158Consonants are the letters Decisions, Decisions offers ("Y counts").
const F158Consonants = "BCDFGHJKLMNPQRSTVWXYZ"

// F158FirstWordHasLetter reports whether the first word of a card's name
// holds `letter`, in either case.
func F158FirstWordHasLetter(c game.Card, letter string) bool {
	words := strings.Fields(c.Name)
	return len(words) > 0 && letter != "" && strings.Contains(strings.ToUpper(words[0]), strings.ToUpper(letter))
}

// F158DecisionsDecisions is the spell's whole body: reveal the top three cards
// of your library, then choose a consonant (Y counts); each of them with the
// letter in the first word of its name goes into your hand and the rest on
// the bottom of your library in any order. The consonant is a keyed option
// pick, so a table waiting on it is a restore point.
func F158DecisionsDecisions(_ *game.StackItem, ctx *Context) error {
	you := ctx.Controller()
	looked := ctx.Game.LookAtTopOfLibraryForEffect(you, 3)
	if len(looked) == 0 {
		return nil
	}
	ctx.Game.RevealForEffect(game.RevealSpec{
		Player: you,
		Source: ctx.Source(),
		Reason: "Decisions, Decisions — reveal the top three cards of your library",
		Cards:  looked,
	})
	options := make([]game.ChoiceOption, 0, len(F158Consonants))
	for _, r := range F158Consonants {
		options = append(options, game.ChoiceOption{Label: string(r)})
	}
	ctx.Game.QueueOptionPickForEffect(game.OptionPickPrompt{
		Chooser:  you,
		Source:   ctx.Source(),
		Question: "Decisions, Decisions — choose a consonant (Y counts)",
		Options:  options,
		ThenKey:  f158ConsonantChosen,
		Carry:    looked,
	})
	return nil
}

// f158ConsonantChosen takes the cards with the letter in the first word of
// their names into the hand. An on-disk key.
var f158ConsonantChosen = game.RegisterOptionPickThen("option-pick/f158-decisions-consonant", func(g *game.Game, r game.OptionPicked) error {
	var picked []uuid.UUID
	if r.Option != nil {
		for _, id := range r.Carry {
			if c, ok := g.LookupCardForEffect(id); ok && F158FirstWordHasLetter(c, r.Option.Label) {
				picked = append(picked, id)
			}
		}
	}
	tail := game.KeyedTail{Ref: f158DecisionsTaken, Player: r.Chooser, Source: r.Source, Carry: append([]uuid.UUID(nil), r.Carry...)}
	return FinishTake(g, r.Source, r.Chooser, false, "Decisions, Decisions — put each card with that letter into your hand", tail, picked)
})

// f158DecisionsTaken puts the rest of the revealed cards on the bottom in the
// order the player chooses. An on-disk key.
var f158DecisionsTaken = game.RegisterTail("f158/decisions-taken", func(g *game.Game, o game.TailOutcome) error {
	res := TakeResult(g, o.Tail.Source, o.Tail.Player, o.Tail.Carry, o.IDs)
	return TakeThenErr(g.PutInLibraryInChosenOrderThenForEffect(game.PutInLibrarySpec{
		Chooser:   res.Player,
		Source:    res.Source,
		Cards:     res.Rest,
		From:      game.ZoneLibrary,
		Placement: game.LibraryPlaceBottom,
		Reason:    LibraryOrderLabel(g, res.Source, "put the rest on the bottom of your library in any order"),
	}))
})
