package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// word_prompt_cards.go — the card side of S82 seam S8-35 (#6479, owner
// answer Q17 (a)): "choose an artist" and "choose a word", as a permanent
// enters or as a spell or ability resolves, and the readers the cards
// share ("with art by the chosen artist", "with the chosen word in its
// rules text"). The prompt is game.PendingChoiceWord (word_prompt.go).

// ChooseArtistAsEnters is "As this <permanent> enters, choose an artist."
// The answer is noted on the permanent; read it with ChosenArtistOf.
func ChooseArtistAsEnters(label string) func(*game.Card, *Context) error {
	return func(card *game.Card, ctx *Context) error {
		ctx.Game.QueueWordPromptForEffect(game.WordPrompt{
			Chooser: card.Controller, Source: card.InstanceID, Reason: label,
			Vocabulary: game.WordVocabularyArtist,
		})
		return nil
	}
}

// ChooseWordAsEnters is "As this <permanent> enters, choose a word with
// <minLetters> or more letters." Read the answer with ChosenWordOf.
func ChooseWordAsEnters(label string, minLetters int) func(*game.Card, *Context) error {
	return func(card *game.Card, ctx *Context) error {
		ctx.Game.QueueWordPromptForEffect(game.WordPrompt{
			Chooser: card.Controller, Source: card.InstanceID, Reason: label,
			Vocabulary: game.WordVocabularyLetters, MinLetters: minLetters,
		})
		return nil
	}
}

// ChooseArtistThen asks the effect's controller to choose an artist as the
// effect resolves, other than any of `exclude`, and runs `then` (a
// CardTail, usually ctx.ItemTail(ref) with any Carry) with the answer as
// its Word.
func ChooseArtistThen(ctx *Context, reason string, then game.KeyedTail, exclude ...string) {
	ctx.Game.QueueWordPromptForEffect(game.WordPrompt{
		Chooser: ctx.Controller(), Source: ctx.Source(), Reason: reason,
		Vocabulary: game.WordVocabularyArtist, Exclude: exclude, Then: then,
	})
}

// ChooseWordThen is ChooseArtistThen for a letters-only word of at least
// minLetters letters (0 for any).
func ChooseWordThen(ctx *Context, reason string, minLetters int, then game.KeyedTail) {
	ctx.Game.QueueWordPromptForEffect(game.WordPrompt{
		Chooser: ctx.Controller(), Source: ctx.Source(), Reason: reason,
		Vocabulary: game.WordVocabularyLetters, MinLetters: minLetters, Then: then,
	})
}

// WithArtBy is the predicate "with art by `artist`".
func WithArtBy(artist string) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return game.ArtBy(&c, artist) }
}

// ChosenArtistOf is the artist chosen as the permanent `source` entered,
// "" before one is chosen.
func ChosenArtistOf(source *game.Card) string { return game.ChosenArtistOn(source) }

// ChosenWordOf is the word chosen as the permanent `source` entered, ""
// before one is chosen.
func ChosenWordOf(source *game.Card) string { return game.ChosenLettersWordOn(source) }

// ArtByChosenArtist reports whether `c` has art by the artist chosen for
// `source`. False before an artist is chosen.
func ArtByChosenArtist(c, source *game.Card) bool {
	a := ChosenArtistOf(source)
	return a != "" && game.ArtBy(c, a)
}

// PermanentsWithArtBy lists the battlefield permanents with art by
// `artist` that `keep` accepts (nil keeps all), in battlefield order.
//
// Caller must hold g.mu.
func PermanentsWithArtBy(g *game.Game, artist string, keep func(*game.Card) bool) []uuid.UUID {
	var out []uuid.UUID
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if game.ArtBy(c, artist) && (keep == nil || keep(c)) {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// ArtByChosenArtistAnthem is "Creatures with art by the chosen artist get
// +p/+t" (Drawn Together): every creature, whoever controls it.
func ArtByChosenArtistAnthem(p, t int) game.StaticAbility {
	return game.StaticAbility{
		Label:    "Creatures with art by the chosen artist get " + SignedPT(p, t) + ".",
		Layer:    game.Layer7PT,
		SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.IsCreature() && ArtByChosenArtist(target, source)
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Power += p
			c.Toughness += t
		},
	}
}
