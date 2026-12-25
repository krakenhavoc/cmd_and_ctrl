package decks

import (
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestCombatKeywordGrantRowsDeclareCombatGrant holds the registry's
// reading of #8086 (effects.CombatKeywordGrantRow): an instant-speed
// activated row that only grants a target creature combat keywords until
// end of turn is filed declaring `combat_grant`, and a row that grants a
// keyword acting outside combat, or that declared its own kind, is filed
// as its card wrote it.
func TestCombatKeywordGrantRowsDeclareCombatGrant(t *testing.T) {
	want := map[string]bool{
		"Sunhome, Fortress of the Legion": true,
		"Shinka, the Bloodsoaked Keep":    true,
	}
	byName := map[string]int{}
	protective := map[string]game.Answers{}
	n := 0
	var names []string
	for _, spec := range effects.All() {
		filed := game.CatalogActivatedAbilities(spec.OracleID)
		shapes := effects.ActivatedShapes(spec.Activated)
		for i, row := range shapes {
			if i >= len(filed) {
				break
			}
			got := effects.CombatKeywordGrantRow(row)
			if got {
				n++
				byName[spec.Name]++
				names = append(names, spec.Name)
				if filed[i].Purpose.Answers != game.AnswerCombatGrant {
					t.Errorf("%s: %q filed with answers %v, want combat_grant", spec.Name, row.Label, filed[i].Purpose.Answers)
				}
			} else if k := effects.ProtectiveKeywordGrantAnswers(row); k != 0 {
				protective[spec.Name] = filed[i].Purpose.Answers
				if filed[i].Purpose.Answers != k {
					t.Errorf("%s: %q filed with answers %v, want %v", spec.Name, row.Label, filed[i].Purpose.Answers, k)
				}
			} else if filed[i].Purpose.Answers != row.Purpose.Answers {
				t.Errorf("%s: %q filed with answers %v, the card declares %v", spec.Name, row.Label, filed[i].Purpose.Answers, row.Purpose.Answers)
			}
			for _, k := range keywordsOf(row.Purpose) {
				if got && (k == "haste" || k == "lifelink" || k == "deathtouch" || k == "indestructible" || k == "hexproof" || k == "shroud" || strings.HasPrefix(k, "protection")) {
					t.Errorf("%s: %q grants %s, which acts outside combat, yet reads as a combat grant", spec.Name, row.Label, k)
				}
			}
		}
	}
	for name, w := range want {
		if (byName[name] > 0) != w {
			t.Errorf("%s: combat keyword grant rows = %d, want any = %v", name, byName[name], w)
		}
	}
	// #8086's other half: rows of protecting keywords alone declare
	// protect or survive, and a row that mixes them with a combat keyword,
	// or is sorcery speed or a loyalty row, declares nothing new.
	wantProtective := map[string]game.Answers{
		"Crimson Acolyte":     game.AnswerProtect,
		"Obsidian Acolyte":    game.AnswerProtect,
		"Shell Skulkin":       game.AnswerProtect,
		"Ulrich's Kindred":    game.AnswerSurvive,
		"Burdened Stoneback":  0,
		"Gideon Blackblade":   0,
		"Soratami Rainshaper": 0,
	}
	for name, w := range wantProtective {
		if got := protective[name]; got != w {
			t.Errorf("%s: protecting keyword grant answers = %v, want %v", name, got, w)
		}
	}
	t.Logf("%d activated rows read as protecting keyword grants: %v", len(protective), protective)
	sort.Strings(names)
	t.Logf("%d activated rows read as combat keyword grants: %s", n, strings.Join(names, "; "))
	if n < 50 {
		t.Errorf("only %d rows read as combat keyword grants, want at least 50: BenefitUntilEOT has changed shape", n)
	}
}

func keywordsOf(p game.Purpose) []string {
	var out []string
	for _, t := range p.Targets.List() {
		if t.Pump != nil {
			out = append(out, t.Pump.Keywords...)
			out = append(out, t.Pump.OneOf...)
		}
	}
	return out
}
