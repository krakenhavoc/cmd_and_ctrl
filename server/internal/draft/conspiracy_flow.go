package draft

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// Draft-time text that changes how a seat drafts (#6102, ADR 0227 as
// amended, §8): drafting more than one card from a pack, passing a pack
// without drafting from it, drafting at random, adding a booster pack to
// the draft, and the last card of each pack going to a Canal Dredger.
//
// CR 905.1a's draft has one pack in front of each seat; these cards break
// that. A seat therefore holds a queue of packs behind the one it is
// drafting from: Lore Seeker's added pack goes in front of it, a pack a
// Canal Dredger is passed joins it, and the step goes on until every
// pack and queue is empty.

// flowAbility is a face-up card's use that changes the pick itself.
type flowAbility int

const (
	flowNothing flowAbility = iota
	// flowExtraPutBack: "As you draft a card, you may draft an additional
	// card from that booster pack. If you do, put this card into that
	// booster pack." (Cogwork Librarian)
	flowExtraPutBack
	// flowExtraSkipNext: "As you draft a card, you may draft an additional
	// card from that booster pack. If you do, turn this card face down,
	// then pass the next booster pack without drafting a card from it."
	// (Leovold's Operative)
	flowExtraSkipNext
	// flowWholePack: "Instead of drafting a card from a booster pack, you
	// may draft each card in that booster pack, one at a time. If you do,
	// turn this card face down and you can't draft cards for the rest of
	// this draft round." (Agent of Acquisitions)
	flowWholePack
)

// heldPack is a pack waiting in a seat's queue, and the seat that passed
// it (-1 for one nobody passed: an added pack).
type heldPack struct {
	cards []Card
	from  int
}

// seatFlowState is the part of a seat this file owns.
type seatFlowState struct {
	// queue is the packs waiting behind the one the seat holds.
	queue []heldPack
	// skip is how many packs the seat passes without drafting from them
	// (Leovold's Operative).
	skip int
	// roundOver: the seat can't draft cards for the rest of this round
	// (Agent of Acquisitions).
	roundOver bool
	// looking is the pack the seat passed this step without drafting from
	// it: it may look at it.
	looking []Card
	// randomLeft is, for each face-up Archdemon of Paliano by ID, how many
	// cards the seat must still draft at random.
	randomLeft map[string]int
	// dredger: the seat drafted a card named Canal Dredger.
	dredger bool
}

// draftFlowState is the part of a draft this file owns.
type draftFlowState struct {
	// src makes Lore Seeker's added packs.
	src Source
	// added counts the packs added to the draft.
	added int
}

// PickOptions is a pick and everything the seat does with it.
type PickOptions struct {
	// Cards is the cards taken, by ID. Empty for a random pick.
	Cards []string
	// Use is the face-up cards used as the seat drafts (CR 905.2c).
	Use []string
	// AddPack: after drafting a Lore Seeker, add a booster pack to the
	// draft.
	AddPack bool
	// Random: the seat must draft at random (Archdemon of Paliano), and
	// does so.
	Random bool
	// Guess is Spire Phantasm's guess, a card of the pack the pick leaves
	// (conspiracy_look.go). Absent, the guess is made for the seat.
	Guess string
}

// PickWith is a pick with options. A seat drafting at random must say so
// (Random) and names no cards; the cards are chosen at random from the
// pack, and a face-up card it uses is used only if it fits them.
func (d *Draft) PickWith(seatID uuid.UUID, o PickOptions, now time.Time) error {
	if d.state != StatePicking {
		return ErrNotPicking
	}
	i, s := d.seat(seatID)
	if s == nil {
		return ErrNoSuchSeat
	}
	if err := d.applyWith(i, s, o); err != nil {
		return err
	}
	d.advance(now)
	return nil
}

// mustDraftAtRandom: a face-up Archdemon of Paliano still has cards to
// draft at random.
func mustDraftAtRandom(s *Seat) bool {
	for id, n := range s.randomLeft {
		if n > 0 && s.faceUp[id] {
			return true
		}
	}
	return false
}

// randomCards is `n` cards of the seat's pack chosen at random, as a
// function of the draft's seed and where the pick falls.
func (d *Draft) randomCards(seat int, s *Seat, n int) []string {
	rng := rand.New(rand.NewPCG(d.cfg.Seed, randomPickStream^uint64(d.round<<20|d.pick<<8|seat)))
	order := rng.Perm(len(s.pack))
	out := make([]string, 0, n)
	for _, k := range order[:min(n, len(order))] {
		out = append(out, s.pack[k].ID)
	}
	return out
}

// randomPickStream is the PCG stream Archdemon's random picks are drawn on.
const randomPickStream = 0x6102

// addedPackStream is the stream Lore Seeker's packs are drawn on.
const addedPackStream = 0x6103

// splitUses separates the face-up cards that change the pick (flow) from
// those used on a card of it (conspiracy.go's planUses).
func (d *Draft) splitUses(s *Seat, uses []string) (flow []string, card []string, err error) {
	seen := map[string]bool{}
	for _, id := range uses {
		if seen[id] {
			return nil, nil, fmt.Errorf("%w: %s is used twice", ErrBadPick, id)
		}
		seen[id] = true
		k := slices.IndexFunc(s.picks, func(c Card) bool { return c.ID == id })
		if k >= 0 {
			if t, ok := textOf(s.picks[k]); ok && t.flow != flowNothing {
				if !s.faceUp[id] {
					return nil, nil, fmt.Errorf("%w: %s is face down", ErrBadPick, id)
				}
				flow = append(flow, id)
				continue
			}
		}
		card = append(card, id)
	}
	return flow, card, nil
}

// applyWith is a pick with its options: how many cards it takes, which
// face-up cards change it, and what follows (a card put back, a pack to
// skip, the round over, a pack added, random picks counted down).
func (d *Draft) applyWith(seat int, s *Seat, o PickOptions) error {
	if s.picked {
		return ErrAlreadyPick
	}
	flow, cardUses, err := d.splitUses(s, o.Use)
	if err != nil {
		return err
	}
	random := mustDraftAtRandom(s)
	if random != o.Random {
		if random {
			return fmt.Errorf("%w: this seat must draft at random", ErrBadPick)
		}
		return fmt.Errorf("%w: this seat does not draft at random", ErrBadPick)
	}
	want := d.take(len(s.pack))
	whole := false
	var extras []string
	for _, id := range flow {
		k := slices.IndexFunc(s.picks, func(c Card) bool { return c.ID == id })
		t, _ := textOf(s.picks[k])
		switch t.flow {
		case flowWholePack:
			whole = true
		default:
			extras = append(extras, id)
		}
	}
	if random && len(flow) > 0 {
		return fmt.Errorf("%w: a seat drafting at random can't look at the pack to draft more of it", ErrBadPick)
	}
	if whole {
		if len(flow) > 1 {
			return fmt.Errorf("%w: drafting the whole pack takes every card already", ErrBadPick)
		}
		want = len(s.pack)
	} else {
		want += len(extras)
		if want > len(s.pack) {
			return fmt.Errorf("%w: the pack has %d cards, this pick takes %d", ErrBadPick, len(s.pack), want)
		}
	}
	ids := o.Cards
	if random {
		if len(ids) != 0 {
			return fmt.Errorf("%w: a random pick names no cards", ErrBadPick)
		}
		ids = d.randomCards(seat, s, want)
		// A use that does not fit the random cards is not made: the seat
		// could not see them when it chose.
		var fitting []string
		for _, u := range cardUses {
			if plan, err := d.planUses(s, cardsByID(s.pack, ids), []string{u}); err == nil && len(plan) == 1 {
				fitting = append(fitting, u)
			}
		}
		cardUses = fitting
	}
	if o.Guess != "" && (slices.Contains(ids, o.Guess) || !slices.ContainsFunc(s.pack, func(c Card) bool { return c.ID == o.Guess })) {
		return fmt.Errorf("%w: the guess is not a card left in the pack", ErrBadPick)
	}
	if err := d.takeCards(s, ids, cardUses, want); err != nil {
		return err
	}
	// What follows the pick.
	for _, id := range flow {
		k := slices.IndexFunc(s.picks, func(c Card) bool { return c.ID == id })
		if k < 0 {
			continue
		}
		c := s.picks[k]
		t, _ := textOf(c)
		delete(s.faceUp, id)
		switch t.flow {
		case flowExtraPutBack:
			// Out of the pile and into the pack it drafted from, which is
			// passed on (CR 905.2c: it leaves the drafted cards pile).
			s.picks = append(s.picks[:k], s.picks[k+1:]...)
			s.rest = append(s.rest, c)
		case flowExtraSkipNext:
			s.skip++
		case flowWholePack:
			s.roundOver = true
		}
	}
	if random {
		for id, n := range s.randomLeft {
			if !s.faceUp[id] || n <= 0 {
				continue
			}
			n -= len(ids)
			s.randomLeft[id] = max(n, 0)
			if n <= 0 {
				// "After you draft three cards this way, turn this card
				// face down."
				delete(s.faceUp, id)
			}
		}
	}
	if o.AddPack {
		for _, c := range cardsByID(s.picks, ids) {
			if t, ok := textOf(c); ok && t.addsPack {
				d.addPack(s)
			}
		}
	}
	d.afterPickLook(seat, s, o.Guess)
	d.seq++
	return nil
}

func cardsByID(from []Card, ids []string) []Card {
	var out []Card
	for _, id := range ids {
		for _, c := range from {
			if c.ID == id {
				out = append(out, c)
			}
		}
	}
	return out
}

// addPack is Lore Seeker: "After you draft this card, you may add a
// booster pack to the draft. (Your next pick is from that booster pack.
// Pass it to the next player and it's drafted this draft round.)" The
// pack is drawn from the draft's own source, on its own stream, and goes
// to the front of the seat's queue. A source that cannot make one adds
// nothing.
func (d *Draft) addPack(s *Seat) {
	if d.src == nil {
		return
	}
	d.added++
	rng := rand.New(rand.NewPCG(d.cfg.Seed, addedPackStream+uint64(d.added)))
	pack, err := d.src.Pack(rng)
	if err != nil || len(pack) == 0 {
		return
	}
	for i := range pack {
		pack[i].ID = "a" + strconv.Itoa(d.added) + "." + strconv.Itoa(i+1)
	}
	s.queue = append([]heldPack{{cards: pack, from: -1}}, s.queue...)
}

// receive gives a seat the next pack of its queue if it holds none, and
// passes it on without drafting when the seat owes that (Leovold's
// Operative) or can't draft this round (Agent of Acquisitions).
func (d *Draft) receive(s *Seat) {
	s.looking = nil
	if len(s.pack) == 0 && len(s.queue) > 0 {
		h := s.queue[0]
		s.queue = s.queue[1:]
		s.pack, s.from = h.cards, h.from
	}
	if len(s.pack) == 0 {
		return
	}
	if s.skip > 0 || s.roundOver {
		if s.skip > 0 {
			s.skip--
		}
		s.looking = s.pack
		s.rest, s.pack, s.picked = s.pack, nil, true
	}
}

// dredgerFor is where the last card of a pack goes (Canal Dredger: "Each
// player passes the last card from each booster pack to a player who
// drafted a card named Canal Dredger."): the first seat that drafted one,
// counting from the seat it would have gone to, in the passing direction.
// -1 when nobody did.
func (d *Draft) dredgerFor(to, step int) int {
	n := len(d.seats)
	for k := range n {
		i := ((to+k*step)%n + n) % n
		if d.seats[i].dredger {
			return i
		}
	}
	return -1
}

// Queued is how many packs wait behind the one a seat holds.
func (d *Draft) Queued(seat int) int {
	if seat < 0 || seat >= len(d.seats) {
		return 0
	}
	return len(d.seats[seat].queue)
}

// flowAbilityText is each flow ability as the pick screen offers it.
var flowAbilityText = map[flowAbility]string{
	flowExtraPutBack:  "Draft an additional card from this pack, then put this card into the pack.",
	flowExtraSkipNext: "Draft an additional card from this pack, turn this card face down, then pass the next pack without drafting from it.",
	flowWholePack:     "Draft every card in this pack, turn this card face down, and draft nothing more this round.",
}

// botFlowPick is a bot's pick with its flow cards: it always adds the
// pack a Lore Seeker offers, takes a whole pack of ten or more with Agent
// of Acquisitions, and takes an extra card with Cogwork Librarian or
// Leovold's Operative in the first four picks of a round.
func (d *Draft) botFlowPick(seat int, s *Seat, ids []string) PickOptions {
	o := PickOptions{Cards: ids, Use: d.botUses(s, ids), AddPack: true}
	for _, a := range d.actionsOf(s) {
		switch {
		case a.WholePack && len(s.pack) >= 10:
			all := make([]string, 0, len(s.pack))
			for _, c := range s.pack {
				all = append(all, c.ID)
			}
			return PickOptions{Cards: all, Use: []string{a.Card}, AddPack: true}
		case a.Extra > 0 && d.pick <= 4 && len(s.pack) > len(o.Cards):
			var restPack []Card
			for _, c := range s.pack {
				if !slices.Contains(o.Cards, c.ID) {
					restPack = append(restPack, c)
				}
			}
			more := d.picker.Pick(PickRequest{Pack: restPack, Picked: append([]Card(nil), s.picks...), Mode: d.cfg.Mode,
				Take: 1, Seat: seat, Seats: len(d.seats), Round: d.round, Pick: d.pick})
			if len(more) == 1 {
				o.Cards = append(append([]string(nil), o.Cards...), more[0])
				o.Use = append(append([]string(nil), o.Use...), a.Card)
			}
		}
	}
	return o
}
