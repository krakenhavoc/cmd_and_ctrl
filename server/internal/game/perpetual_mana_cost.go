package game

import (
	"fmt"
	"strconv"
	"strings"
)

// perpetual_mana_cost.go — perpetual kinds II (S82 GAP8 seam S8-01, #6479):
// "its mana cost perpetually becomes {5}" (Thought Partition) and "that card
// perpetually incorporates {1}{G}" (Guildpact Greenwalker, Lurking
// Spinecrawler, Construction Arsonist, Mapping the Maze).
//
// Both are Alchemy words the Comprehensive Rules do not define. Arena's rule
// is that a perpetual change is part of the CARD in every zone (perpetual.go),
// and its reminder text for incorporate is "its mana cost and colors are
// updated": the incorporated symbols join the card's mana cost, so its mana
// value is the new cost's (CR 202.3) and its colours are the new cost's
// (CR 105.2, CR 202.2). A set mana cost replaces the cost the same way; its
// colours follow the new cost, so a card whose cost becomes {5} is colourless
// unless something else sets a colour (Thought Partition makes it white, a
// layer-5 change applied after the cost's colour, CR 613.1e).
//
// # The record
//
// Each is a PerpetualMod like every other perpetual change, DATA on the card:
// the kind and the cost in brace notation in Mod.Text. No func, so the closure
// census does not move; Card.Perpetual is already in the snapshot, and Mod.Text
// already serialises, so the snapshot shape does not change. A restore naming a
// kind this binary does not know is refused by unknownPerpetualKeys, as any
// perpetual kind is. Mod kinds are on-disk identities: never renamed, never
// reused.
//
// # Where it is read
//
// The card's printed ManaCost stays the printed cost: a copy of the card
// copies what it prints, not what happened to it (CR 707.2), and a copy effect
// applied TO the card leaves its own perpetual change in place, exactly as the
// other perpetual kinds do. The changed cost is read through one accessor,
// Card.CurrentManaCost, at the places a mana cost decides something:
//
//   - the mana value (manaCostForValue, which every mana-value reader shares);
//   - the cast price (CastCostFor: the cost a spell is cast for);
//   - the colours, through the layer-0 baseline every zone starts from
//     (printedInputsOf), so the layer pass, the off-battlefield fold and
//     Card.EffectiveColors all agree;
//   - the card view's mana cost.
//
// Neither kind is a layer operation (modKinds lists them as rules readers):
// the layer gather and the off-battlefield fold skip them.

// ModSetManaCost is "its mana cost perpetually becomes <Text>".
const ModSetManaCost ModKind = "perpetualSetManaCost"

// ModIncorporate is "<card> perpetually incorporates <Text>".
const ModIncorporate ModKind = "perpetualIncorporate"

// SetManaCostMod is the mod for "its mana cost perpetually becomes <cost>".
func SetManaCostMod(cost string) Mod { return Mod{Kind: ModSetManaCost, Text: cost} }

// IncorporateMod is the mod for "perpetually incorporates <cost>".
func IncorporateMod(cost string) Mod { return Mod{Kind: ModIncorporate, Text: cost} }

// perpetualManaCostModProblem is why a mana-cost mod cannot be recorded, or "".
func perpetualManaCostModProblem(m Mod) string {
	if m.Kind != ModSetManaCost && m.Kind != ModIncorporate {
		return ""
	}
	if strings.TrimSpace(m.Text) == "" {
		return fmt.Sprintf("a %s mod names no mana cost", m.Kind)
	}
	if _, err := ParseCost(m.Text); err != nil {
		return fmt.Sprintf("a %s mod names unreadable mana cost %q: %v", m.Kind, m.Text, err)
	}
	return ""
}

// hasPerpetualManaCost reports whether the card carries a perpetual change to
// its mana cost.
func (c *Card) hasPerpetualManaCost() bool {
	for i := range c.Perpetual {
		if k := c.Perpetual[i].Mod.Kind; k == ModSetManaCost || k == ModIncorporate {
			return true
		}
	}
	return false
}

// CurrentManaCost is the card's mana cost after its perpetual changes to it,
// in brace notation: the printed ManaCost for a card with none.
func (c Card) CurrentManaCost() string { return perpetualManaCostOf(&c, c.ManaCost) }

// perpetualManaCostOf is `cost` (the cost the card has before its perpetual
// changes) with the card's set-cost and incorporate mods applied, in the order
// they were made.
func perpetualManaCostOf(c *Card, cost string) string {
	if len(c.Perpetual) == 0 {
		return cost
	}
	for _, p := range c.Perpetual {
		switch p.Mod.Kind {
		case ModSetManaCost:
			cost = p.Mod.Text
		case ModIncorporate:
			cost = incorporateManaCost(cost, p.Mod.Text)
		}
	}
	return cost
}

// perpetualCostColors is the card's printed colours with its perpetual mana
// cost changes applied in order: a set cost makes them the new cost's, an
// incorporate adds the incorporated symbols' colours. A card whose colour is
// defined by a characteristic-defining ability (devoid, "is colorless",
// a chosen commander colour) keeps it: the cost is not where its colour
// comes from (CR 604.3, CR 702.114a). ok is false for a card with no
// perpetual mana-cost change.
func perpetualCostColors(c *Card) (colors []string, ok bool) {
	if !c.hasPerpetualManaCost() {
		return nil, false
	}
	colors = printedColors(*c)
	if c.printsColorlessCDA() || c.commanderColorCDA() != "" {
		return colors, true
	}
	for _, p := range c.Perpetual {
		switch p.Mod.Kind {
		case ModSetManaCost:
			colors = printedColorsFromCost(p.Mod.Text)
		case ModIncorporate:
			colors = unionStrings(colors, printedColorsFromCost(p.Mod.Text))
		}
	}
	return colors, true
}

// incorporateManaCost is cost `a` with the symbols of `b` added: the generic
// numbers are summed into one, and every other symbol is kept, {X} first, then
// a's coloured symbols, then b's ("{2}{U}" incorporating "{1}{G}" is
// "{3}{U}{G}"). An empty cost incorporating "{R}" is "{R}".
func incorporateManaCost(a, b string) string {
	var xs, others []string
	generic, hasGeneric := 0, false
	for _, s := range []string{a, b} {
		for _, sym := range costSymbols(s) {
			inner := strings.Trim(sym, "{}")
			if n, err := strconv.Atoi(inner); err == nil {
				generic += n
				hasGeneric = true
				continue
			}
			switch strings.ToUpper(inner) {
			case "X", "Y", "Z":
				xs = append(xs, sym)
			default:
				others = append(others, sym)
			}
		}
	}
	var sb strings.Builder
	for _, x := range xs {
		sb.WriteString(x)
	}
	if generic > 0 || (hasGeneric && len(xs) == 0 && len(others) == 0) {
		sb.WriteString("{" + strconv.Itoa(generic) + "}")
	}
	for _, o := range others {
		sb.WriteString(o)
	}
	return sb.String()
}

// costSymbols splits a brace-notation cost into its symbols, "{2}{U/B}" into
// "{2}" and "{U/B}". Text outside braces is ignored.
func costSymbols(s string) []string {
	var out []string
	for {
		i := strings.IndexByte(s, '{')
		if i < 0 {
			return out
		}
		j := strings.IndexByte(s[i:], '}')
		if j < 0 {
			return out
		}
		out = append(out, s[i:i+j+1])
		s = s[i+j+1:]
	}
}

// perpetualChangesColors reports whether the card carries a perpetual change
// that decides its colour off the battlefield: a colour set or added (S7-04)
// or a mana cost changed (S8-01), so Card.EffectiveColors reads the folded
// baseline and not the stamped list.
func perpetualChangesColors(c *Card) bool {
	for i := range c.Perpetual {
		switch c.Perpetual[i].Mod.Kind {
		case ModSetColors, ModAddColors, ModSetManaCost, ModIncorporate:
			return true
		}
	}
	return false
}
