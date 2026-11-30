package draft

import (
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Colours chosen as a card is drafted (#6102, ADR 0227 as amended, §9):
// Regicide and Paliano, the High City.
//
//	"Reveal this card as you draft it. The player to your right chooses a
//	 color, you choose another color, then the player to your left
//	 chooses a third color."
//
// The three choices are a chain of prompts, one open at a time, asked of
// the seat to the drafter's right (the next lower seat number, CR 905.1b's
// sides), the drafter, then the seat to its left. Each colour chosen is
// noted for the card's drafter at once (game.DraftNoteColor, CR 905.2b).
// The prompts do not hold up the picks: CR 905.2a gives a draft no
// priority, and a choice is made beside the picking. A bot answers at
// once; a person has until the end of the next pick step, after which the
// bot's rule answers for them, as the pick timer does for a pick.

// wubrg is the five colours in their order.
var wubrg = []string{"W", "U", "B", "R", "G"}

// colorChain is one card's three colour choices.
type colorChain struct {
	id      int
	card    string
	drafter int
	// choosers is the seats that choose, in order; next indexes it.
	choosers []int
	next     int
	chosen   []string
	// step is the pick step the open choice was asked in.
	step int
}

// draftColorState is the part of a draft this file owns.
type draftColorState struct {
	chains   []*colorChain
	chainSeq int
	// steps counts pick steps, for a choice's deadline.
	steps int
}

// PromptView is a colour the viewer is asked to choose (#6102): which
// prompt, for which card and drafter, and the colours left to choose from.
type PromptView struct {
	ID      int      `json:"id"`
	Card    string   `json:"card"`
	For     int      `json:"for"`
	Chosen  []string `json:"chosen,omitempty"`
	Options []string `json:"options"`
}

// Errors a colour choice is refused with.
var ErrBadChoice = errors.New("draft: that is not a choice this seat can make")

// startColorChain asks for the three colours of a card just drafted.
func (d *Draft) startColorChain(seat int, name string) {
	n := len(d.seats)
	right := ((seat-1)%n + n) % n
	left := (seat + 1) % n
	d.chainSeq++
	d.chains = append(d.chains, &colorChain{
		id: d.chainSeq, card: name, drafter: seat,
		choosers: []int{right, seat, left}, step: d.steps,
	})
	d.seq++
}

// open is the chain's chooser now, -1 once all three have chosen.
func (c *colorChain) open() int {
	if c.next >= len(c.choosers) {
		return -1
	}
	return c.choosers[c.next]
}

func (c *colorChain) options() []string {
	var out []string
	for _, col := range wubrg {
		if !slices.Contains(c.chosen, col) {
			out = append(out, col)
		}
	}
	return out
}

// choose records one colour and notes it for the drafter.
func (d *Draft) choose(c *colorChain, color string) {
	c.chosen = append(c.chosen, color)
	c.next++
	c.step = d.steps
	s := d.seats[c.drafter]
	s.notes = append(s.notes, game.DraftNote{Card: c.card, Kind: game.DraftNoteColor, Values: []string{color}})
	d.seq++
}

// ChooseColor answers a colour prompt for the seat it is asked of.
func (d *Draft) ChooseColor(seatID uuid.UUID, prompt int, color string, now time.Time) error {
	i, s := d.seat(seatID)
	if s == nil {
		return ErrNoSuchSeat
	}
	for _, c := range d.chains {
		if c.id != prompt {
			continue
		}
		if c.open() != i || !slices.Contains(c.options(), color) {
			return ErrBadChoice
		}
		d.choose(c, color)
		d.settleColors(false)
		return nil
	}
	return ErrBadChoice
}

// botColor is the colour a seat chooses when a bot chooses for it: the
// drafter its own most-drafted colour still open, another seat the
// open colour the drafter has drafted least of (a colour that helps it
// least), first in WUBRG order on a tie.
func (d *Draft) botColor(c *colorChain) string {
	count := map[string]int{}
	for _, card := range d.seats[c.drafter].picks {
		for _, col := range card.Colors {
			count[col]++
		}
	}
	opts := c.options()
	best := opts[0]
	for _, col := range opts[1:] {
		if c.open() == c.drafter {
			if count[col] > count[best] {
				best = col
			}
		} else if count[col] < count[best] {
			best = col
		}
	}
	return best
}

// settleColors answers every open choice a bot seat owes, and, with
// force (or once a person's choice has been open a whole pick step), a
// person's too.
func (d *Draft) settleColors(force bool) {
	for changed := true; changed; {
		changed = false
		for _, c := range d.chains {
			who := c.open()
			if who < 0 {
				continue
			}
			if force || d.seats[who].Bot || d.steps > c.step+1 {
				d.choose(c, d.botColor(c))
				changed = true
			}
		}
	}
}

// promptsFor is the viewer's open colour choices.
func (d *Draft) promptsFor(seat int) []PromptView {
	var out []PromptView
	for _, c := range d.chains {
		if c.open() != seat {
			continue
		}
		out = append(out, PromptView{ID: c.id, Card: c.card, For: c.drafter,
			Chosen: append([]string(nil), c.chosen...), Options: c.options()})
	}
	return out
}
