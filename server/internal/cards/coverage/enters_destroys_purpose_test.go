package coverage

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// enters_destroys_purpose_test.go — #7716: Purpose.EntersDestroys is held
// to the printed words in both directions.

// entersDestroyWords is an enters trigger that is nothing but a destroy of
// one target, with no condition; its group is what the clause can target.
var entersDestroyWords = regexp.MustCompile(`(?m)^When (?:this \w+|[^\n,]*?) enters(?: the battlefield)?, (?:you may )?destroy (?:up to one )?target ([a-z, ]+?)(?: an opponent controls)?\.$`)

// entersDestroyKinds is each clause the declaration can express. Any other
// clause (a noncreature artifact, a noncreature permanent, a creature with
// flying) declares nothing. A permanent and a nonland permanent are every
// permanent type, and every one but land (#8050: Spine of Ish Sah, Angelic
// Rocket).
var entersDestroyKinds = map[string]string{
	"artifact":                       "artifact",
	"enchantment":                    "enchantment",
	"artifact or enchantment":        "artifact,enchantment",
	"artifact, enchantment, or land": "artifact,enchantment,land",
	"permanent":                      "artifact,battle,creature,enchantment,land,planeswalker",
	"nonland permanent":              "artifact,battle,creature,enchantment,planeswalker",
}

func TestEntersDestroysMatchesThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	declared := 0
	for _, spec := range effects.All() {
		base, _, _ := strings.Cut(spec.OracleID, "#")
		got := spec.Purpose.EntersDestroys
		if got != "" {
			declared++
		}
		card, ok := fx[base]
		if !ok {
			if got != "" {
				t.Errorf("%s declares EntersDestroys %q and has no oracle fixture", spec.Name, got)
			}
			continue
		}
		faces := card.AllFaces()
		if len(faces) > 1 && got == "" {
			// Witch Enchanter // Witch-Blessed Meadow: the other face
			// leaves it out.
			continue
		}
		want := ""
		for _, f := range faces {
			if m := entersDestroyWords.FindStringSubmatch(f.Text); m != nil {
				want = entersDestroyKinds[strings.TrimSpace(m[1])]
			}
		}
		if got == "" && want != "" && spec.Purpose.EntersRemovesCreature > 0 {
			// Meteor Golem: its creature removal is declared on
			// EntersRemovesCreature (#6699), which a reader prices the
			// same trigger by; declaring both would count it twice.
			continue
		}
		if got != want {
			t.Errorf("%s declares EntersDestroys %q, its printed enters trigger gives %q", spec.Name, got, want)
		}
	}
	if declared == 0 {
		t.Error("no card declares EntersDestroys")
	}
}
