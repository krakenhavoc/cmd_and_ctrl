package effects

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// theros_gods.go — the Theros God clause, "As long as your devotion to
// <colour> is less than five, <this> isn't a creature." (CR 700.5,
// CR 205.1a), as one shared static.
//
// A layer-4 type-changing static on the God itself, re-read on every
// layer recompute, so the God turns on and off with the board and no
// bookkeeping. While it is off the God is an enchantment and nothing
// else: it loses the creature type and, with it, its creature types
// (notACreature).
//
// The Gods written before this file (Thassa, God of the Sea; Heliod,
// Sun-Crowned; Thassa, Deep-Dwelling) carry the same body inline; a
// new God calls this instead.
//
// Append-only.

// godUnlessDevotion is the God clause for `color` ("B", "U", …).
func GodUnlessDevotion(color string) game.StaticAbility {
	return game.StaticAbility{
		Label: "Isn't a creature unless your devotion to " + colorWords([]string{color}) + " is 5 or more.",
		Layer: game.Layer4Type,
		// #6659: what the card's purpose says of the gate.
		DevotionGateColors:    color,
		DevotionGateThreshold: 5,
		// It applies to the God alone (#8383).
		SelfOnly: true,
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			// The colour is a word of the God's text (CR 612.2).
			return target.InstanceID == source.InstanceID &&
				DevotionTo(g, source.Controller, source.TextColor(color)) < 5
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			NotACreature(c)
		},
	}
}

// devotionToColors is CR 700.5's two-colour devotion, "your devotion to
// black and red": the number of mana symbols among the mana costs of
// permanents `controller` controls that are any of `colors`. A hybrid
// symbol of both ({B/R}) is one symbol, not one per colour, which is
// the difference from adding devotionTo(B) and devotionTo(R).
//
// A face-down permanent counts nothing. CR 708.2a gives it no mana cost,
// but Card.ManaCost still holds the cost of the card it hides, so
// reading that would count the hidden card's symbols (#4761): the
// wrong devotion, and a way for the table to learn the colours of the
// card from what a Gray Merchant drains or whether a God is a creature.
func DevotionToColors(g *game.Game, controller uuid.UUID, colors ...string) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller != controller || c.FaceDownIsPermanent() {
			continue
		}
		cost, err := game.ParseCost(c.ManaCost)
		if err != nil {
			continue
		}
		for _, req := range cost.Required {
			if SymbolIsAnyColor(req.Options, colors) {
				n++
			}
		}
	}
	return n + DevotionBonusFor(g, controller)
}

func SymbolIsAnyColor(options, colors []string) bool {
	for _, opt := range options {
		for _, col := range colors {
			if opt == col {
				return true
			}
		}
	}
	return false
}

// godUnlessDevotionToColors is the God clause for "As long as your
// devotion to <colour> and <colour> is less than <threshold>, <this>
// isn't a creature" (Mogis, God of Slaughter: black and red, seven).
//
// Every two-colour God prints seven, so the threshold is always 7 today;
// it stays a parameter because it is the printed number, read at the call
// site next to the colours it belongs to (unparam notices at the fourth
// caller).
//
//nolint:unparam // the printed threshold, kept at the call site
func GodUnlessDevotionToColors(threshold int, colors ...string) game.StaticAbility {
	return game.StaticAbility{
		Label: fmt.Sprintf("Isn't a creature unless your devotion to %s is %d or more.", colorWords(colors), threshold),
		Layer: game.Layer4Type,
		// #6659: what the card's purpose says of the gate.
		DevotionGateColors:    strings.Join(colors, ""),
		DevotionGateThreshold: threshold,
		// It applies to the God alone (#8383).
		SelfOnly: true,
		AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
			if target.InstanceID != source.InstanceID {
				return false
			}
			now := make([]string, len(colors))
			for i, col := range colors {
				now[i] = source.TextColor(col)
			}
			return DevotionToColors(g, source.Controller, now...) < threshold
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			NotACreature(c)
		},
	}
}
