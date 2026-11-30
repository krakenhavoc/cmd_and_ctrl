package draft

import (
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Draft-time text that lets a seat look at what others draft or hold
// (#6102, ADR 0227 as amended, §10): Cogwork Spy, Spire Phantasm,
// Illusionary Informant and Whispergear Sneak.
//
// What a seat sees this way is its own (View.Seen): CR 905.1c lets a
// player look at cards beyond its pack and picks only "as described" by
// such abilities, so no other seat is shown it. Spire Phantasm's next
// card is the exception: "that player reveals the drafted card", to all.

// watch is a look waiting for a card to be drafted.
type watch struct {
	watcher int
	why     string
	// pack is the card IDs of the pack watched (Cogwork Spy, Spire
	// Phantasm); nil for a seat watched (Illusionary Informant).
	pack map[string]bool
	// seat is the seat watched, -1 for a pack watched.
	seat int
	// guess is Spire Phantasm's guessed name.
	guess string
	// guessing marks Spire Phantasm's watch.
	guessing bool
}

// draftLookState is the part of a draft this file owns.
type draftLookState struct {
	watches []*watch
}

// seatLookState is the part of a seat this file owns.
type seatLookState struct {
	// seen is what the seat has looked at this way, oldest first.
	seen []Seen
	// packWatch is the Spies and Phantasms drafted in the pick being
	// made, waiting for the rest of the pack.
	packWatch []string
}

// Seen is a card or a pack a seat looked at with one of these cards: why,
// the seat that drafted the card (-1 for a pack), and the card or pack.
type Seen struct {
	Why  string `json:"why"`
	By   int    `json:"by"`
	Card *Card  `json:"card,omitempty"`
	Pack []Card `json:"cards,omitempty"`
}

// PackTarget is a pack Whispergear Sneak may look at: an unopened pack, or
// one waiting in a seat's queue that nobody is looking at.
type PackTarget struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// ErrBadLook refuses a draft_action.
var ErrBadLook = errors.New("draft: that look can't be made")

// lookOnDraft carries out a card's own looking text as it is drafted: a
// Spy or a Phantasm watches the rest of the pack once the pick is made.
func (d *Draft) lookOnDraft(s *Seat, t draftText) {
	switch t.look {
	case lookNextFromPack, guessNextFromPack:
		s.packWatch = append(s.packWatch, t.name)
	}
}

// watchDrafted fires the watches a drafted card answers: a watched pack's
// next card, or a watched seat's next card.
func (d *Draft) watchDrafted(seat int, c Card) {
	kept := d.watches[:0]
	for _, w := range d.watches {
		hit := (w.pack != nil && w.pack[c.ID]) || (w.pack == nil && w.seat == seat)
		if !hit {
			kept = append(kept, w)
			continue
		}
		if w.guessing {
			// "Then that player reveals the drafted card."
			d.reveal(seat, c, w.why, nil)
			ws := d.seats[w.watcher]
			ws.notes = append(ws.notes, game.DraftNote{Card: w.why, Kind: game.DraftNoteGuess, Name: w.guess, Right: c.Name == w.guess})
		} else {
			card := c
			card.Rating = nil
			d.seats[w.watcher].seen = append(d.seats[w.watcher].seen, Seen{Why: w.why, By: seat, Card: &card})
		}
		d.seq++
	}
	d.watches = kept
}

// afterPickLook turns the pick's Spies and Phantasms into watches on the
// rest of the pack, with the Phantasm's guess. A pack with nothing left
// is never drafted from again, and a Phantasm guessing it noted nothing
// right.
func (d *Draft) afterPickLook(seat int, s *Seat, guess string) {
	defer func() { s.packWatch = nil }()
	if len(s.rest) == 0 {
		return
	}
	ids := map[string]bool{}
	for _, c := range s.rest {
		ids[c.ID] = true
	}
	for _, why := range s.packWatch {
		w := &watch{watcher: seat, why: why, pack: ids, seat: -1}
		if t, _ := textByName(why); t.look == guessNextFromPack {
			w.guessing = true
			w.guess = d.guessName(s, guess)
		}
		d.watches = append(d.watches, w)
	}
}

// guessName is the name a Phantasm guesses: the card the seat named, or
// for a bot or a seat that named none, the rarest card left in the pack.
func (d *Draft) guessName(s *Seat, guess string) string {
	for _, c := range s.rest {
		if c.ID == guess {
			return c.Name
		}
	}
	rank := map[string]int{"mythic": 4, "rare": 3, "uncommon": 2, "common": 1}
	best := s.rest[0]
	for _, c := range s.rest[1:] {
		if rank[c.Rarity] > rank[best.Rarity] {
			best = c
		}
	}
	return best.Name
}

// textByName is the draft-time text of the card of that name.
func textByName(name string) (draftText, bool) {
	for _, t := range draftTexts {
		if t.name == name {
			return t, true
		}
	}
	return draftText{}, false
}

// packTargets is every pack Whispergear Sneak may look at now: the packs
// of the rounds not yet opened, and the packs waiting behind the one a
// seat holds.
func (d *Draft) packTargets() []PackTarget {
	var out []PackTarget
	for r := d.round; r < len(d.unopened); r++ {
		for s := range d.unopened[r] {
			if len(d.unopened[r][s]) == 0 {
				continue
			}
			out = append(out, PackTarget{ID: "u:" + strconv.Itoa(r) + ":" + strconv.Itoa(s),
				Label: d.seats[s].Name + "'s unopened pack for round " + strconv.Itoa(r+1)})
		}
	}
	for i, s := range d.seats {
		for k := range s.queue {
			out = append(out, PackTarget{ID: "q:" + strconv.Itoa(i) + ":" + strconv.Itoa(k),
				Label: "A pack waiting for " + s.Name})
		}
	}
	return out
}

// packByTarget is the cards of a pack target, nil for none.
func (d *Draft) packByTarget(id string) []Card {
	if !slices.ContainsFunc(d.packTargets(), func(t PackTarget) bool { return t.ID == id }) {
		return nil
	}
	parts := splitColon(id)
	a, _ := strconv.Atoi(parts[1])
	b, _ := strconv.Atoi(parts[2])
	if parts[0] == "u" {
		return d.unopened[a][b]
	}
	return d.seats[a].queue[b].cards
}

func splitColon(s string) []string {
	var out []string
	start := 0
	for i := range len(s) {
		if s[i] == ':' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

// LookAction is a face-up card turned face down to look: Illusionary
// Informant names a seat, Whispergear Sneak a pack target.
type LookAction struct {
	Card string
	Seat int
	Pack string
}

// Look carries out Illusionary Informant ("During the draft, you may turn
// this card face down. If you do, look at the next card drafted by a
// player of your choice.") or Whispergear Sneak ("... look at any
// unopened booster pack in the draft or any booster pack not being looked
// at by another player.").
func (d *Draft) Look(seatID uuid.UUID, a LookAction, _ time.Time) error {
	if d.state != StatePicking {
		return ErrBadLook
	}
	i, s := d.seat(seatID)
	if s == nil {
		return ErrNoSuchSeat
	}
	k := slices.IndexFunc(s.picks, func(c Card) bool { return c.ID == a.Card })
	if k < 0 || !s.faceUp[a.Card] {
		return ErrBadLook
	}
	t, _ := textOf(s.picks[k])
	switch t.look {
	case lookNextBySeat:
		if a.Seat < 0 || a.Seat >= len(d.seats) {
			return ErrBadLook
		}
		d.watches = append(d.watches, &watch{watcher: i, why: t.name, seat: a.Seat})
	case lookAtPack:
		pack := d.packByTarget(a.Pack)
		if pack == nil {
			return ErrBadLook
		}
		cp := make([]Card, len(pack))
		for j, c := range pack {
			c.Rating = nil
			cp[j] = c
		}
		s.seen = append(s.seen, Seen{Why: t.name, By: -1, Pack: cp})
	default:
		return ErrBadLook
	}
	delete(s.faceUp, a.Card)
	d.seq++
	return nil
}

// lookActionsOf is the viewer's face-up cards it may turn face down to
// look, any time during the picks.
func (d *Draft) lookActionsOf(s *Seat) []ActionView {
	var out []ActionView
	for _, c := range s.picks {
		t, ok := textOf(c)
		if !ok || !s.faceUp[c.ID] {
			continue
		}
		switch t.look {
		case lookNextBySeat:
			out = append(out, ActionView{Card: c.ID, Name: t.name, Text: "Turn this card face down and look at the next card drafted by a player you choose."})
		case lookAtPack:
			out = append(out, ActionView{Card: c.ID, Name: t.name, Text: "Turn this card face down and look at an unopened pack or a pack nobody is looking at."})
		}
	}
	return out
}

// Seen is what a seat has looked at with these cards.
func (d *Draft) SeenBy(seat int) []Seen {
	if seat < 0 || seat >= len(d.seats) {
		return nil
	}
	return append([]Seen(nil), d.seats[seat].seen...)
}

// lookAbility is a card's text that looks at what others draft or hold.
type lookAbility int

const (
	_ lookAbility = iota // the zero value looks at nothing
	// lookNextFromPack: "You may look at the next card drafted from this
	// booster pack." (Cogwork Spy)
	lookNextFromPack
	// guessNextFromPack: "The next time a player drafts a card from this
	// booster pack, guess that card's name. Then that player reveals the
	// drafted card." (Spire Phantasm)
	guessNextFromPack
	// lookNextBySeat: Illusionary Informant's face-down look.
	lookNextBySeat
	// lookAtPack: Whispergear Sneak's face-down look.
	lookAtPack
)
