package draft

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Draft-time text (#6102, ADR 0227 as amended).
//
// Conspiracy and Conspiracy: Take the Crown print text that works during
// the draft (CR 905.2):
//
//	CR 905.2b: "Some cards instruct players to reveal them as they're
//	drafted and then note some information, such as a number or color.
//	This information can be referred to by other abilities during the
//	game. Any player can look at this information at any time during the
//	draft or game. After the information is noted, the drafted card is
//	turned face down and added to the player's drafted cards pile."
//
//	CR 905.2c: "Some cards instruct players to draft them face up. Each
//	such card remains face up until the draft is complete, an effect
//	instructs the player who drafted it to turn it face down, or the
//	card leaves that player's drafted cards pile. While the card is face
//	up, all players may look at it."
//
// The owner's call on #6102 was to carry that text out in C2's own draft
// and to hand what it leaves behind to the draft's games. This file is
// the draft's half: which cards have draft-time text, what a seat noted,
// and what every seat may see of it. The game's half is
// game.DraftRecord, which the draft's match gives each seat's player
// (Draft.Record).
//
// A card's draft-time text is the draft's own rule, not the game's, so
// it is a table here keyed by oracle id, beside the card's catalog entry
// in internal/cards/effects, which holds what the card does in a game.

// draftText is what one card does during the draft.
type draftText struct {
	// name is the card's name: what "cards named X" reads, and the Card
	// of every note the card makes.
	name string
	// reveal: "Reveal this card as you draft it" (CR 905.2b).
	reveal bool
	// faceUp: "Draft this card face up" (CR 905.2c).
	faceUp bool
	// note is what is noted as the card is drafted.
	note noteOnDraft
}

// noteOnDraft is what a card has its drafter note as it is drafted.
type noteOnDraft int

const (
	// The zero value notes nothing.
	_ noteOnDraft = iota
	// noteRoundCount: "note how many cards you've drafted this draft
	// round, including this card".
	noteRoundCount
	// notePasser: "note the player who passed it to you".
	notePasser
	// noteNextName: "Reveal the next card you draft and note its name."
	noteNextName
)

// draftTexts is every card with draft-time text C2 carries out, by
// oracle id.
var draftTexts = map[uuid.UUID]draftText{}

func init() {
	for id, t := range map[string]draftText{
		"6ea507d3-2b8d-4f08-824c-0de0ae214da5": {name: "Pyretic Hunter", reveal: true, note: noteRoundCount},
		"8ddbb63c-7f52-431b-bb82-e020b1c3749a": {name: "Garbage Fire", reveal: true, note: noteRoundCount},
		"412fbf73-a471-42ad-83fe-14f19e4e9595": {name: "Lurking Automaton", reveal: true, note: noteRoundCount},
		"abd78909-72dc-4d36-8990-39995fd071da": {name: "Custodi Peacekeeper", reveal: true, note: noteRoundCount},
		"c60ba5e9-dbfa-441b-a96f-9cc7fdfd2d76": {name: "Cogwork Tracker", reveal: true, note: notePasser},
		"80ea63fd-691a-45ba-a4bf-862e5ec2922d": {name: "Aether Searcher", reveal: true, note: noteNextName},
	} {
		draftTexts[uuid.MustParse(id)] = t
	}
}

// textOf is a card's draft-time text, and false for a card with none.
func textOf(c Card) (draftText, bool) {
	t, ok := draftTexts[c.OracleID]
	return t, ok
}

// HasDraftText reports whether a card has draft-time text this draft
// carries out.
func HasDraftText(oracleID uuid.UUID) bool {
	_, ok := draftTexts[oracleID]
	return ok
}

// Reveal is one card a seat revealed as it drafted it (CR 905.2b), as
// every seat may see it: which seat, when, the card, and what it noted.
type Reveal struct {
	Seat  int  `json:"seat"`
	Round int  `json:"round"`
	Pick  int  `json:"pick"`
	Card  Card `json:"card"`
	// Why is the card whose text revealed it, when that is not Card
	// itself (Aether Searcher reveals the next card drafted).
	Why string `json:"why,omitempty"`
	// Note is what was noted, absent when nothing was.
	Note *game.DraftNote `json:"note,omitempty"`
}

// seatDraftState is a seat's draft-time state (the fields of Seat that
// this file owns).
type seatDraftState struct {
	// notes is every note the seat made, in order (CR 905.2b).
	notes []game.DraftNote
	// roundDrafted is how many cards the seat has drafted this round.
	roundDrafted int
	// from is the seat that passed the pack the seat holds, -1 for a
	// pack it opened.
	from int
	// nextName counts the Aether Searchers waiting for the next card the
	// seat drafts.
	nextName int
	// faceUp is the drafted cards still face up (CR 905.2c), by ID.
	faceUp map[string]bool
}

// drafted carries out the draft-time text of a card a seat has just
// drafted. `seat` is its number.
func (d *Draft) drafted(seat int, s *Seat, c Card) {
	s.roundDrafted++
	// Aether Searcher: "Reveal the next card you draft and note its
	// name." It is noted for every Searcher waiting, whatever the card.
	for ; s.nextName > 0; s.nextName-- {
		n := game.DraftNote{Card: "Aether Searcher", Kind: game.DraftNoteName, Name: c.Name}
		d.reveal(seat, c, "Aether Searcher", &n)
	}
	t, ok := textOf(c)
	if !ok {
		return
	}
	if t.faceUp {
		if s.faceUp == nil {
			s.faceUp = map[string]bool{}
		}
		s.faceUp[c.ID] = true
		d.seq++
	}
	var note *game.DraftNote
	switch t.note {
	case noteRoundCount:
		note = &game.DraftNote{Card: t.name, Kind: game.DraftNoteNumber, Number: s.roundDrafted}
	case notePasser:
		// A card opened from a pack was passed by nobody: nothing is
		// noted, and the Tracker attacks nobody in particular.
		if s.from >= 0 {
			note = &game.DraftNote{Card: t.name, Kind: game.DraftNotePlayer, Seat: s.from}
		}
	case noteNextName:
		s.nextName++
	}
	if t.reveal {
		d.reveal(seat, c, "", note)
	} else if note != nil {
		s.notes = append(s.notes, *note)
	}
}

// reveal shows a card to every seat and keeps what it noted.
func (d *Draft) reveal(seat int, c Card, why string, note *game.DraftNote) {
	r := Reveal{Seat: seat, Round: d.round, Pick: d.pick, Card: c, Why: why}
	r.Card.Rating = nil
	if note != nil {
		n := *note
		r.Note = &n
		d.seats[seat].notes = append(d.seats[seat].notes, n)
	}
	d.reveals = append(d.reveals, r)
	d.seq++
}

// Reveals is every card revealed as drafted so far, oldest first. Every
// seat may see them (CR 905.2b).
func (d *Draft) Reveals() []Reveal { return append([]Reveal(nil), d.reveals...) }

// Notes is what a seat has noted so far. Every seat may see it (CR
// 905.2b).
func (d *Draft) Notes(seat int) []game.DraftNote {
	if seat < 0 || seat >= len(d.seats) {
		return nil
	}
	return append([]game.DraftNote(nil), d.seats[seat].notes...)
}

// FaceUp is the cards a seat drafted face up that are still face up (CR
// 905.2c), in the order drafted. Every seat may see them. Once the draft
// is done there are none.
func (d *Draft) FaceUp(seat int) []Card {
	if seat < 0 || seat >= len(d.seats) || d.state != StatePicking {
		return nil
	}
	s := d.seats[seat]
	var out []Card
	for _, c := range s.picks {
		if s.faceUp[c.ID] {
			out = append(out, c)
		}
	}
	return out
}

// Record is what a seat brings to the games of this draft (CR 905.2b):
// its seat number and its notes. It is what the draft's match hands to
// game.Game.SetDraftRecord.
func (d *Draft) Record(seat int) *game.DraftRecord {
	if seat < 0 || seat >= len(d.seats) {
		return nil
	}
	return &game.DraftRecord{Seat: seat, Notes: d.Notes(seat)}
}
