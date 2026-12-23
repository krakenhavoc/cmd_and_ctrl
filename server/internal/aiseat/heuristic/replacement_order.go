package heuristic

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// replacement_order.go is Config.OrderDamageReplacements (#7460).
//
// A CR 616.1 replacement-order prompt goes to the affected player: for a
// damage event, the player dealt the damage or the controller of the
// permanent dealt it. The heuristic took the listed order whatever the
// effects. judged44 (seed 7502107, table 11, round 8, dsc-miracle-worker):
// Satya dealt the bot 5 combat damage with two Gisela, Blade of Goldnight
// out, the opponent's doubling it and the bot's preventing half, rounded
// up. The listed order doubled first (10, then 5 prevented: 5 taken);
// halving first takes 4 (3 prevented, then 2 doubled).
//
// With the switch on, a prompt whose every option reads as a damage
// modifier (double or triple that damage, prevent or deal half of it, prevent
// N of it, prevent all of it) is answered with the order that leaves the
// least damage, summed over the amounts 1 to replacementOrderAmounts
// (the prompt does not say how much damage it is). A prompt with any
// other option keeps the declared order, as before.

// replacementOrderAmounts is how many damage amounts an order is tried
// on: one order can be better for small amounts and another for large.
const replacementOrderAmounts = 10

var replacementPreventNRe = regexp.MustCompile(`prevent (?:the next )?(\d+) (?:of that )?damage`)

// damageModifier reads a replacement option's label as what it does to
// an amount of damage; false for a label it does not read.
func damageModifier(label string) (func(int) int, bool) {
	text := strings.ToLower(label)
	// A catalog label is "<card> — <what it does>"; a card's name is not
	// what it does.
	if i := strings.Index(text, " — "); i >= 0 {
		text = text[i+len(" — "):]
	}
	if !strings.Contains(text, "damage") {
		return nil, false
	}
	prevent := strings.Contains(text, "prevent")
	switch {
	case strings.Contains(text, "triple"):
		return func(x int) int { return 3 * x }, true
	case strings.Contains(text, "double"):
		return func(x int) int { return 2 * x }, true
	case strings.Contains(text, "half"):
		up := strings.Contains(text, "rounded up")
		down := strings.Contains(text, "rounded down")
		switch {
		case prevent && up, !prevent && down:
			return func(x int) int { return x / 2 }, true
		case prevent && down, !prevent && up:
			return func(x int) int { return x - x/2 }, true
		}
		return nil, false
	case prevent && strings.Contains(text, "prevent all"):
		return func(int) int { return 0 }, true
	case prevent:
		if m := replacementPreventNRe.FindStringSubmatch(text); m != nil {
			n, err := strconv.Atoi(m[1])
			if err == nil && n > 0 {
				return func(x int) int { return max(x-n, 0) }, true
			}
		}
	}
	return nil, false
}

// replacementOrderValue prices one answer to a replacement-order prompt:
// the damage it leaves, less being better. false when an option is not a
// damage modifier the reader knows.
func (p *Policy) replacementOrderValue(ch *protocol.PendingChoiceView, order []string) (float64, string, bool) {
	if !p.cfg.OrderDamageReplacements || ch == nil || len(order) < 2 || len(ch.ReplacementOptions) != len(order) {
		return 0, "", false
	}
	mods := make(map[string]func(int) int, len(order))
	for _, o := range ch.ReplacementOptions {
		f, ok := damageModifier(o.Label)
		if !ok {
			return 0, "", false
		}
		mods[o.ID] = f
	}
	var left int
	for x := 1; x <= replacementOrderAmounts; x++ {
		d := x
		for _, id := range order {
			f := mods[id]
			if f == nil {
				return 0, "", false
			}
			d = f(d)
		}
		left += d
	}
	// Bounded inside (0, 0.5], so a tie keeps the declared order (the
	// first offered) and an ordering never outbids another kind of
	// answer.
	return 0.5 / float64(1+left), "order replacements: least damage taken", true
}
