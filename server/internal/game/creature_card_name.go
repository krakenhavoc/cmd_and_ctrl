package game

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

// creature_card_name.go — "choose a creature card name" (#6097, Psychic
// Paper): a card-name prompt whose answer must be the name of a real
// creature card.
//
// The plain card-name prompt has no vocabulary (choose_card_name.go):
// CR 201.2 lets a player name any card, and the answer only has to match
// something later. That is not good enough when the name is WRITTEN onto
// an object. Psychic Paper's equipped creature takes the chosen name as
// its own (CR 612.8), so a typo, or a name no creature card has, would be
// a name the card does not allow. CR 201.4b-d: "a creature card name" is
// the name of a card in the Oracle card reference with that type, and a
// face of a card with several is judged by its own characteristics.
//
// The engine does not hold the card reference. The server wires the card
// database in at boot (CreatureCardNames), as it wires OutsideCollection
// and NonlegendaryCreatureCardName, and the prompt is checked against it:
// an answer that is not a creature card's name is refused and the prompt
// stays open, and an accepted one is stored in the database's spelling.
// A bare engine (a test, or a server with no card index, which cannot
// import a deck either) has nothing to check against and keeps the
// shape-only check of every card-name prompt.

// CreatureCardNameSource is the card database's list of creature card
// names. Installed by the server (deck.Collection); nil in a bare engine.
type CreatureCardNameSource interface {
	// CreatureCardName returns the canonical spelling of `name` when it is
	// the name of a creature card, or of a face of one judged by that
	// face's own type line (CR 201.4b-d), compared case-insensitively. A
	// split card's combined name and an alternate (flavor) title are not
	// card names here; a token is not a card.
	CreatureCardName(name string) (string, bool)
	// SearchCreatureCardNames returns up to `limit` creature card names
	// that contain `q`, best match first (exact, then prefix, then
	// contains).
	SearchCreatureCardNames(q string, limit int) []string
}

// CreatureCardNames is the installed source, or nil when the server runs
// with no card index. A package hook, never a field of Game.
var CreatureCardNames CreatureCardNameSource

// CanonicalCreatureCardName is the answer a "choose a creature card name"
// prompt stores for `name`, and whether it is one: the database's
// spelling of a creature card's name. With no database installed, every
// trimmed, non-empty name is taken as typed.
func CanonicalCreatureCardName(name string) (string, bool) {
	want := strings.TrimSpace(name)
	if want == "" {
		return "", false
	}
	src := CreatureCardNames
	if src == nil {
		return want, true
	}
	return src.CreatureCardName(want)
}

// ErrNotACreatureCardNamePick is returned by SearchCreatureCardNames for a
// choice that is not an open "choose a creature card name" prompt owed by
// the caller.
var ErrNotACreatureCardNamePick = errors.New("game: not an open creature card name prompt for this player")

// creatureCardNameSearchCap bounds one search's rows: a picker shows a
// screenful, and a short query matches thousands of names.
const creatureCardNameSearchCap = 20

// SearchCreatureCardNames answers the picker of an open "choose a
// creature card name" prompt: up to `limit` creature card names
// containing `q` (creatureCardNameSearchCap when limit is 0 or above it), for
// the prompt's chooser alone. Empty when no database is installed or q
// is blank. The database is public knowledge, so the rows leak nothing;
// the gate keeps the route from being a general card search.
//
// Caller must NOT hold g.mu.
func (g *Game) SearchCreatureCardNames(choiceID, player uuid.UUID, q string, limit int) ([]string, error) {
	if !g.creatureCardNamePickOpen(choiceID, player) {
		return nil, ErrNotACreatureCardNamePick
	}
	src := CreatureCardNames
	q = strings.TrimSpace(q)
	if src == nil || q == "" {
		return nil, nil
	}
	if limit <= 0 || limit > creatureCardNameSearchCap {
		limit = creatureCardNameSearchCap
	}
	return src.SearchCreatureCardNames(q, limit), nil
}

// CardNameChoiceAccepts reports whether the card-name prompt `c` would
// take `name` as typed: the shape check every such prompt makes, a basic
// land card's name refused where CR 201.4a says so, and a creature card's
// name required where the prompt asks for one. The suggestion lists (the
// wire's name_options and the bots' answers) are filtered through it, so
// they never offer a name the resolver refuses.
func CardNameChoiceAccepts(c *PendingChoice, name string) bool {
	chosen := strings.TrimSpace(name)
	if chosen == "" || len(chosen) > MaxChosenNameLen {
		return false
	}
	if c == nil {
		return true
	}
	if c.NotBasicLandName && IsBasicLandCardName(chosen) {
		return false
	}
	if c.CreatureCardName {
		if _, ok := CanonicalCreatureCardName(chosen); !ok {
			return false
		}
	}
	if c.OracleCardName && !isCardNameInReference(chosen) {
		return false
	}
	if c.NonlandCardName {
		_, ok := NonlandCardNameOK(chosen)
		return ok
	}
	if len(c.NameVocabulary) > 0 {
		_, ok := vocabularyName(c.NameVocabulary, chosen)
		return ok
	}
	return true
}

// vocabularyName is the vocabulary's spelling of `name` (CardNameMatches'
// comparison: case-insensitive on trimmed strings), or false when the
// closed vocabulary has no such name (S8-03).
func vocabularyName(vocabulary []string, name string) (string, bool) {
	want := strings.ToLower(strings.TrimSpace(name))
	for _, v := range vocabulary {
		if strings.ToLower(strings.TrimSpace(v)) == want {
			return v, true
		}
	}
	return "", false
}

// creatureCardNamePickOpen reports whether player has the creature-card
// name pick choiceID open.
func (g *Game) creatureCardNamePickOpen(choiceID, player uuid.UUID) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	for _, c := range g.PendingChoices {
		if c != nil && c.ID == choiceID && c.Kind == PendingChoiceCardName && c.CreatureCardName && c.Chooser == player {
			return true
		}
	}
	return false
}
