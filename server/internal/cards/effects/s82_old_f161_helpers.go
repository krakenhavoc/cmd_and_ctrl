package effects

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f161_helpers.go — vocabulary over a card's PRINTING (S7-10) and
// NAME for the Unhinged cards of S82 batch f161 (#6479).

// PermanentNameHasWords matches a card whose name has exactly n words: runs
// of characters between spaces ("Double Header" is two; "Fire // Ice" is
// three).
func PermanentNameHasWords(n int) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return len(strings.Fields(c.Effective().Name)) == n
	}
}

// ControlsPermanentsSharingAnArtist reports whether `controller` controls at
// least n permanents, each accepted by match, that share one artist
// (game.PrintedFacts, S7-10; case ignored). A permanent with no printing
// has no artist and shares none.
func ControlsPermanentsSharingAnArtist(g *game.Game, controller uuid.UUID, n int, match func(c *game.Card) bool) bool {
	if g == nil || g.Battlefield == nil {
		return false
	}
	byArtist := map[string]int{}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != controller || (match != nil && !match(c)) {
			continue
		}
		if a := strings.ToLower(c.PrintedArtist()); a != "" {
			byArtist[a]++
			if byArtist[a] >= n {
				return true
			}
		}
	}
	return false
}

// CollectorNumberValue is the number a printing's collector number starts
// with ("104★" is 104, "12a" is 12), and false for a card with no printing
// or a collector number that starts with no digit.
func CollectorNumberValue(c *game.Card) (int, bool) {
	p := c.Facts()
	if p == nil {
		return 0, false
	}
	digits := strings.TrimLeftFunc(p.CollectorNumber, unicode.IsSpace)
	end := 0
	for end < len(digits) && digits[end] >= '0' && digits[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0, false
	}
	n, err := strconv.Atoi(digits[:end])
	return n, err == nil
}
