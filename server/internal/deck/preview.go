package deck

import (
	"fmt"
	"time"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// preview.go words the refusal of a spoiled card: one Scryfall lists
// before its set is out. Until the release date Scryfall marks such a
// card not_legal in every format, so an ordinary table refuses it like
// an Un card. The player is told the real reason (the card is not out
// yet) and the way to play it now, a Casual table (seam S7-32), which
// accepts any card (#8363).

// today is the UTC date as Scryfall writes release dates ("YYYY-MM-DD",
// which sorts as a string). A variable so a test can fix the date.
var today = func() string { return time.Now().UTC().Format("2006-01-02") }

// casualPreviewHint ends the refusal of an unreleased card.
const casualPreviewHint = "; spoiled cards can be tested now at a table with the Casual: any card option"

// unreleased reports whether c's printing is not out yet and Scryfall
// has not made it legal: a preview card. A reprint in an unreleased set
// (Crucible of Worlds in nac) keeps its legality, so it is never
// refused and never reaches here as not legal. A banned card is banned,
// not early.
func unreleased(c cards.Card, legal string) bool {
	if legal == "legal" || legal == "banned" || legal == "restricted" {
		return false
	}
	return c.ReleasedAt != "" && c.ReleasedAt > today()
}

// notLegalMessage is a card-pool refusal at a table without the Casual
// option: the card is not legal in format, with status legal. An
// unreleased card says so and when it comes out.
func notLegalMessage(c cards.Card, format, legal string) string {
	if unreleased(c, legal) {
		return fmt.Sprintf("%q is not released yet (it comes out %s), so it is not legal in %s%s",
			c.Name, c.ReleasedAt, formatWord(format), casualPreviewHint)
	}
	why := "not legal"
	if legal == "banned" {
		why = "banned"
	}
	return fmt.Sprintf("%q is %s in %s: take it out%s", c.Name, why, formatWord(format), casualHint)
}
