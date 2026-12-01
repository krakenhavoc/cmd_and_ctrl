package draft

import (
	"fmt"
	"slices"
	"strings"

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
	// onPick is what the card, face up in its drafter's pile, may do as
	// they draft a later card: "As you draft a card, you may ...".
	onPick pickAbility
	// flow is a face-up card's use that changes the pick itself
	// (conspiracy_flow.go).
	flow flowAbility
	// randomThree: "As long as this card is face up during the draft, you
	// can't look at booster packs and must draft cards at random. After
	// you draft three cards this way, turn this card face down."
	randomThree bool
	// addsPack: "After you draft this card, you may add a booster pack to
	// the draft."
	addsPack bool
	// dredger: "Each player passes the last card from each booster pack
	// to a player who drafted a card named Canal Dredger."
	dredger bool
	// colors: "The player to your right chooses a color, you choose
	// another color, then the player to your left chooses a third
	// color." (conspiracy_colors.go)
	colors bool
	// look is text that looks at what others draft or hold
	// (conspiracy_look.go).
	look lookAbility
	// broker: Deal Broker's trade immediately after the draft
	// (conspiracy_trade.go).
	broker bool
}

// pickAbility is a face-up card's "As you draft a card, you may ..."
// (CR 905.2c). Its drafter chooses to use it as part of a pick
// (PickUsing); a bot decides for itself (botUses).
type pickAbility int

const (
	pickNothing pickAbility = iota
	// pickNoteCreatureName: "As you draft a creature card, you may
	// reveal it, note its name, then turn this card face down." (Noble
	// Banneret)
	pickNoteCreatureName
	// pickNoteCreatureTypes: "As you draft a creature card, you may
	// reveal it, note its creature types, then turn this card face
	// down." (Paliano Vanguard)
	pickNoteCreatureTypes
	// pickNoteName: "As you draft a card, you may reveal it, note its
	// name, then turn this card face down." (Smuggler Captain)
	pickNoteName
	// pickRemoveFaceDown: "As you draft a card, you may remove it from
	// the draft face down." (Cogwork Grinder) The Grinder stays face up.
	pickRemoveFaceDown
	// pickRemoveFaceUp: "As you draft a card, you may remove it from the
	// draft face up." (Animus of Predation) The Animus stays face up.
	pickRemoveFaceUp
)

// removes says the ability takes the drafted card out of the draft.
func (a pickAbility) removes() bool { return a == pickRemoveFaceDown || a == pickRemoveFaceUp }

// fits says the ability may be used on drafting c.
func (a pickAbility) fits(c Card) bool {
	switch a {
	case pickNoteCreatureName, pickNoteCreatureTypes:
		return isCreatureCard(c)
	case pickNothing:
		return false
	}
	return true
}

// isCreatureCard reads a card's type line: a creature card (CR 205.2a),
// the front face of a two-faced card.
func isCreatureCard(c Card) bool {
	front, _, _ := strings.Cut(c.TypeLine, "//")
	types, _, _ := strings.Cut(front, "—")
	for _, w := range strings.Fields(types) {
		if w == "Creature" {
			return true
		}
	}
	return false
}

// creatureTypes is a creature card's creature types: the subtypes of its
// front face's type line (CR 205.3m).
func creatureTypes(c Card) []string {
	front, _, _ := strings.Cut(c.TypeLine, "//")
	_, subs, ok := strings.Cut(front, "—")
	if !ok {
		return nil
	}
	return strings.Fields(subs)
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
		"96d88811-d0d8-4c64-b7f2-8304d81c8cfa": {name: "Noble Banneret", faceUp: true, onPick: pickNoteCreatureName},
		"6dd3be81-b6dc-42ee-9e0a-2e39e3f4e793": {name: "Paliano Vanguard", faceUp: true, onPick: pickNoteCreatureTypes},
		"dc90b4aa-ba5e-4188-939d-b3920bd9ab0d": {name: "Smuggler Captain", faceUp: true, onPick: pickNoteName},
		"f10898a5-87ec-4a30-a383-9f9bcba3e4d0": {name: "Cogwork Grinder", faceUp: true, onPick: pickRemoveFaceDown},
		"70ff487d-96b3-4322-9975-59bf3c6b517f": {name: "Animus of Predation", faceUp: true, onPick: pickRemoveFaceUp},
		"ec0d964e-ca2c-4252-8551-cf1916576653": {name: "Cogwork Librarian", faceUp: true, flow: flowExtraPutBack},
		"8fedb2c2-fb13-4af1-b85e-714832562da7": {name: "Leovold's Operative", faceUp: true, flow: flowExtraSkipNext},
		"19047c4b-0106-455d-ab71-68cabfae7404": {name: "Agent of Acquisitions", faceUp: true, flow: flowWholePack},
		"6ca0078f-d6b5-4643-b801-e7a98706f21c": {name: "Archdemon of Paliano", faceUp: true, randomThree: true},
		"19a3c505-b180-47cc-bef3-9e807a8a4a3d": {name: "Lore Seeker", reveal: true, addsPack: true},
		"bb6bda0d-ddb8-47fa-be07-bbcd73a52830": {name: "Canal Dredger", faceUp: true, dredger: true},
		"db8e3c05-12d6-41f6-8cc7-e64c863fca58": {name: "Regicide", reveal: true, colors: true},
		"cf682012-de36-4ab4-ad94-c3c0fd7bce3f": {name: "Paliano, the High City", reveal: true, colors: true},
		"adfd33cb-086c-48f4-b443-ba971ff43684": {name: "Cogwork Spy", reveal: true, look: lookNextFromPack},
		"d5fc017a-7517-4737-ad5b-cc45f1e139ea": {name: "Spire Phantasm", reveal: true, look: guessNextFromPack},
		"5e8c6894-c9ad-4a50-af13-c2d95395c71e": {name: "Illusionary Informant", faceUp: true, look: lookNextBySeat},
		"e40daee2-f9e6-489f-b3dd-274e5a6b8604": {name: "Whispergear Sneak", faceUp: true, look: lookAtPack},
		"1269f7dc-a5d6-48e9-8887-b581ce38c204": {name: "Deal Broker", faceUp: true, broker: true},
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
	if t.randomThree {
		if s.randomLeft == nil {
			s.randomLeft = map[string]int{}
		}
		s.randomLeft[c.ID] = 3
	}
	if t.dredger {
		s.dredger = true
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
	if t.colors {
		d.startColorChain(seat, t.name)
	}
	d.lookOnDraft(s, t)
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

// Pick actions: "As you draft a card, you may ..." (CR 905.2c).

// use is one face-up card used on one card of a pick.
type use struct {
	// by is the face-up card's ID, on is the drafted card's.
	by, on  string
	ability pickAbility
	name    string
}

// planUses decides which card of a pick each named face-up card is used
// on: the first card of the pick, in the order taken, that the ability
// fits and that was drafted after the face-up card was. A card is
// removed from the draft at most once. It changes nothing; an error
// names a use that cannot be made.
func (d *Draft) planUses(s *Seat, taken []Card, byIDs []string) ([]use, error) {
	if len(byIDs) == 0 {
		return nil, nil
	}
	faceUp := map[string]bool{}
	for id, up := range s.faceUp {
		faceUp[id] = up
	}
	drafted := map[string]Card{}
	for _, c := range s.picks {
		drafted[c.ID] = c
	}
	want := map[string]bool{}
	for _, id := range byIDs {
		if want[id] {
			return nil, fmt.Errorf("%w: %s is used twice", ErrBadPick, id)
		}
		want[id] = true
	}
	var out []use
	removed := map[string]bool{}
	for _, c := range taken {
		for _, id := range byIDs {
			if !want[id] {
				continue
			}
			by, ok := drafted[id]
			if !ok || !faceUp[id] {
				continue
			}
			t, _ := textOf(by)
			if !t.onPick.fits(c) || (t.onPick.removes() && removed[c.ID]) {
				continue
			}
			out = append(out, use{by: id, on: c.ID, ability: t.onPick, name: t.name})
			want[id] = false
			if t.onPick.removes() {
				removed[c.ID] = true
			} else {
				faceUp[id] = false
			}
		}
		drafted[c.ID] = c
		if t, ok := textOf(c); ok && t.faceUp && !removed[c.ID] {
			faceUp[c.ID] = true
		}
	}
	for _, id := range byIDs {
		if want[id] {
			return nil, fmt.Errorf("%w: %s cannot be used on this pick", ErrBadPick, id)
		}
	}
	return out, nil
}

// applyUse carries out one use as its card is drafted. It reports whether
// the card leaves the draft (it is then not added to the pool).
func (d *Draft) applyUse(seat int, s *Seat, u use, c Card) (removed bool) {
	switch u.ability {
	case pickNoteCreatureName, pickNoteName:
		n := game.DraftNote{Card: u.name, Kind: game.DraftNoteName, Name: c.Name}
		d.reveal(seat, c, u.name, &n)
		delete(s.faceUp, u.by)
	case pickNoteCreatureTypes:
		n := game.DraftNote{Card: u.name, Kind: game.DraftNoteTypes, Values: creatureTypes(c)}
		d.reveal(seat, c, u.name, &n)
		delete(s.faceUp, u.by)
	case pickRemoveFaceDown:
		// Face down: nobody sees the card, and nothing names it.
		s.notes = append(s.notes, game.DraftNote{Card: u.name, Kind: game.DraftNoteRemoved, FaceDown: true})
		d.seq++
		return true
	case pickRemoveFaceUp:
		kw := make([]string, 0, len(c.Keywords))
		for _, k := range c.Keywords {
			kw = append(kw, strings.ToLower(k))
		}
		n := game.DraftNote{Card: u.name, Kind: game.DraftNoteRemoved, Name: c.Name, TypeLine: c.TypeLine, Values: kw}
		d.reveal(seat, c, u.name, &n)
		return true
	}
	return false
}

// ActionView is a face-up card of the viewer's that may be used as they
// draft their next card (CR 905.2c): its ID, which a pick's `use` names,
// its name and what it does.
type ActionView struct {
	Card string `json:"card"`
	Name string `json:"name"`
	Text string `json:"text"`
	// Creature says it may be used only on a creature card.
	Creature bool `json:"creature,omitempty"`
	// Extra is how many more cards the pick takes when it is used
	// (Cogwork Librarian, Leovold's Operative); WholePack says the pick
	// then takes every card of the pack (Agent of Acquisitions).
	Extra     int  `json:"extra,omitempty"`
	WholePack bool `json:"whole_pack,omitempty"`
}

// actionsOf is a seat's usable face-up cards, in the order drafted.
func (d *Draft) actionsOf(s *Seat) []ActionView {
	var out []ActionView
	for _, c := range s.picks {
		t, ok := textOf(c)
		if !ok || !s.faceUp[c.ID] {
			continue
		}
		if t.flow != flowNothing {
			if mustDraftAtRandom(s) {
				continue
			}
			a := ActionView{Card: c.ID, Name: t.name, Text: flowAbilityText[t.flow]}
			if t.flow == flowWholePack {
				a.WholePack = true
			} else {
				a.Extra = 1
			}
			out = append(out, a)
			continue
		}
		if t.onPick == pickNothing {
			continue
		}
		out = append(out, ActionView{Card: c.ID, Name: t.name, Text: pickAbilityText[t.onPick],
			Creature: t.onPick == pickNoteCreatureName || t.onPick == pickNoteCreatureTypes})
	}
	return out
}

// pickAbilityText is each ability as the pick screen offers it.
var pickAbilityText = map[pickAbility]string{
	pickNoteCreatureName:  "Reveal the creature card you draft, note its name, then turn this card face down.",
	pickNoteCreatureTypes: "Reveal the creature card you draft, note its creature types, then turn this card face down.",
	pickNoteName:          "Reveal the card you draft, note its name, then turn this card face down.",
	pickRemoveFaceDown:    "Remove the card you draft from the draft face down. It is not in your card pool.",
	pickRemoveFaceUp:      "Remove the card you draft from the draft face up. It is not in your card pool.",
}

// botUses is what a bot uses its face-up cards on as it takes `ids`:
// a noting card on the first card it fits (the best card the bot took,
// for a name), a removing card only late in a round, on a card the bot
// rates lowest of what it took. It never removes the only card it took
// early on.
func (d *Draft) botUses(s *Seat, ids []string) []string {
	var taken []Card
	for _, id := range ids {
		for _, c := range s.pack {
			if c.ID == id {
				taken = append(taken, c)
			}
		}
	}
	late := d.picksInRound > 0 && d.pick > d.picksInRound*2/3
	var out []string
	for _, a := range d.actionsOf(s) {
		c := s.picks[slices.IndexFunc(s.picks, func(p Card) bool { return p.ID == a.Card })]
		t, _ := textOf(c)
		switch {
		case t.onPick.removes():
			if !late {
				continue
			}
			if t.onPick == pickRemoveFaceUp && !slices.ContainsFunc(taken, func(c Card) bool { return isCreatureCard(c) && len(c.Keywords) > 0 }) {
				continue
			}
		case t.onPick == pickNoteName:
			if !slices.ContainsFunc(taken, func(c Card) bool { return c.Rarity == "rare" || c.Rarity == "mythic" }) {
				continue
			}
		default:
			if !slices.ContainsFunc(taken, t.onPick.fits) {
				continue
			}
		}
		out = append(out, a.Card)
	}
	if plan, err := d.planUses(s, taken, out); err != nil || len(plan) != len(out) {
		return nil
	}
	return out
}
