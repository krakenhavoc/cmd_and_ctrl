package game

import "github.com/google/uuid"

// chosen_reduction_color.go — S9-12: a cost reduction of one coloured
// mana symbol of the caster's choice (Lona, Tracker of the Known: "Spells
// you cast that have been printed in at least five different English
// language Magic releases cost {W}, {U}, {B}, {R}, or {G} less to cast").
//
// The caster chooses the colour as the total cost is determined (CR
// 601.2f) and announces it on cast_spell's `reduction_color`. The
// reduction then takes one mana of that colour off the cost, or one
// generic when the cost requires none of it (CR 118.7b), through the
// pass's ordinary reduceBy. The modifier is data (CostModifier.
// UnitChosenColor), so nothing new is reachable from Game.

// reductionColors is the order a default is taken in.
var reductionColors = []string{"W", "U", "B", "R", "G"}

// ValidReductionColor reports whether s is a colour a chosen-colour
// reduction may name, or "" for none.
func ValidReductionColor(s string) bool {
	if s == "" {
		return true
	}
	for _, c := range reductionColors {
		if s == c {
			return true
		}
	}
	return false
}

// chosenReductionUnit is the one-symbol Unit a UnitChosenColor reduction
// spends: the announced colour, or with none announced the first of W, U,
// B, R, G that `cost` requires (W when it requires none, which CR 118.7b
// turns into a generic reduction).
func chosenReductionUnit(cost ParsedCost, color string) *ParsedCost {
	if color == "" {
		color = "W"
		if req := costRequiredColors(cost); len(req) > 0 {
			color = req[0]
		}
	}
	u, err := ParseCost("{" + color + "}")
	if err != nil {
		return nil
	}
	return &u
}

// costRequiredColors is the distinct colours `cost`'s coloured symbols
// require (each single-colour symbol; a hybrid counts every colour it may
// be paid with), in W, U, B, R, G order.
func costRequiredColors(cost ParsedCost) []string {
	seen := map[string]bool{}
	for _, r := range cost.Required {
		for _, o := range r.Options {
			seen[o] = true
		}
	}
	var out []string
	for _, c := range reductionColors {
		if seen[c] {
			out = append(out, c)
		}
	}
	return out
}

// ChosenReductionColorsForEffect is the colours `caster` would be asked to
// choose between for a chosen-colour reduction on casting `card` from
// `zone` (S9-12): nil when no such reduction applies, or when the card's
// mana cost requires fewer than two colours (one colour is the dominant
// choice, and the default takes it). The view's `reduction_colors`, so
// the client asks only when the answer changes what is paid.
//
// Caller must hold g.mu.
func (g *Game) ChosenReductionColorsForEffect(caster uuid.UUID, card Card, zone ZoneKind) []string {
	q := CostQuery{Game: g, Card: card, Controller: caster, FromZone: zone}
	applies := false
	for _, bm := range g.activeCostModifiersLocked(q) {
		if bm.modifier.Kind != CostReduction || !bm.modifier.UnitChosenColor {
			continue
		}
		if n, ok, err := amountFor(bm, q, ParsedCost{}); err == nil && ok && n > 0 {
			applies = true
			break
		}
	}
	if !applies {
		return nil
	}
	cost, err := ParseCost(card.ManaCost)
	if err != nil {
		return nil
	}
	if req := costRequiredColors(cost); len(req) >= 2 {
		return req
	}
	return nil
}
