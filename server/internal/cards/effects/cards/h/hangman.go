package cardsh

import (
	"strings"
	"unicode"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hangman — Creature — Human Villain {B}, 1/1 (Unstable):
//
//	"As this creature enters, secretly note a word with six to eight
//	 letters.
//	 {1}: Target player who doesn't control this creature guesses the
//	 noted word or an unguessed letter in that word. If they guess wrong,
//	 put a +1/+1 counter on this creature. Any player may activate this
//	 ability.
//	 When a player guesses the noted word or all of its letters, sacrifice
//	 this creature."
//
// S82 seams S8-35 and S8-21 (#6479, Q17 (a)): the noted word is a
// letters-only word of six to eight letters, asked as Hangman enters (CR
// 614.12) through a secret word prompt (game.WordPrompt.Secret): it is
// stamped as the permanent's secret choice, which no view shows and no
// event names. The guess is the same letters-only prompt put to the target
// player, one to eight letters, refusing a letter already guessed: one
// letter is a letter guess, right when the word has it; anything longer is
// a guess of the word, right when it is the word (both case-insensitive).
// A guessed letter is noted on Hangman for the table ("Guessed letter: E"),
// right or wrong, since every player saw the guess. "Target player who
// doesn't control this creature" is TargetSpec.NotSourceController. The
// sacrifice is one trigger on the guess itself (game.EventWordChosen about
// Hangman), judged with that guess: the word, or a letter that completes
// its letters. With no noted word (a copy that entered without the prompt)
// there is nothing to guess right, so every guess is wrong. Each guess is
// noted for the turn's pile-or-guess tally (effects.NotePileOrGuess).
//
// No simplification.
func init() {
	guesser := effects.TargetPlayer("target player who doesn't control this creature")
	guesser.NotSourceController = true
	effects.Register(effects.Spec{
		OracleID:     "8e8479e2-c073-46bd-ad58-f19f7cfa1f49",
		Name:         "Hangman",
		Completeness: effects.CompletenessFull,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			ctx.Game.QueueWordPromptForEffect(game.WordPrompt{
				Chooser: card.Controller, Source: card.InstanceID,
				Reason:     "Hangman — secretly note a word with six to eight letters",
				Vocabulary: game.WordVocabularyLetters, MinLetters: 6, MaxLetters: 8,
				Secret: true,
			})
			return nil
		},
		Activated: []effects.ActivatedAbility{{
			Label:     "{1}: Target player who doesn't control this creature guesses the noted word or an unguessed letter in that word. If they guess wrong, put a +1/+1 counter on this creature. Any player may activate this ability.",
			Cost:      effects.ManaCost("{1}"),
			Targets:   guesser,
			AnyPlayer: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				who, ok := effects.FirstLegalPlayerTarget(ctx)
				if !ok {
					return nil
				}
				hangman := ctx.Source()
				effects.NotePileOrGuess(ctx)
				g.QueueWordPromptForEffect(game.WordPrompt{
					Chooser: who, Source: hangman,
					Reason:     "Hangman — guess the noted word or an unguessed letter in it",
					Vocabulary: game.WordVocabularyLetters, MinLetters: 1, MaxLetters: 8,
					Exclude: hangmanGuessedLetters(g.NotesForEffect(hangman)),
					// S11-15: a guesser who chooses the outcome (The Fact
					// Checker) is shown the noted word.
					GuessShown: effects.GuessShownFor(g, who, func() []string {
						if word, _ := g.SecretChoiceOf(hangman); word != "" {
							return []string{"the noted word is " + strings.ToUpper(word)}
						}
						return []string{"no word is noted, so every guess is wrong"}
					}),
					Then: ctx.Tail(hangmanGuessed),
				})
				return nil
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventWordChosen, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.CardID != source.InstanceID || !g.Battlefield.Contains(source.InstanceID) {
					return false
				}
				word, _ := g.SecretChoiceOf(source.InstanceID)
				return hangmanSolves(word, ev.Label, hangmanGuessedLetters(source.Notes))
			}, "Hangman — sacrifice this creature", effects.SacrificeThisIfStillOnBattlefield),
		},
	})
}

// hangmanLetterNote is the note a guessed letter leaves on Hangman.
const hangmanLetterNote = "Guessed letter: "

// hangmanGuessedLetters reads the guessed letters off Hangman's notes.
func hangmanGuessedLetters(notes []string) []string {
	var out []string
	for _, n := range notes {
		if l, ok := strings.CutPrefix(n, hangmanLetterNote); ok {
			out = append(out, l)
		}
	}
	return out
}

// hangmanRight reports whether `guess` is right about `word`: a letter the
// word has, or the word itself.
func hangmanRight(word, guess string) bool {
	if word == "" || guess == "" {
		return false
	}
	if len([]rune(guess)) == 1 {
		return strings.Contains(strings.ToLower(word), strings.ToLower(guess))
	}
	return strings.EqualFold(word, guess)
}

// hangmanSolves reports whether `guess`, after the letters `guessed`,
// guesses the noted word or all of its letters.
func hangmanSolves(word, guess string, guessed []string) bool {
	if !hangmanRight(word, guess) {
		return false
	}
	if len([]rune(guess)) > 1 {
		return true
	}
	have := map[rune]bool{}
	for _, l := range append(guessed, guess) {
		for _, r := range strings.ToLower(l) {
			have[r] = true
		}
	}
	for _, r := range strings.ToLower(word) {
		if unicode.IsLetter(r) && !have[r] {
			return false
		}
	}
	return true
}

// hangmanGuessed judges a guess: a letter is noted for the table, and a
// wrong guess puts a +1/+1 counter on Hangman. An on-disk key: never
// renamed, never reused.
var hangmanGuessed = effects.CardTail("then/hangman-guessed", func(ctx *effects.Context, o game.TailOutcome) error {
	guess, hangman := o.Tail.Word, o.Tail.Source
	if guess == "" || hangman == uuid.Nil {
		return nil
	}
	g := ctx.Game
	if !g.Battlefield.Contains(hangman) {
		return nil
	}
	if len([]rune(guess)) == 1 {
		g.AddNoteForEffect(hangman, hangmanLetterNote+strings.ToUpper(guess))
	}
	word, _ := g.SecretChoiceOf(hangman)
	if hangmanRight(word, guess) {
		return nil
	}
	return g.AddCounterForEffect(hangman, game.CounterPlusOne, 1)
})
