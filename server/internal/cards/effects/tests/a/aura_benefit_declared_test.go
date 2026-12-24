package testsa

import (
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// aura_benefit_declared_test.go — #6612. An Aura that may enchant any
// creature and only helps its host declares Purpose.Aura = AuraBenefit.
//
// The heuristic reads an undeclared Aura the way it reads a targeted
// spell: an opponent's creature is priced as answered. So a buff with no
// purpose went on an opponent's creature: All That Glitters, 4 of 4
// casts in the judged games. This test fails on such an Aura, naming it:
//
//	<oracle_id>\t<card name>\t<its static rows>
//
// "Only helps" is read off the static rows the attachment helpers build
// (effects.PumpAttached, PumpAttachedPer, GrantToAttached and the rest),
// by their labels: a non-negative pump, a keyword other than defender,
// an added creature type, "can't be blocked", an extra block. A card
// with any other static row, or none, is out of scope: it may still be
// a buff (Power of Fire's granted ping, Celestial Mantle's trigger), and
// those were declared by hand. A base power and toughness is out of scope
// (Illusory Wrappings' 0/2 is a curse). "Enchant creature you control"
// shares the enchant label, so those Auras declare it too: it is true of
// them, and it costs nothing.
var auraHelpsHost = []*regexp.Regexp{
	regexp.MustCompile(`^Attached creature gets \+\d+/\+\d+\.$`),
	regexp.MustCompile(`^Attached creature gets \+\d+/\+\d+ for each one the card counts\.$`),
	regexp.MustCompile(`^Attached creature is a [A-Za-z' -]+ in addition to its other types\.$`),
	regexp.MustCompile(`^Attached creature can't be blocked\.$`),
	regexp.MustCompile(`^Can block an additional creature each combat\.$`),
}

var auraGrantsKeywords = regexp.MustCompile(`^Attached creature has (.+?)( while a condition holds)?\.$`)

func staticHelpsHost(label string) bool {
	for _, re := range auraHelpsHost {
		if re.MatchString(label) {
			return true
		}
	}
	m := auraGrantsKeywords.FindStringSubmatch(label)
	return m != nil && !strings.Contains(m[1], "defender") && !strings.Contains(m[1], "base power and toughness")
}

func TestAurasThatOnlyHelpTheirHostDeclareAuraBenefit(t *testing.T) {
	var missing []string
	scoped := 0
	for id, packed := range effects.Registry {
		spec := packed.Spec()
		// A declared harm is a reading of the card (Errantry's "can only
		// attack alone"), not an omission.
		if spec.Targets == nil || !strings.EqualFold(spec.Targets.Label, "enchant creature") || len(spec.Static) == 0 || spec.Purpose.Aura == game.AuraHarm {
			continue
		}
		helps := true
		for _, s := range spec.Static {
			if !staticHelpsHost(s.Label) {
				helps = false
				break
			}
		}
		if !helps {
			continue
		}
		scoped++
		if spec.Purpose.Aura != game.AuraBenefit {
			var ls []string
			for _, s := range spec.Static {
				ls = append(ls, s.Label)
			}
			missing = append(missing, id+"\t"+spec.Name+"\t"+strings.Join(ls, " ; "))
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("%d Auras only help the creature they enchant but do not declare Purpose{Aura: game.AuraBenefit}, so a bot puts them on an opponent's creature (#6612):\n%s",
			len(missing), strings.Join(missing, "\n"))
	}
	// The scope must not silently empty: a relabelled helper would pass
	// this test by matching nothing.
	if scoped < 40 {
		t.Errorf("only %d Auras matched the helper labels; has an attachment helper's label changed?", scoped)
	}
}

// TestLandAurasThatAddManaDeclareAuraBenefit is the land half (#6699): an
// "Enchant land" Aura whose triggered mana ability adds mana for the
// enchanted land's controller (Wild Growth, Utopia Sprawl, Fertile Ground)
// helps whoever controls the land. Undeclared, the heuristic priced its
// target as removal and a cascaded Wild Growth went on an opponent's
// Plains (judged-2b220eb6-797-s1).
func TestLandAurasThatAddManaDeclareAuraBenefit(t *testing.T) {
	var missing []string
	scoped := 0
	for id, packed := range effects.Registry {
		spec := packed.Spec()
		if spec.Targets == nil || !strings.HasPrefix(strings.ToLower(spec.Targets.Label), "enchant ") || len(spec.ManaTriggers) == 0 || spec.Purpose.Aura == game.AuraHarm {
			continue
		}
		scoped++
		if spec.Purpose.Aura != game.AuraBenefit {
			missing = append(missing, id+"\t"+spec.Name)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("%d land Auras add mana for their land's controller but do not declare Purpose{Aura: game.AuraBenefit}, so a bot puts them on an opponent's land (#6699):\n%s",
			len(missing), strings.Join(missing, "\n"))
	}
	if scoped < 10 {
		t.Errorf("only %d land Auras with a triggered mana ability matched; has EnchantLand's label changed?", scoped)
	}
}

// landAuraGrantsNotABenefit are the "Enchant land" Auras that grant their
// land an ability but are not only a benefit to its controller, so they
// are left undeclared on purpose. Lithoform Blight also strips the land's
// types and abilities: on an opponent's dual land it is a curse.
var landAuraGrantsNotABenefit = map[string]bool{
	"Lithoform Blight": true,
}

// TestLandAurasThatGrantAnAbilityDeclareAuraBenefit is the granted-ability
// half (#6967): an "Enchant land" Aura that gives the enchanted land an
// ability (Tarmogoyf Nest's "{1}{G}, {T}: Create a Tarmogoyf token.",
// Squirrel Nest, Abundant Growth) gives it to whoever controls the land.
// Undeclared, the heuristic priced its target as removal and Tarmogoyf Nest
// went on an opponent's land in 6 of 8 judged casts
// (75b93413-1571-s1, 46947d14-768-s3).
func TestLandAurasThatGrantAnAbilityDeclareAuraBenefit(t *testing.T) {
	var missing []string
	scoped := 0
	for id, packed := range effects.Registry {
		spec := packed.Spec()
		if spec.Targets == nil || !strings.EqualFold(spec.Targets.Label, "enchant land") || len(spec.Grants) == 0 || spec.Purpose.Aura == game.AuraHarm || landAuraGrantsNotABenefit[spec.Name] {
			continue
		}
		scoped++
		if spec.Purpose.Aura != game.AuraBenefit {
			missing = append(missing, id+"\t"+spec.Name)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("%d land Auras grant their land an ability but do not declare Purpose{Aura: game.AuraBenefit}, so a bot puts them on an opponent's land (#6967):\n%s",
			len(missing), strings.Join(missing, "\n"))
	}
	if scoped < 20 {
		t.Errorf("only %d land Auras with a granted ability matched; has EnchantLand's label changed?", scoped)
	}
}
