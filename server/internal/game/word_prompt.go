package game

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/google/uuid"
)

// word_prompt.go is S82 seam S8-35 (#6479, owner answer Q17 (a)): the
// prompts that ask for a WORD rather than an object, a number or one of a
// printed list.
//
//	Drawn Together       "As this enchantment enters, choose an artist."
//	Aesthetic Consultation "Choose an artist. ... a card with art by the chosen artist"
//	Meddling Kids        "As this creature enters, choose a word with four or more letters."
//	Tainted Monkey       "{T}: Choose a word. ... a card with the chosen word in its text box"
//
// The owner's answer names two vocabularies, and the prompt carries which
// one it asks over (PendingChoice.WordVocabulary):
//
//   - "artist" is CLOSED: the illustrators the card database credits
//     (Artists, installed by the server from the Scryfall index). The
//     answer must be one of them and is stored in the database's
//     spelling; the client's picker is a typeahead over that list
//     (GET /games/{id}/word-options). A bare engine with no database
//     installed takes any trimmed name of letters, spaces and the
//     punctuation names carry, as the creature-card-name prompt does.
//   - "word" is a LETTERS-ONLY word, judged by shape: between WordMin and
//     WordMax letters and nothing else. It is matched case-insensitively
//     against Oracle text (RulesTextHasWord), as the owner chose; no
//     dictionary decides whether it is "a word", which is why Goblin
//     Cruciverbalist and Trivia Contest, whose answers need one, stay out.
//
// The answer goes one of two places, as the card-name prompt's does: an
// as-enters choice is NOTED on the permanent (Card.Notes, prefixed by its
// vocabulary so a permanent's other notes never read as a choice), and a
// resolution-time choice is handed to the card's keyed tail as its Word
// and stored nowhere. Both are plain data, so a table waiting on the
// answer is a restore point.

// PendingChoiceWord is the "choose an artist" / "choose a word" prompt.
// Answered with a `{word: "..."}` payload by the chooser alone.
const PendingChoiceWord PendingChoiceKind = "choose_word"

// EventWordChosen records the answer in the event log: `Label` is the
// chosen word or artist and `CardID` the object it was chosen for, so the
// log reads "Drawn Together — Rebecca Guay".
const EventWordChosen EventKind = "word_chosen"

// The two vocabularies a PendingChoiceWord asks over.
const (
	// WordVocabularyArtist is "choose an artist": an illustrator the card
	// database credits.
	WordVocabularyArtist = "artist"
	// WordVocabularyLetters is "choose a word": letters only, of a length
	// the card sets.
	WordVocabularyLetters = "word"
)

// MaxChosenWordLetters caps a letters-only answer when the card sets no
// upper bound: longer than any word in Oracle text, short enough that a
// client cannot park a page of text in game state.
const MaxChosenWordLetters = 40

// ErrNotAWordPick is returned by SearchWordOptions for a choice that is not
// an open artist prompt owed by the caller.
var ErrNotAWordPick = errors.New("game: not an open artist prompt for this player")

// wordOptionSearchCap bounds one search's rows, as the creature-name
// search's does.
const wordOptionSearchCap = 20

// ArtistSource is the card database's list of illustrators. Installed by
// the server (deck.Collection); nil in a bare engine.
type ArtistSource interface {
	// CanonicalArtist returns the database's spelling of `name` when an
	// illustrator of that name is credited on some card, compared
	// case-insensitively on trimmed text. A credit naming two artists
	// ("A & B") credits each of them.
	CanonicalArtist(name string) (string, bool)
	// SearchArtists returns up to `limit` artist names containing `q`,
	// best match first (exact, then prefix, then contains).
	SearchArtists(q string, limit int) []string
}

// Artists is the installed source, or nil when the server runs with no
// card index. A package hook, never a field of Game.
var Artists ArtistSource

// OracleRulesText returns the Oracle rules text of the card with this
// oracle ID (every face's, joined by a blank line), or false when the card
// database does not know it. Installed by the server from the Scryfall
// index; nil in a bare engine, where no card has rules text to search. A
// package hook, never a field of Game.
var OracleRulesText func(oracleID string) (string, bool)

// WordPrompt is a PendingChoiceWord spelled out.
type WordPrompt struct {
	// Chooser answers; Source is the object the word is chosen for (an
	// entering permanent, or the spell or ability asking). Reason is the
	// prompt's header.
	Chooser, Source uuid.UUID
	Reason          string
	// Vocabulary is WordVocabularyArtist, WordVocabularyLetters or
	// WordVocabularySet (S11-04).
	Vocabulary string
	// MinLetters and MaxLetters bound a letters-only answer ("a word
	// with four or more letters", "up to four letters"). Zero MinLetters
	// is one; zero MaxLetters is MaxChosenWordLetters. Ignored for an
	// artist.
	MinLetters, MaxLetters int
	// Exclude are answers the card rules out ("an artist other than
	// Rebecca Guay"), compared case-insensitively.
	Exclude []string
	// GuessShown is PendingChoice.GuessShown: a guess's answer, shown to
	// a chooser who chooses the outcome (S82 S11-15).
	GuessShown string
	// Then is the keyed tail that receives the answer as its Word (a
	// resolution-time choice). Zero for an as-enters choice, whose answer
	// is noted on Source (ChosenWordOf).
	Then KeyedTail
	// Secret is "secretly note a word" (Hangman), as-enters only: the
	// answer is stamped as Source's SecretChoice (SecretChoiceOf), which
	// no view projects, rather than noted, and no event names it, so no
	// other player learns it. Ignored when Then is set.
	Secret bool
	// Covered is, on an artist prompt, the card in a hand the prompt is
	// about, revealed with its artist credit covered (Squirrel Farm):
	// PendingChoice.WordCovered.
	Covered uuid.UUID
}

// QueueWordPromptForEffect queues the prompt and returns its ID, or
// uuid.Nil when the chooser has left the game.
//
// Caller must hold g.mu.
func (g *Game) QueueWordPromptForEffect(p WordPrompt) uuid.UUID {
	c := PendingChoice{
		Kind:           PendingChoiceWord,
		Chooser:        p.Chooser,
		Count:          1,
		Source:         p.Source,
		Reason:         p.Reason,
		WordVocabulary: p.Vocabulary,
		WordMin:        p.MinLetters,
		WordMax:        p.MaxLetters,
		WordExclude:    append([]string(nil), p.Exclude...),
		GuessShown:     p.GuessShown,
		WordCovered:    p.Covered,
	}
	then := p.Then
	switch {
	case then.IsZero() && p.Secret:
		then = KeyedTail{Ref: wordSecretAsEnters, Source: p.Source, Carry: []uuid.UUID{p.Chooser}}
	case then.IsZero():
		then = KeyedTail{Ref: wordNotedAsEnters, Source: p.Source}
	}
	g.keyValueThenLocked(&c, then)
	return g.QueueChoiceForEffect(c)
}

// wordNotedAsEnters notes an as-enters answer on its permanent
// (Tail.Source), under the prompt's vocabulary. A permanent that has left
// notes nothing (CR 608.2). An on-disk key: never renamed, never reused.
var wordNotedAsEnters = RegisterTail("word/noted-as-enters", func(g *Game, o TailOutcome) error {
	if o.Tail.Word == "" {
		return nil
	}
	if g.AddNoteForEffect(o.Tail.Source, o.Tail.Word) {
		// The chosen artist or word is an AppliesTo input to a static
		// ability (Drawn Together's anthem), and nothing else on this
		// path invalidates the layer cache.
		g.layerVersion.Add(1)
	}
	return nil
})

// wordSecretAsEnters stamps a secret as-enters answer on its permanent
// (Tail.Source) as its SecretChoice, by the chooser (Tail.Carry[0]). A
// permanent that has left keeps nothing (CR 608.2). An on-disk key: never
// renamed, never reused.
var wordSecretAsEnters = RegisterTail("word/secret-as-enters", func(g *Game, o TailOutcome) error {
	if o.Tail.Word == "" || len(o.Tail.Carry) == 0 {
		return nil
	}
	if c := findBattlefieldCard(g, o.Tail.Source); c != nil {
		c.SecretChoice = o.Tail.Word
		c.SecretChoiceBy = o.Tail.Carry[0]
	}
	return nil
})

// chosenWordNotePrefix spells a noted answer: the vocabulary, a colon, the
// answer. A permanent's other notes (a creature type noted for a Saga)
// never carry the prefix.
func chosenWordNote(vocabulary, word string) string {
	return vocabulary + ":" + word
}

// ChosenWordOn returns the answer of the as-enters word prompt over
// `vocabulary` noted on c, or "" when none has been answered.
func ChosenWordOn(c *Card, vocabulary string) string {
	if c == nil {
		return ""
	}
	prefix := vocabulary + ":"
	for _, n := range c.Notes {
		if strings.HasPrefix(n, prefix) {
			return strings.TrimPrefix(n, prefix)
		}
	}
	return ""
}

// ChosenArtistOn is ChosenWordOn for "the chosen artist".
func ChosenArtistOn(c *Card) string { return ChosenWordOn(c, WordVocabularyArtist) }

// ChosenLettersWordOn is ChosenWordOn for "the chosen word".
func ChosenLettersWordOn(c *Card) string { return ChosenWordOn(c, WordVocabularyLetters) }

// WordChoiceAccepts returns the answer the prompt `c` stores for `typed`
// and whether it takes it: an artist the database credits (in its
// spelling), or a letters-only word of the prompt's length (as typed,
// trimmed). An excluded answer is refused.
func WordChoiceAccepts(c *PendingChoice, typed string) (string, bool) {
	w := strings.TrimSpace(typed)
	if w == "" || len(w) > MaxChosenNameLen {
		return "", false
	}
	if c == nil {
		return w, true
	}
	switch c.WordVocabulary {
	case WordVocabularySet:
		label, ok := setChoiceAccepts(w)
		if !ok {
			return "", false
		}
		w = label
	case WordVocabularyCardFacts:
		// S11-15 (Q32 (a)): four parts, parsed and stored canonically.
		a, ok := ParseCardFactsAnswer(w)
		if !ok {
			return "", false
		}
		w = a.String()
	case WordVocabularyArtist:
		if Artists != nil {
			canonical, ok := Artists.CanonicalArtist(w)
			if !ok {
				return "", false
			}
			w = canonical
		}
	default:
		n := 0
		for _, r := range w {
			if !unicode.IsLetter(r) {
				return "", false
			}
			n++
		}
		lo, hi := c.WordMin, c.WordMax
		if lo < 1 {
			lo = 1
		}
		if hi <= 0 || hi > MaxChosenWordLetters {
			hi = MaxChosenWordLetters
		}
		if n < lo || n > hi {
			return "", false
		}
	}
	for _, x := range c.WordExclude {
		if strings.EqualFold(strings.TrimSpace(x), w) {
			return "", false
		}
	}
	return w, true
}

// ResolveWordChoice processes a resolve_choice action for a
// PendingChoiceWord: the chooser's answer, checked against the prompt's
// vocabulary. A refused answer leaves the prompt open for another.
//
// Caller must NOT hold g.mu.
func (g *Game) ResolveWordChoice(choiceID, chooserID uuid.UUID, typed string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	idx := -1
	for i, c := range g.PendingChoices {
		if c != nil && c.ID == choiceID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ErrPendingChoiceNotFound
	}
	choice := g.PendingChoices[idx]
	if choice.Kind != PendingChoiceWord {
		return ErrInvalidParam
	}
	if choice.Chooser != chooserID {
		return ErrNotTheChooser
	}
	word, ok := WordChoiceAccepts(choice, typed)
	if !ok {
		return fmt.Errorf("%w: %s", ErrInvalidParam, wordRefusal(choice))
	}
	g.dequeueChoiceLocked(idx)
	if choice.nameThen.Ref != wordSecretAsEnters {
		// A secret word is announced to no one.
		g.EmitEvent(Event{
			Kind:   EventWordChosen,
			Actor:  chooserID,
			CardID: choice.Source,
			Label:  word,
		})
	}
	value := word
	if choice.nameThen.Ref == wordNotedAsEnters {
		value = chosenWordNote(choice.WordVocabulary, word)
	}
	if !choice.nameThen.IsZero() {
		if err := g.runValueTail(choice.nameThen, carriedCauseOfChoice(choice), value); err != nil {
			g.EmitEvent(Event{
				Kind:     EventEffectError,
				Actor:    chooserID,
				Source:   choice.Source,
				ErrorMsg: err.Error(),
			})
		}
	}
	g.runStateChecksLocked()
	return nil
}

// wordRefusal says why an answer was refused, for the error the client
// shows.
func wordRefusal(c *PendingChoice) string {
	if c.WordVocabulary == WordVocabularyCardFacts {
		return "the answer must be a mana cost, a type line a card prints, and a power and a toughness (each a number or none)"
	}
	if c.WordVocabulary == WordVocabularyArtist {
		return "that is not an artist credited on a card"
	}
	if c.WordVocabulary == WordVocabularySet {
		return "that is not a Magic set"
	}
	lo, hi := c.WordMin, c.WordMax
	if lo < 1 {
		lo = 1
	}
	switch {
	case hi > 0 && lo == hi:
		return fmt.Sprintf("the word must be %d letters", lo)
	case hi > 0:
		return fmt.Sprintf("the word must be %d to %d letters", lo, hi)
	case lo > 1:
		return fmt.Sprintf("the word must be letters only, %d or more", lo)
	}
	return "the word must be letters only"
}

// closedWordVocabulary reports whether a word prompt's answers come from a
// closed list the card database holds and the chooser may search: the
// artists (S8-35) and the sets (S11-04).
func closedWordVocabulary(v string) bool {
	return v == WordVocabularyArtist || v == WordVocabularySet
}

// SearchWordOptions answers the typeahead of an open artist or set prompt:
// up to `limit` artists (or set labels) containing `q` (wordOptionSearchCap when limit is 0 or
// above it), for the prompt's chooser alone, without an excluded artist.
// Empty when no database is installed or q is blank. The list of artists
// is public knowledge, so the rows leak nothing; the gate keeps the route
// from being a general search.
//
// Caller must NOT hold g.mu.
func (g *Game) SearchWordOptions(choiceID, player uuid.UUID, q string, limit int) ([]string, error) {
	open := g.openWordPick(choiceID, player)
	if open == nil {
		return nil, ErrNotAWordPick
	}
	q = strings.TrimSpace(q)
	if open.WordVocabulary == WordVocabularyCardFacts {
		// S11-15: the card-facts prompt's typeahead is over type lines.
		if TypeLines == nil || q == "" {
			return nil, nil
		}
		if limit <= 0 || limit > wordOptionSearchCap {
			limit = wordOptionSearchCap
		}
		return TypeLines.SearchTypeLines(q, limit), nil
	}
	if q == "" {
		return nil, nil
	}
	if limit <= 0 || limit > wordOptionSearchCap {
		limit = wordOptionSearchCap
	}
	var rows []string
	switch {
	case open.WordVocabulary == WordVocabularySet && Sets != nil:
		rows = Sets.SearchSets(q, limit+len(open.WordExclude))
	case open.WordVocabulary == WordVocabularyArtist && Artists != nil:
		rows = Artists.SearchArtists(q, limit+len(open.WordExclude))
	default:
		return nil, nil
	}
	var out []string
	for _, a := range rows {
		if _, ok := WordChoiceAccepts(open, a); ok {
			out = append(out, a)
			if len(out) == limit {
				break
			}
		}
	}
	return out, nil
}

// PublicArtistsLocked is the suggestion list of an artist prompt: the
// artists credited on the cards in PUBLIC zones (the battlefield, the
// stack, every graveyard), sorted, so the list cannot leak a hidden card.
//
// Caller must hold either lock.
func (g *Game) PublicArtistsLocked() []string {
	seen := map[string]bool{}
	add := func(c Card) {
		if c.FaceDown {
			return
		}
		for _, a := range ArtistsOf(&c) {
			seen[a] = true
		}
	}
	if g.Battlefield != nil {
		for _, c := range g.Battlefield.Cards {
			add(c)
		}
	}
	if g.Stack != nil {
		for _, c := range g.Stack.Cards {
			add(c)
		}
	}
	for _, p := range g.Seats {
		if p == nil || p.Graveyard == nil {
			continue
		}
		for _, c := range p.Graveyard.Cards {
			add(c)
		}
	}
	out := make([]string, 0, len(seen))
	for a := range seen {
		out = append(out, a)
	}
	sort.Strings(out)
	return out
}

// ArtistsOf returns the illustrators credited on c's printing: Scryfall's
// artist line, split where it credits two ("A & B"). Nil for an object
// with no printing (a token, a copy, a card built by hand), which has art
// by no one, and for a face-down object, whose art is hidden.
func ArtistsOf(c *Card) []string {
	if c == nil || c.FaceDown {
		return nil
	}
	return splitArtistLine(c.PrintedArtist())
}

// splitArtistLine splits a printing's artist line into the illustrators it
// credits.
func splitArtistLine(line string) []string {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}
	var out []string
	for _, a := range strings.Split(line, "&") {
		if a = strings.TrimSpace(a); a != "" {
			out = append(out, a)
		}
	}
	return out
}

// ArtistCredited reports whether the artist line `line` (a printing's,
// "A & B" crediting both) credits `artist`, case-insensitively.
func ArtistCredited(line, artist string) bool {
	artist = strings.TrimSpace(artist)
	if artist == "" {
		return false
	}
	for _, a := range splitArtistLine(line) {
		if strings.EqualFold(a, artist) {
			return true
		}
	}
	return false
}

// ArtBy reports whether c has "art by" `artist` (case-insensitive on
// trimmed text): one of the illustrators its printing credits.
func ArtBy(c *Card, artist string) bool {
	artist = strings.TrimSpace(artist)
	if artist == "" {
		return false
	}
	for _, a := range ArtistsOf(c) {
		if strings.EqualFold(a, artist) {
			return true
		}
	}
	return false
}

// RulesTextOf returns c's Oracle rules text: the face that is up's own
// text when the importer recorded it, else the card database's text for
// its oracle ID. "" for a face-down object (CR 708.2a) and for an object
// the database does not know (a token with no oracle ID, a bare engine).
func RulesTextOf(c *Card) string {
	if c == nil || c.FaceDown {
		return ""
	}
	if c.ActiveFace >= 0 && c.ActiveFace < len(c.Faces) {
		if t := c.Faces[c.ActiveFace].OracleText; t != "" {
			return t
		}
	}
	if OracleRulesText == nil {
		return ""
	}
	t, _ := OracleRulesText(c.OracleID)
	return t
}

// TextHasWord reports whether `word` appears in `text` as a whole word,
// compared case-insensitively. A word is a run of letters and apostrophes,
// and a possessive ending ("creature's", "players'") is read as the word
// it ends, so "creature" is in "each creature's controller" but "fly" is
// not in "flying" and "can" is not in "can't".
func TextHasWord(text, word string) bool {
	word = strings.TrimSpace(word)
	if word == "" {
		return false
	}
	isWordRune := func(r rune) bool { return unicode.IsLetter(r) || r == '\'' || r == '’' }
	for _, tok := range strings.FieldsFunc(text, func(r rune) bool { return !isWordRune(r) }) {
		tok = strings.ReplaceAll(tok, "’", "'")
		tok = strings.Trim(tok, "'")
		base := strings.TrimSuffix(tok, "'s")
		if strings.EqualFold(tok, word) || strings.EqualFold(base, word) {
			return true
		}
	}
	return false
}

// RulesTextHasWord reports whether c has `word` in its rules text
// (RulesTextOf, then TextHasWord): Meddling Kids, Nocturno of Myra's
// Marvels, Tainted Monkey.
func RulesTextHasWord(c *Card, word string) bool {
	return TextHasWord(RulesTextOf(c), word)
}

// openWordPick is a copy of player's open word pick choiceID, when its
// vocabulary is one a search may read, or nil.
func (g *Game) openWordPick(choiceID, player uuid.UUID) *PendingChoice {
	g.mu.RLock()
	defer g.mu.RUnlock()
	for _, c := range g.PendingChoices {
		if c != nil && c.ID == choiceID && c.Kind == PendingChoiceWord && c.Chooser == player &&
			(closedWordVocabulary(c.WordVocabulary) || c.WordVocabulary == WordVocabularyCardFacts) {
			cp := *c
			return &cp
		}
	}
	return nil
}
