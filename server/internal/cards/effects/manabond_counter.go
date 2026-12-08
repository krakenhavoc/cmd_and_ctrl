package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// manabond_counter.go — the manabond counter (Wrath of Sod, S82 GAP10 seam
// S10-13 on owner answer Q27 (a), #6479): "They lose all other abilities and
// become lands with '{T}: Add one mana of this card's color.'"
//
// The counter's effect, for as long as the permanent has one (Q27 (a)):
//
//   - layer 4: it is a land and no other card type, with no subtypes (CR
//     205.1a: "become lands" replaces its card types, and the creature types
//     go with the creature type), and it loses all its abilities;
//   - layer 6: it has "{T}: Add one mana of this card's color", read as the
//     owner adopted: a permanent of several colours adds one mana of any one
//     of them, and a colourless one adds {C}. The colour is the permanent's
//     as it is now (a land keeps its colours: CR 205.1a changes types only).
//
// A land with a {T} ability is not a creature, so summoning sickness does not
// stop it (CR 302.6).

// CounterManabond is the manabond counter's kind.
const CounterManabond = "manabond"

// manabondGrantKey is the bundle the counter grants. An on-disk key.
const manabondGrantKey = "counter/manabond-mana"

// RegisterManabondCounter files the manabond counter's effects. The card
// that puts the counter calls it from its init (Wrath of Sod), once.
func RegisterManabondCounter() {
	RegisterCounterStatics(CounterManabond, []game.StaticAbility{
		{
			Label:            "A permanent with a manabond counter is a land and loses all other abilities.",
			Layer:            game.Layer4Type,
			RemovesAbilities: true,
			AppliesTo:        ThisPermanentOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Types = []string{"Land"}
				c.SetSubtypes(nil)
			},
		},
		func() game.StaticAbility {
			ab := Labelled(GrantAbilities(ThisPermanentOnly, manabondGrantKey),
				"A permanent with a manabond counter has \"{T}: Add one mana of this card's color.\"")
			ab.ContinuesAfterRemoval = true
			return ab
		}(),
	}, []AbilityGrant{{
		Key: manabondGrantKey,
		Mana: []ManaAbility{{
			Cost:         ManaAbilityCost{Tap: true},
			Label:        "{T}: Add one mana of this card's color.",
			ProducedFunc: manabondProduced,
		}},
		Text: "{T}: Add one mana of this card's color.",
	}})
}

// manabondProduced is one mana of the permanent's colour: any one of its
// colours, or {C} for a colourless one (Q27 (a)).
func manabondProduced(g *game.Game, _, source uuid.UUID) string {
	c, ok := g.LookupCardForEffect(source)
	if !ok {
		return ""
	}
	have := map[string]bool{}
	for _, col := range c.EffectiveColors() {
		have[strings.ToUpper(col)] = true
	}
	var cols []string
	for _, col := range []string{"W", "U", "B", "R", "G"} {
		if have[col] {
			cols = append(cols, col)
		}
	}
	if len(cols) == 0 {
		return "{C}"
	}
	return "{" + strings.Join(cols, "|") + "}"
}
