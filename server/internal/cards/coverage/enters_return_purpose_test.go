package coverage

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// enters_return_purpose_test.go — #6655: Purpose.EntersReturnsToHand is
// held to the printed words in both directions.

// entersReturnWords is an enters trigger that is nothing but a return of
// target cards from its controller's graveyard to their hand, with no
// condition; its group is what the clause can target.
var entersReturnWords = regexp.MustCompile(`(?m)^When (?:this \w+|[^\n]*?) enters(?: the battlefield)?, (?:you may )?return (?:up to \w+ )?target ([^.\n]*?)cards?(?: of an opponent's choice)? from your graveyard to your hand\.(?: \([^)]*\))?$`)

// entersReturnKinds is each clause the declaration can express. Any other
// clause (a mana value, a subtype, a colour) declares nothing.
var entersReturnKinds = map[string]string{
	"":                              "card",
	"permanent":                     "permanent",
	"creature":                      "creature",
	"artifact":                      "artifact",
	"enchantment":                   "enchantment",
	"land":                          "land",
	"instant":                       "instant",
	"sorcery":                       "sorcery",
	"instant or sorcery":            "instant,sorcery",
	"instant and/or sorcery":        "instant,sorcery",
	"artifact or creature":          "artifact,creature",
	"creature or enchantment":       "creature,enchantment",
	"creature or battle":            "creature,battle",
	"instant, sorcery, or creature": "instant,sorcery,creature",
}

func TestEntersReturnsToHandMatchesThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	declared := 0
	for _, spec := range effects.All() {
		base, _, _ := strings.Cut(spec.OracleID, "#")
		got := spec.Purpose.EntersReturnsToHand
		if got != "" {
			declared++
		}
		card, ok := fx[base]
		if !ok {
			if got != "" {
				t.Errorf("%s declares EntersReturnsToHand %q and has no oracle fixture", spec.Name, got)
			}
			continue
		}
		faces := card.AllFaces()
		if len(faces) > 1 && got == "" {
			// Pinnacle Monk // Mystic Peak: a card with another face may
			// leave it out, and keeps the old price.
			continue
		}
		want := ""
		for _, f := range faces {
			if m := entersReturnWords.FindStringSubmatch(f.Text); m != nil {
				want = entersReturnKinds[strings.TrimSpace(m[1])]
			}
		}
		if got != want {
			t.Errorf("%s declares EntersReturnsToHand %q, its printed enters trigger gives %q", spec.Name, got, want)
		}
	}
	if declared == 0 {
		t.Error("no card declares EntersReturnsToHand")
	}
}
