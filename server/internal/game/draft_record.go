package game

import (
	"slices"

	"github.com/google/uuid"
)

// Conspiracy draft-time text in a game (#6102, ADR 0227 as amended).
//
// Some Conspiracy and Conspiracy: Take the Crown cards have text that
// works during the draft and leaves something behind for the game:
//
//	CR 905.2b: "Some cards instruct players to reveal them as they're
//	drafted and then note some information, such as a number or color.
//	This information can be referred to by other abilities during the
//	game. Any player can look at this information at any time during the
//	draft or game."
//
// C2's own draft (internal/draft, ADR 0222) carries out that text, and
// the draft's match hands each seat's notes to its table as a
// DraftRecord. A player seated any other way (a Commander table, a
// Standard table) has none: they noted nothing, so "the highest number
// you noted for cards named Garbage Fire" is no number at all, and the
// card's draft-dependent text does nothing, as ante text does (#5724).
//
// The record is plain data on the Player: no closure, no route from Game
// to a func. It is carried by Clone, the snapshot (additive within v9)
// and into the next game of a match (restartedPlayer).

// DraftNoteKind names what a DraftNote records.
type DraftNoteKind string

// The kinds of note. Each is an on-disk identity: never renamed.
const (
	// DraftNoteNumber is a number noted as the card was drafted
	// (Garbage Fire: how many cards you had drafted this draft round).
	DraftNoteNumber DraftNoteKind = "number"
	// DraftNotePlayer is a player noted as the card was drafted, by
	// draft seat (Cogwork Tracker: the player who passed it to you).
	DraftNotePlayer DraftNoteKind = "player"
	// DraftNoteName is a card name noted during the draft (Aether
	// Searcher, Noble Banneret, Smuggler Captain).
	DraftNoteName DraftNoteKind = "name"
	// DraftNoteTypes is the creature types of a card noted during the
	// draft (Paliano Vanguard).
	DraftNoteTypes DraftNoteKind = "types"
	// DraftNoteColor is a colour chosen as the card was drafted
	// (Regicide, Paliano, the High City).
	DraftNoteColor DraftNoteKind = "color"
	// DraftNoteRemoved is a card removed from the draft with the card
	// (Cogwork Grinder face down, Animus of Predation face up). The
	// removed card's name, type line and printed keywords are kept.
	DraftNoteRemoved DraftNoteKind = "removed"
	// DraftNoteGuess is a guess at the next card drafted from a pack,
	// and whether it was right (Spire Phantasm).
	DraftNoteGuess DraftNoteKind = "guess"
)

// DraftNote is one thing a player noted during the draft (CR 905.2b).
type DraftNote struct {
	// Card is the name of the card the note was made for: what "cards
	// named Garbage Fire" reads.
	Card string        `json:"card"`
	Kind DraftNoteKind `json:"kind"`
	// Number is a DraftNoteNumber's number.
	Number int `json:"number,omitempty"`
	// Seat is a DraftNotePlayer's draft seat.
	Seat int `json:"seat,omitempty"`
	// Name is a noted card name (DraftNoteName, DraftNoteGuess's guess,
	// DraftNoteRemoved's card).
	Name string `json:"name,omitempty"`
	// Values is a list the note holds: a card's creature types
	// (DraftNoteTypes), a colour as one of W U B R G (DraftNoteColor),
	// a removed card's printed keywords, lower case (DraftNoteRemoved).
	Values []string `json:"values,omitempty"`
	// TypeLine is a removed card's type line (DraftNoteRemoved).
	TypeLine string `json:"typeLine,omitempty"`
	// FaceDown marks a card removed from the draft face down.
	FaceDown bool `json:"faceDown,omitempty"`
	// Right says a DraftNoteGuess was right.
	Right bool `json:"right,omitempty"`
}

// DraftRecord is what a player brings to a game from the draft their deck
// was drafted in: their draft seat and every note they made.
type DraftRecord struct {
	// Seat is the player's seat in the draft, which is how a note names
	// a player (DraftNotePlayer).
	Seat  int         `json:"seat"`
	Notes []DraftNote `json:"notes,omitempty"`
	// Exiled is the cards this player exiled before this game with a
	// card's "before you shuffle your deck" text (draft_pregame.go), and
	// PregameAsked says the question has been asked this game. Both are
	// this game's: the next game of a match asks again.
	Exiled       []DraftExile `json:"exiled,omitempty"`
	PregameAsked bool         `json:"pregameAsked,omitempty"`
}

func cloneDraftRecord(r *DraftRecord) *DraftRecord {
	if r == nil {
		return nil
	}
	out := &DraftRecord{Seat: r.Seat, Notes: make([]DraftNote, len(r.Notes)),
		Exiled: slices.Clone(r.Exiled), PregameAsked: r.PregameAsked}
	for i, n := range r.Notes {
		n.Values = slices.Clone(n.Values)
		out.Notes[i] = n
	}
	if len(out.Notes) == 0 {
		out.Notes = nil
	}
	return out
}

// SetDraftRecord gives a seated player the record of the draft their deck
// came from. Only a draft's match calls it, before the game starts.
func (g *Game) SetDraftRecord(playerID uuid.UUID, rec *DraftRecord) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateLobby {
		return ErrGameNotInLobby
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return ErrPlayerNotFound
	}
	p.Draft = cloneDraftRecord(rec)
	return nil
}

// DraftRecordCopy is a copy of the player's draft record, nil for a
// player whose deck was not drafted. It takes the game's lock.
func (g *Game) DraftRecordCopy(playerID uuid.UUID) *DraftRecord {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return cloneDraftRecord(g.DraftRecordOf(playerID))
}

// DraftRecordOf is the player's draft record, nil for a player whose deck
// was not drafted. The caller must not change it. Caller must hold g.mu.
func (g *Game) DraftRecordOf(playerID uuid.UUID) *DraftRecord {
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return nil
	}
	return p.Draft
}

// DraftNotesFor is every note of `kind` the player made for cards named
// `card`, in the order made. Caller must hold g.mu.
func (g *Game) DraftNotesFor(playerID uuid.UUID, card string, kind DraftNoteKind) []DraftNote {
	rec := g.DraftRecordOf(playerID)
	if rec == nil {
		return nil
	}
	var out []DraftNote
	for _, n := range rec.Notes {
		if n.Card == card && n.Kind == kind {
			out = append(out, n)
		}
	}
	return out
}

// DraftHighestNumber is "the highest number you noted for cards named
// `card`", and false when the player noted none: a player whose deck was
// not drafted, or who drafted no such card. Caller must hold g.mu.
func (g *Game) DraftHighestNumber(playerID uuid.UUID, card string) (int, bool) {
	best, ok := 0, false
	for _, n := range g.DraftNotesFor(playerID, card, DraftNoteNumber) {
		if !ok || n.Number > best {
			best, ok = n.Number, true
		}
	}
	return best, ok
}

// DraftNotedPlayers is every player at this table the player noted for
// cards named `card`, found by draft seat. A noted seat that is not at
// this table (a draft of eight plays its matches one against one) names
// nobody here. Caller must hold g.mu.
func (g *Game) DraftNotedPlayers(playerID uuid.UUID, card string) []uuid.UUID {
	var out []uuid.UUID
	for _, n := range g.DraftNotesFor(playerID, card, DraftNotePlayer) {
		for _, p := range g.Seats {
			if p == nil || p.Draft == nil || p.Draft.Seat != n.Seat || slices.Contains(out, p.ID) {
				continue
			}
			out = append(out, p.ID)
		}
	}
	return out
}

// DraftNotedNames is every card name the player noted for cards named
// `card` (DraftNoteName), each once. Caller must hold g.mu.
func (g *Game) DraftNotedNames(playerID uuid.UUID, card string) []string {
	var out []string
	for _, n := range g.DraftNotesFor(playerID, card, DraftNoteName) {
		if n.Name != "" && !slices.Contains(out, n.Name) {
			out = append(out, n.Name)
		}
	}
	return out
}

// SetDraftRecordForTest gives a player a draft record at any point of
// the game, for the catalog's tests: a test table is started before its
// cards are pushed. Takes the game's lock.
func (g *Game) SetDraftRecordForTest(playerID uuid.UUID, rec *DraftRecord) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if p := g.playerByIDLocked(playerID); p != nil {
		p.Draft = cloneDraftRecord(rec)
		g.layerVersion.Add(1)
	}
}
