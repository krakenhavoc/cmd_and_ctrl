package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// color_keep.go — Config.PriceColorKeep (data57, #7696): Selective
// Obliteration's "Each player chooses a color. Then exile each permanent
// unless it's colorless or it's only the color its controller chose."
// Each player's choose_color prompt is declared ColorForBenefit, and
// colorChoiceValue's benefit arm prices it as Heraldic Banner's anthem:
// the hand's colour need leads and the board share (which counts a
// multicoloured permanent under every colour it has) only breaks ties.
// data57's seed 7800205, turn 5: a seat holding Fandaniel, Telophoroi
// Ascian 9/10 (mono-black) and Hazel of the Rootbloom (B/G, exiled
// whatever it names) named green for the green cards in its hand and
// lost Fandaniel.
//
// With the switch on, a benefit colour prompt whose source is a resolving
// partial exile or destroy sweep of all permanents (Selective
// Obliteration's declared Sweep{all_permanents, exile, Partial}) is
// priced by what it keeps: the board value of the bot's own permanents
// whose colours are exactly that one colour. Colourless permanents
// survive under every answer, and multicoloured ones under none, so
// neither moves the pick. The hand's need is a tie-break below any
// permanent, for a board with nothing to keep.

// colorKeepHandShare scales colorWanted (1 + 0.1 per pip) under the
// value of the smallest permanent, so the hand only breaks ties.
const colorKeepHandShare = 0.01

// colorKeepValue prices one colour of a "keep only this colour" sweep's
// prompt. ok is false with the switch off or for any other prompt.
func (p *Policy) colorKeepValue(st *state, ch *protocol.PendingChoiceView, purpose, color string) (float64, bool) {
	if !p.cfg.PriceColorKeep || ch == nil || purpose != colorForBenefit || ch.Chooser != st.me {
		return 0, false
	}
	if !keepsOnlyChosenColor(st.colorKeepSource(ch.Source)) {
		return 0, false
	}
	var keep float64
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || len(c.Colors) != 1 || c.Colors[0] != color {
			continue
		}
		keep += st.permanentValue(c)
	}
	return keep + colorKeepHandShare*st.colorWanted(color), true
}

// keepsOnlyChosenColor reports whether a stack card is a partial sweep
// of every permanent that removes them for good (exile or destroy): the
// shape whose benefit colour names the survivors. A bounce (Dromar, the
// Banisher) is not one.
func keepsOnlyChosenColor(c *protocol.CardView) bool {
	if c == nil || c.Purpose == nil || c.Purpose.Sweep == nil {
		return false
	}
	s := c.Purpose.Sweep
	return s.Partial && s.Matches == "all_permanents" && (s.How == "exile" || s.How == "destroy")
}

// colorKeepSource is the card on the stack with this instance ID, or nil.
func (st *state) colorKeepSource(id string) *protocol.CardView {
	if id == "" {
		return nil
	}
	for i := range st.view.Stack.Cards {
		if st.view.Stack.Cards[i].InstanceID == id {
			return &st.view.Stack.Cards[i]
		}
	}
	return nil
}
