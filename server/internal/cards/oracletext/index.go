package oracletext

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// FromIndex answers with a card's printed faces from a Scryfall index:
// the source the live server installs (#3830), and the one an arena or
// strength run installs when it loads a dump (#6752), so a bot seat
// there reads the same view a live seat does.
func FromIndex(idx *cards.Index) Source {
	return func(id uuid.UUID) (Card, bool) {
		c, ok := idx.FindByOracleID(id)
		if !ok {
			return Card{}, false
		}
		out := Card{Name: c.Name}
		if len(c.CardFaces) == 0 {
			out.Faces = []Face{{Name: c.Name, Text: c.OracleText}}
		}
		for _, f := range c.CardFaces {
			out.Faces = append(out.Faces, Face{Name: f.Name, Text: f.OracleText})
		}
		return out, true
	}
}
