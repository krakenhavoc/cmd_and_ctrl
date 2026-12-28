package protocol

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// face_up_view.go is the controller's peek at its own face-down
// permanent (#8172, CR 708.5; owner decision of 2026-12-25).
//
// The object on the battlefield is the public CR 708.2 body, a nameless
// 2/2, for every viewer, its controller included: that is what it IS
// until it turns face up. But CR 708.5 lets the controller look at the
// card underneath, and the human client already shows them its art.
// FaceUpView is the rest of that look, so a seat that reads the view
// rather than the art (the bot seat, the agent seat) knows what the
// flip would make.

// FaceUpView is the printed card under a face-down permanent.
type FaceUpView struct {
	Name      string   `json:"name"`
	TypeLine  string   `json:"type_line,omitempty"`
	Colors    []string `json:"colors,omitempty"`
	Power     int      `json:"power,omitempty"`
	Toughness int      `json:"toughness,omitempty"`
	// Abilities are its printed keywords, in the shape of
	// CardView.Abilities ("flying", "trample").
	Abilities []string `json:"abilities,omitempty"`
	// VariableToughness is Card.VariableToughness: the printed
	// toughness is not a number ("*", "1+*"), and Toughness is the
	// importer's 0 stand-in for it (#8989). Without it a reader can't
	// tell a Tarmogoyf from a Walking Ballista, whose 0 is real and
	// dies to CR 704.5f the moment it turns face up.
	VariableToughness bool `json:"variable_toughness,omitempty"`
}

// viewOfFaceUp is c's FaceUpView, or nil when c is not a face-down
// permanent.
func viewOfFaceUp(c *game.Card) *FaceUpView {
	ch, ok := game.FaceUpPrintedOf(c)
	if !ok {
		return nil
	}
	return &FaceUpView{
		Name:      c.Name,
		TypeLine:  c.TypeLine,
		Colors:    slices.Clone(ch.Colors),
		Power:     ch.Power,
		Toughness: ch.Toughness,
		Abilities: slices.Clone(ch.Abilities),

		VariableToughness: c.VariableToughness,
	}
}

// stampFaceUpFor promotes each face-down permanent's FaceUpView onto
// the wire for the viewer who controls it, or who controls that
// player (ADR 0166, CR 723.4: they see what that player sees), and
// clears it for everybody else. The admin ("") and a spectator control
// nothing, and a look grant (#5251) shows a card's face to a seat
// without making it that seat's own, so neither gets it.
//
// z is the filter's own copy (redactZone made its slice), so it is
// written in place.
func stampFaceUpFor(z ZoneView, viewerID string, controlled []string) ZoneView {
	for i := range z.Cards {
		c := &z.Cards[i]
		up := c.faceUp
		c.faceUp = nil
		c.FaceUp = nil
		if up == nil || !c.FaceVisible || viewerID == "" || viewerID == SpectatorViewerID {
			continue
		}
		if c.Controller == viewerID || slices.Contains(controlled, c.Controller) {
			c.FaceUp = up
		}
	}
	return z
}
