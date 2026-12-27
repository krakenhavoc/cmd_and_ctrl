// Package decklibrary is the deck half of the persistent store (ADR
// 0051 decision 7, S34 sub-PR 5): a decks row is the text a signed-in
// player pasted, kept so it can be re-seated without re-pasting.
//
// Source text, not the parsed card list. The catalog changes weekly
// and a deck stored as resolved cards would drift silently as oracle
// ids move between Scryfall dumps; a deck stored as the pasted text is
// re-parsed through the same parse -> resolve -> validate pipeline an
// upload takes, at the moment it is seated, and a card that no longer
// resolves surfaces as an ordinary validation error rather than a
// silent substitution.
//
// Two Store implementations:
//
//   - SQLStore, over internal/db, whenever CMDCTRL_DATA_DIR is set.
//   - NoStore, when it is not (or a deployment has no database). A
//     principal can never carry a non-zero UserID under NoStore
//     either — see package users — so nothing in the HTTP layer calls
//     these except defensively; NoStore exists so that defensiveness
//     compiles and behaves honestly rather than panicking.
package decklibrary

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrNotFound is returned by Get for an unknown deck.
var ErrNotFound = errors.New("decklibrary: not found")

// ErrSourceChanged refuses a printing edit made against an older source.
var ErrSourceChanged = errors.New("decklibrary: the saved list changed; reopen the printing picker")

// ErrNameTaken is returned by Rename when the owner already has a deck
// with that name: the upsert rule keys on (owner, name).
var ErrNameTaken = errors.New("decklibrary: you already have a deck with that name")

// ErrLibraryFull is returned by Upsert when it would insert a deck past
// MaxDecks. Updating an existing deck is never refused.
var ErrLibraryFull = errors.New("decklibrary: your deck library is full")

// ErrInvalidPowerLevel is returned by SetPowerLevel for a rating off the
// scale ValidPowerLevel describes.
var ErrInvalidPowerLevel = errors.New("decklibrary: power level must be 0 (unrated) or 1 to 5 in half steps")

// MaxDecks is the most decks one person may keep (ADR 0110 section 6).
const MaxDecks = 200

// Deck is one decks row.
type Deck struct {
	ID           uuid.UUID
	OwnerID      uuid.UUID
	Name         string
	SourceFormat string // "moxfield" | "text"
	SourceText   string // what the player pasted, or what was fetched from SourceURL
	// SourceURL is the link a deck was imported from, "" for a pasted
	// one (ADR 0110 owner decision 7). SourceText is the list as it was
	// fetched, so re-seating never calls the network.
	SourceURL  string
	Commanders []string
	CardCount  int
	// PowerLevel is the deck's estimated power on the Commander Bracket
	// scale, 1 to 5 in half steps (3.5 is a strong 3), or 0 while
	// unrated (#3671). An admin sets it with SetPowerLevel; a save that
	// changes SourceText clears it, since it described the old list.
	PowerLevel float64
	// Format is the format the deck was built for (ADR 0222 §2,
	// migration 0036): "commander" or "standard". Every deck saved
	// before formats existed is a Commander deck, and a save names no
	// format: SetFormat records another.
	Format    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ValidPowerLevel reports whether level is a rating SetPowerLevel
// accepts: 0 (unrated), or 1 to 5 in half steps.
func ValidPowerLevel(level float64) bool {
	if level == 0 {
		return true
	}
	return level >= 1 && level <= 5 && level*2 == float64(int(level*2))
}

// Store reads and writes a person's deck library. Implementations are
// safe for concurrent use.
type Store interface {
	// UpdatePrintings replaces only the stored source, atomically checking
	// ownership and the source read by the picker. Art changes keep ratings.
	UpdatePrintings(ctx context.Context, before Deck, sourceText string) (Deck, error)
	// ReplaceContents replaces what a saved deck holds (its list, its
	// link, its commanders and card count) and keeps what makes it the
	// same deck: id, owner, name and created_at (#2036). It is atomic
	// and checks ownership and that the stored list is still the one
	// before was read from, so an update previewed against an older
	// list is ErrSourceChanged and never overwrites a newer save. A
	// changed list drops the power rating, as Save does. An empty
	// sourceURL clears the link.
	ReplaceContents(ctx context.Context, before Deck, sourceFormat, sourceText, sourceURL string, commanders []string, cardCount int) (Deck, error)
	// Upsert saves one deck for owner. The update rule (see ADR 0051
	// implementation notes, sub-PR 5): a row already owned by owner
	// with the same name is updated in place — source, commanders and
	// card_count replaced, updated_at bumped, id unchanged. Anything
	// else (a new name, or no existing row) inserts a new deck.
	//
	// A pasted deck: source_url is cleared, so a deck re-saved from
	// text no longer claims to come from a link. An insert that would
	// leave the owner with more than MaxDecks is ErrLibraryFull.
	Upsert(ctx context.Context, owner uuid.UUID, name, sourceFormat, sourceText string, commanders []string, cardCount int) (Deck, error)
	// UpsertFromLink is Upsert for a deck imported from a link: the
	// list as fetched, with the link beside it.
	UpsertFromLink(ctx context.Context, owner uuid.UUID, name, sourceFormat, sourceText, sourceURL string, commanders []string, cardCount int) (Deck, error)
	// Save is UpsertFromLink that also reports which way it went:
	// replaced is true when owner already had a deck by that name and
	// it was updated in place, false when a new deck was inserted. An
	// empty sourceURL clears the link, as Upsert does. POST /me/decks
	// answers {deck, replaced} with it (ADR 0112 §3 item 4).
	Save(ctx context.Context, owner uuid.UUID, name, sourceFormat, sourceText, sourceURL string, commanders []string, cardCount int) (d Deck, replaced bool, err error)
	// SaveBeside saves a deck seated at a table and never replaces a
	// different one (#8953). When owner already has a deck by that name,
	// the new one is saved as "<name> (2)", or the next free number. The
	// same deck seated again is not saved twice: a deck called name or
	// "<name> (n)" with the same list, or the same non-empty sourceURL,
	// is updated in place and keeps its own name. An empty sourceURL
	// leaves that deck's link alone, since the list it was fetched as is
	// unchanged. created is false for such an update. ErrLibraryFull as
	// for Upsert.
	SaveBeside(ctx context.Context, owner uuid.UUID, name, sourceFormat, sourceText, sourceURL string, commanders []string, cardCount int) (d Deck, created bool, err error)
	// Count is how many decks owner has.
	Count(ctx context.Context, owner uuid.UUID) (int, error)
	// Delete removes owner's deck. In the same transaction it sets
	// seats.deck_id to NULL wherever it pointed at the deck (the seat
	// keeps its deck_name). ErrNotFound if there is no such deck or it
	// is someone else's, so an id reveals nothing.
	Delete(ctx context.Context, owner, id uuid.UUID) error
	// Rename renames owner's deck without touching its updated_at.
	// ErrNotFound as for Delete; ErrNameTaken if owner has another deck
	// with that name (renaming to its own name is a no-op).
	Rename(ctx context.Context, owner, id uuid.UUID, name string) (Deck, error)
	// SetPowerLevel rates any person's deck by id (an admin route, so
	// no owner check), 0 to clear it, without touching updated_at.
	// ErrNotFound if there is no such deck; ErrInvalidPowerLevel unless
	// ValidPowerLevel(level).
	SetPowerLevel(ctx context.Context, id uuid.UUID, level float64) (Deck, error)
	// SetFormat records the format owner's deck was built for, without
	// touching its updated_at or its power rating (ADR 0222 §2). The
	// caller names a format the server knows; the store keeps the text.
	// ErrNotFound as for Delete.
	SetFormat(ctx context.Context, owner, id uuid.UUID, format string) (Deck, error)
	// Get reads one deck by id. ErrNotFound if there is none.
	Get(ctx context.Context, id uuid.UUID) (Deck, error)
	// List returns owner's decks, most recently updated first.
	List(ctx context.Context, owner uuid.UUID) ([]Deck, error)
}

// NoStore is the Store for a deployment with no database. Every write
// is refused and every read comes back empty, exactly like a person
// with no decks — because under NoStore no principal ever carries a
// non-zero UserID to own one.
type NoStore struct{}

// Upsert always fails: there is nowhere to put the row. Not called in
// practice — see the package doc comment — but a definite error is
// safer than silently discarding a deck the player thinks was saved.
func (NoStore) Upsert(context.Context, uuid.UUID, string, string, string, []string, int) (Deck, error) {
	return Deck{}, errors.New("decklibrary: no store configured")
}

// UpsertFromLink always fails, like Upsert.
func (NoStore) UpsertFromLink(context.Context, uuid.UUID, string, string, string, string, []string, int) (Deck, error) {
	return Deck{}, errors.New("decklibrary: no store configured")
}

// Save always fails, like Upsert.
func (NoStore) Save(context.Context, uuid.UUID, string, string, string, string, []string, int) (Deck, bool, error) {
	return Deck{}, false, errors.New("decklibrary: no store configured")
}

// SaveBeside always fails, like Upsert.
func (NoStore) SaveBeside(context.Context, uuid.UUID, string, string, string, string, []string, int) (Deck, bool, error) {
	return Deck{}, false, errors.New("decklibrary: no store configured")
}

// Count is always 0.
func (NoStore) Count(context.Context, uuid.UUID) (int, error) { return 0, nil }

// Delete always reports ErrNotFound: there are no decks.
func (NoStore) Delete(context.Context, uuid.UUID, uuid.UUID) error { return ErrNotFound }

// Rename always reports ErrNotFound: there are no decks.
func (NoStore) Rename(context.Context, uuid.UUID, uuid.UUID, string) (Deck, error) {
	return Deck{}, ErrNotFound
}

// SetPowerLevel always reports ErrNotFound: there are no decks.
func (NoStore) SetPowerLevel(context.Context, uuid.UUID, float64) (Deck, error) {
	return Deck{}, ErrNotFound
}

// SetFormat always reports ErrNotFound: there are no decks.
func (NoStore) SetFormat(context.Context, uuid.UUID, uuid.UUID, string) (Deck, error) {
	return Deck{}, ErrNotFound
}

// Get always reports ErrNotFound.
func (NoStore) Get(context.Context, uuid.UUID) (Deck, error) {
	return Deck{}, ErrNotFound
}

// List always returns no decks.
func (NoStore) List(context.Context, uuid.UUID) ([]Deck, error) {
	return nil, nil
}

var _ Store = NoStore{}

func (NoStore) UpdatePrintings(context.Context, Deck, string) (Deck, error) {
	return Deck{}, ErrNotFound
}

func (NoStore) ReplaceContents(context.Context, Deck, string, string, string, []string, int) (Deck, error) {
	return Deck{}, ErrNotFound
}
