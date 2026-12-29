package game

import (
	"strings"
	"testing"
)

// autotap_tap113_colorless_hybrid_test.go — #10097 (tap113, round 11).
// A colourless hybrid pip {C/X} is paid with one colourless mana or one
// mana of colour X. Ulalek, Fused Atrocity was offered from
// the command zone on Plains, Sol Ring, Talisman of Impulse and Clifftop
// Retreat, and auto-pay rejected it: the {C/B} pip was never paid with
// Sol Ring's {C}. These boards pay on develop and on b5ca92bf4 in every
// battlefield order and beside held cards: they guard the payment.

func init() {
	board7247Mana["Sol Ring"] = []string{"{C}{C}"}
	board7247Mana["Talisman of Impulse"] = []string{"{C}", "!{R|G}"}
	board7247Mana["Clifftop Retreat"] = []string{"{R|W}"}
	board7247Mana["Glacial Fortress"] = []string{"{W|U}"}
}

func permutationsOf(xs []string) [][]string {
	if len(xs) <= 1 {
		return [][]string{append([]string(nil), xs...)}
	}
	var out [][]string
	for i := range xs {
		rest := append(append([]string(nil), xs[:i]...), xs[i+1:]...)
		for _, p := range permutationsOf(rest) {
			out = append(out, append([]string{xs[i]}, p...))
		}
	}
	return out
}

func TestAutoTapPaysAColorlessHybridPipWithColorlessMana(t *testing.T) {
	const ulalek = "{C/W}{C/U}{C/B}{C/R}{C/G}"
	for _, board := range [][]string{
		{"Plains", "Sol Ring", "Talisman of Impulse", "Clifftop Retreat"},
		{"Plains", "Sol Ring", "Talisman of Impulse", "Clifftop Retreat", "Glacial Fortress"},
	} {
		for _, order := range permutationsOf(board) {
			g, p, _ := board7247(t, strings.Join(order, ","))
			if err := castAutoTapped(g, p, ulalek); err != nil {
				t.Errorf("%v: auto-tapped %s: %v", order, ulalek, err)
			}
		}
	}
}

func TestAutoTapPaysUlalekWithAHandOfHeldCards(t *testing.T) {
	const ulalek = "{C/W}{C/U}{C/B}{C/R}{C/G}"
	hands := [][]string{
		{"{2}{C}", "{3}{C}{C}", "{1}{U}{B}", "{C}{R}", "{4}{C}", "{1}{W}", "{2}{U}{B}"},
		{"{C}", "{C}{C}", "{U}", "{B}", "{W}", "{R}", "{G}"},
		{"{X}{C}{C}", "{3}{C}", "{2}{U}{B}", "{5}{C}{C}", "{1}{C}"},
		{"{C/U}{C/B}", "{C/W}{C/R}", "{2}{C/G}"},
	}
	for _, board := range [][]string{
		{"Plains", "Sol Ring", "Talisman of Impulse", "Clifftop Retreat"},
		{"Plains", "Sol Ring", "Talisman of Impulse", "Clifftop Retreat", "Glacial Fortress"},
		{"Plains", "Sol Ring", "Talisman of Impulse", "Clifftop Retreat", "Glacial Fortress", "Plains"},
	} {
		for hi, hand := range hands {
			for _, order := range [][]string{board, permutationsOf(board)[len(permutationsOf(board))-1]} {
				g, p, _ := board7247(t, strings.Join(order, ","))
				for i, cost := range hand {
					pushTypedCardToHandWithCost(p, "Held "+cost+string(rune('a'+i)), "Instant", cost)
				}
				if err := castAutoTapped(g, p, ulalek); err != nil {
					t.Errorf("%v, hand %d: auto-tapped %s: %v", order, hi, ulalek, err)
				}
			}
		}
	}
}
