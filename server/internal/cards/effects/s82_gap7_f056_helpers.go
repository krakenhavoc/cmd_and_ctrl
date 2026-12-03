package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f056_helpers.go — shared shapes of the GAP7 batch f056 cards
// (#6479). A file of its own, so concurrent batches never collide.

// EmrakulChatterfangScionToken is the token Emrakul and Chatterfang makes: a
// 1/1 green Eldrazi Squirrel Scion creature with "Sacrifice this creature:
// Add {G} or {B}." The Eldrazi Scion's shape with a two-colour output, a
// template of the token catalog (ADR 0083).
func EmrakulChatterfangScionToken() game.Card {
	return TokenFromCatalog(printedEmrakulChatterfangScionToken)
}

func printedEmrakulChatterfangScionToken() TokenTemplate {
	return TokenTemplate{
		Slug: "eldrazi-squirrel-scion",
		Card: game.Card{
			Name:      "Eldrazi Squirrel Scion",
			TypeLine:  "Token Creature — Eldrazi Squirrel Scion",
			Power:     1,
			Toughness: 1,
			Colors:    []string{"G"},
		},
		Mana: []game.ManaAbilityShape{{
			SacrificeCost: true,
			Produced:      "{G|B}",
			Label:         "Sacrifice this creature: Add {G} or {B}",
		}},
		Text: "Sacrifice this creature: Add {G} or {B}.",
	}
}

// TreasuresBeyondTheFirst is how many of the Treasure tokens an instruction
// would create under `controller` are beyond the first one they create this
// turn (Dockbreacher): the Treasures that entered under them already this
// turn count against the one that is allowed.
func TreasuresBeyondTheFirst(g *game.Game, ev *game.ReplacementEvent, controller uuid.UUID) int {
	total := 0
	for _, grp := range ev.TokenGroups {
		if grp.Count > 0 && grp.Template.HasSubtype("Treasure") {
			total += grp.Count
		}
	}
	allowed := 1 - g.EnteredWithSubtypeThisTurn(controller, "Treasure")
	if allowed < 0 {
		allowed = 0
	}
	if total <= allowed {
		return 0
	}
	return total - allowed
}

// RemoveTreasures takes `n` Treasures out of the instruction, last group
// first.
func RemoveTreasures(ev *game.ReplacementEvent, n int) {
	for i := len(ev.TokenGroups) - 1; i >= 0 && n > 0; i-- {
		grp := &ev.TokenGroups[i]
		if grp.Count <= 0 || !grp.Template.HasSubtype("Treasure") {
			continue
		}
		cut := min(n, grp.Count)
		grp.Count -= cut
		n -= cut
	}
}
